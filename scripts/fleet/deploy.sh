#!/usr/bin/env bash
set -euo pipefail

export GIT_NO_REPLACE_OBJECTS=1

HOST="${1:?usage: deploy.sh <ssh-host> <path-to-linux-binary> [key-for-models-check]}"
BINARY="${2:?usage: deploy.sh <ssh-host> <path-to-linux-binary> [key-for-models-check]}"
CLIENT_KEY="${3:-}"
PARENT=.
if [[ "$BINARY" == */* ]]; then
  PARENT="${BINARY%/*}"
fi
VERSION="${PARENT##*/}"
REMOTE_ROOT='cliproxyapi'

refuse() {
  echo "deploy refused: $*" >&2
  exit 1
}

(LC_ALL=C; [[ "$HOST" =~ ^[A-Za-z0-9][A-Za-z0-9._@-]*$ ]]) || refuse 'invalid SSH host'
[[ "$VERSION" =~ ^fleet-[0-9a-f]{8}$ ]] || refuse "the binary's directory must be named fleet-<8 hex>, got $VERSION"
command -v go >/dev/null 2>&1 || refuse "go is required to read the new binary's build info"
[ -f "$BINARY" ] || refuse "no binary at $BINARY"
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

if ! RUNNING_COMMIT="$(ssh "$HOST" bash -s <<'REMOTE'
set -euo pipefail
active="$(readlink -f "$HOME/cliproxyapi/cli-proxy-api")"
commit_file="$(dirname "$active")/COMMIT"
file_commit=""
if [ -f "$commit_file" ]; then
  candidate="$(cat "$commit_file")"
  if [[ "$candidate" =~ ^[0-9a-f]{40}$ ]]; then
    file_commit="$candidate"
  fi
fi
embedded_commit=""
if revisions="$(LC_ALL=C grep -a -o 'vcs\.revision=[0-9a-f]\{40\}' "$active" | sort -u)"; then
  candidate="${revisions#vcs.revision=}"
  if [[ ! "$candidate" =~ ^[0-9a-f]{40}$ ]]; then
    echo "the active binary embeds conflicting vcs.revision values" >&2
    exit 1
  fi
  embedded_commit="$candidate"
fi
if [ -n "$file_commit" ] && [ -n "$embedded_commit" ] && [ "$file_commit" != "$embedded_commit" ]; then
  echo "COMMIT file says $file_commit but the active binary embeds $embedded_commit" >&2
  exit 1
fi
if [ -n "$embedded_commit" ]; then
  printf '%s\n' "$embedded_commit"
elif [ -n "$file_commit" ]; then
  printf '%s\n' "$file_commit"
else
  printf 'unidentified\n'
fi
REMOTE
)"; then
  refuse "cannot read the running commit on $HOST"
fi
[[ "$RUNNING_COMMIT" == unidentified || "$RUNNING_COMMIT" =~ ^[0-9a-f]{40}$ ]] || refuse "the running commit must be exactly one 40-hex commit"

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

if command -v sha256sum >/dev/null 2>&1; then
  SHA256="$(sha256sum < "$ARTIFACT")" || refuse 'cannot hash the artifact snapshot'
else
  SHA256="$(shasum -a 256 < "$ARTIFACT")" || refuse 'cannot hash the artifact snapshot'
fi
SHA256="${SHA256%% *}"
[[ "$SHA256" =~ ^[0-9a-f]{64}$ ]] || refuse 'artifact snapshot did not produce a sha256 digest'
STAGE_ID="$$.${ARTIFACT_DIR##*.}"
[[ "$STAGE_ID" =~ ^[0-9]+\.[A-Za-z0-9]+$ ]] || refuse 'cannot construct a remote staging name'
ssh "$HOST" mkdir -p "$REMOTE_ROOT/$VERSION"
scp "$ARTIFACT" "$HOST:$REMOTE_ROOT/$VERSION/cli-proxy-api.new.$STAGE_ID"
ssh "$HOST" bash -s "$VERSION" "$NEW_COMMIT" "$SHA256" "$STAGE_ID" <<'REMOTE'
set -euo pipefail
version="$1"
commit="$2"
expected="$3"
root="$HOME/cliproxyapi"
staged="$root/$version/cli-proxy-api.new.$4"
trap 'rm -f -- "$staged"' EXIT
if command -v sha256sum >/dev/null 2>&1; then
  actual="$(sha256sum < "$staged")"
else
  actual="$(shasum -a 256 < "$staged")"
fi
if [ "${actual%% *}" != "$expected" ]; then
  printf 'deploy refused: the uploaded binary does not match the artifact sha256\n' >&2
  exit 1
fi
mv "$staged" "$root/$version/cli-proxy-api"
chmod 0755 "$root/$version/cli-proxy-api"
printf '%s\n' "$commit" > "$root/$version/COMMIT"
previous="$(readlink "$root/cli-proxy-api" || true)"
printf '%s\n' "$previous" > "$root/.previous-binary"
ln -sfn "$root/$version/cli-proxy-api" "$root/cli-proxy-api"
systemctl --user restart cliproxyapi
sleep 2
systemctl --user is-active cliproxyapi
REMOTE

echo "== /v1/models without key (expect 401)"
curl -s -o /dev/null -w '%{http_code}\n' "http://$HOST:8317/v1/models"
if [ -n "$CLIENT_KEY" ]; then
  echo "== /v1/models with key (expect 200 and a model list)"
  curl -s -w '\nHTTP %{http_code}\n' -H "Authorization: Bearer $CLIENT_KEY" "http://$HOST:8317/v1/models" | head -c 1500
  echo
fi
echo "deployed $VERSION; previous binary recorded in ~/cliproxyapi/.previous-binary"
