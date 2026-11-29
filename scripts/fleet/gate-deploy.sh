#!/usr/bin/env bash
set -euo pipefail

export GIT_NO_REPLACE_OBJECTS=1

USAGE='usage: gate-deploy.sh <path>/fleet-<8hex>/cli-proxy-api | --preflight <binary> | --status | --rollback'
GATE_KEY="${GATE_KEY:-$HOME/.ssh/proxy-deploy_ed25519}"
GATE_HOST="${GATE_HOST-chomamateusz-agent--proxy@127.0.0.1}"

refuse() {
  echo "gate deploy refused: $*" >&2
  exit 1
}

gate() {
  ssh -i "$GATE_KEY" -o IdentitiesOnly=yes -o BatchMode=yes "$GATE_HOST" "$@"
}

gate_status_text() {
  local text
  if IFS= read -r -d '' text || [[ "$text" == *$'\r'* ]]; then
    refuse 'gate status must not contain NUL bytes or carriage returns'
  fi
  printf '%s' "$text"
}

gate_status() {
  { gate status || refuse "cannot read the gate status from $GATE_HOST"; } | gate_status_text
}

gate_running_commit() {
  local status line commit=''
  local invalid='the running commit must be exactly one 40-hex commit or unidentified'
  status="$(gate_status)" || return 1
  while IFS= read -r line; do
    [[ "$line" == commit=* ]] || continue
    [ -z "$commit" ] || refuse "$invalid"
    commit="${line#commit=}"
    [[ "$commit" == unidentified || "$commit" =~ ^[0-9a-f]{40}$ ]] || refuse "$invalid"
  done <<< "$status"
  [ -n "$commit" ] || refuse "$invalid"
  printf '%s\n' "$commit"
}

sha256_of() {
  local line
  if command -v sha256sum >/dev/null 2>&1; then
    line="$(sha256sum < "$1")" || return 1
  else
    line="$(shasum -a 256 < "$1")" || return 1
  fi
  printf '%s' "${line%% *}"
}

PREFLIGHT=false
if [ "${1-}" = --preflight ]; then
  PREFLIGHT=true
  shift
fi
[ "$#" -eq 1 ] || refuse "$USAGE"
(LC_ALL=C; [[ "$GATE_HOST" =~ ^[A-Za-z0-9][A-Za-z0-9._@-]*$ ]]) || refuse 'invalid SSH host'
case "$1" in
  --status)
    "$PREFLIGHT" && refuse "$USAGE"
    gate_status
    exit
    ;;
  --rollback)
    "$PREFLIGHT" && refuse "$USAGE"
    gate rollback
    exit
    ;;
  -*) refuse "$USAGE" ;;
esac

BINARY="$1"
PARENT="${BINARY%/*}"
VERSION="${PARENT##*/}"
[ "${BINARY##*/}" = cli-proxy-api ] || refuse "the binary's filename must be cli-proxy-api"
[[ "$VERSION" =~ ^fleet-[0-9a-f]{8}$ ]] || refuse "the binary's directory must be named fleet-<8 hex>, got $VERSION"
[ -f "$BINARY" ] || refuse "no binary at $BINARY"

command -v go >/dev/null 2>&1 || refuse "go is required to read the new binary's build info"
ARTIFACT_DIR="$(mktemp -d "${TMPDIR:-/tmp}/fleet-artifact.XXXXXX")" || refuse 'cannot create an artifact snapshot'
ARTIFACT="$ARTIFACT_DIR/cli-proxy-api"
trap 'rm -f -- "$ARTIFACT"; rmdir -- "$ARTIFACT_DIR"' EXIT
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM
(umask 077; : > "$ARTIFACT" && cp -- "$BINARY" "$ARTIFACT") || refuse "cannot snapshot $BINARY"
BUILD_INFO="$(go version -m "$ARTIFACT")" || refuse "cannot read build info from $BINARY"
if printf '%s\n' "$BUILD_INFO" | grep -Eq '^[[:space:]]*build[[:space:]]+vcs\.modified=true$'; then
  refuse "the new binary was built from a modified checkout (vcs.modified=true)"
fi
NEW_COMMIT="$(printf '%s\n' "$BUILD_INFO" | sed -n 's/^[[:space:]]*build[[:space:]]*\(vcs\.revision=.*\)$/\1/p')"
[[ "$NEW_COMMIT" =~ ^vcs\.revision=[0-9a-f]{40}$ ]] || refuse "the new binary must contain exactly one vcs.revision commit"
NEW_COMMIT="${NEW_COMMIT#vcs.revision=}"
[ "$VERSION" = "fleet-${NEW_COMMIT:0:8}" ] || refuse "directory $VERSION does not match revision $NEW_COMMIT (expected fleet-${NEW_COMMIT:0:8})"

RUNNING_COMMIT="$(gate_running_commit)" || exit 1

command -v git >/dev/null 2>&1 || refuse "git is required for the series guard"
SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
if ! REPO="$(git -C "$SCRIPT_DIR" rev-parse --show-toplevel 2>/dev/null)"; then
  [ -n "${CLIPROXY_REPO:-}" ] || refuse "the script is outside a git repository; set CLIPROXY_REPO to a local fork clone"
  REPO="$(git -C "$CLIPROXY_REPO" rev-parse --show-toplevel 2>/dev/null)" || refuse "CLIPROXY_REPO is not a git repository"
fi
# shellcheck source-path=SCRIPTDIR
# shellcheck source=series-guard.sh
source "$REPO/scripts/fleet/series-guard.sh"
series_guard "$REPO" "$NEW_COMMIT" "$RUNNING_COMMIT"

SHA256="$(sha256_of "$ARTIFACT")" || refuse 'cannot hash the artifact snapshot'
[[ "$SHA256" =~ ^[0-9a-f]{64}$ ]] || refuse 'artifact snapshot did not produce a sha256 digest'
if "$PREFLIGHT"; then
  series_preflight_summary "$NEW_COMMIT" "$RUNNING_COMMIT"
  exit 0
fi
LATEST_RUNNING_COMMIT="$(gate_running_commit)" || exit 1
[ "$LATEST_RUNNING_COMMIT" = "$RUNNING_COMMIT" ] || \
  refuse "running commit changed from $RUNNING_COMMIT to $LATEST_RUNNING_COMMIT before upload; rerun the series checks"
echo "== deploying $VERSION (commit $NEW_COMMIT, sha256 $SHA256) through $GATE_HOST"
if gate deploy "$VERSION" "$SHA256" "$NEW_COMMIT" < "$ARTIFACT"; then
  DEPLOY_STATUS=0
else
  DEPLOY_STATUS=$?
fi
echo "== gate status"
gate_status || true
exit "$DEPLOY_STATUS"
