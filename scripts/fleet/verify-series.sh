#!/usr/bin/env bash
set -euo pipefail

export GIT_NO_REPLACE_OBJECTS=1

refuse() {
  printf 'series refused: %s\n' "$1" >&2
  exit 1
}

release_tags() {
  local upstream="$1" tags tag type sha peeled_type peeled_sha
  tags="$(git for-each-ref --merged="$upstream" --sort=-version:refname \
    --format='%(refname:strip=2)%09%(objecttype)%09%(objectname)%09%(*objecttype)%09%(*objectname)' 'refs/tags/v*' 2>/dev/null)" || return 1
  while IFS=$'\t' read -r tag type sha peeled_type peeled_sha; do
    [[ "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]] || continue
    case "$type:$peeled_type" in
      commit:) ;;
      tag:commit) sha="$peeled_sha" ;;
      tag:tag) sha="$(git rev-parse --verify "refs/tags/$tag^{commit}" 2>/dev/null)" || continue ;;
      *) continue ;;
    esac
    printf '%s %s\n' "$sha" "$tag"
  done <<< "$tags"
  return 0
}

verify_release_tag() {
  local tag="$1" expected="$2" advertised ref line sha name direct='' peeled=''
  local upstream_url
  upstream_url="$(git remote get-url --all upstream 2>/dev/null)" || refuse "upstream remote must be $expected_url"
  [ "$upstream_url" = "$expected_url" ] || refuse "upstream remote must be $expected_url"
  ref="refs/tags/$tag"
  advertised="$(GIT_TERMINAL_PROMPT=0 git ls-remote --tags -- "$upstream_url" "$ref" "$ref^{}" 2>/dev/null)" || \
    refuse "cannot verify upstream publication of $tag: upstream is unreachable"
  while IFS= read -r line; do
    sha="${line%%$'\t'*}" name="${line#*$'\t'}"
    case "$name" in
      "$ref") direct="$sha" ;;
      "$ref^{}") peeled="$sha" ;;
    esac
  done <<< "$advertised"
  [ -n "$direct" ] || refuse "cannot verify upstream publication of $tag: tag is not published"
  [ "${peeled:-$direct}" = "$expected" ] || refuse "cannot verify upstream publication of $tag: it points to a different commit"
}

is_feature_subject() {
  local subject="$1" marker
  [[ "$subject" == *' '* && "${subject#* }" =~ [^[:space:]] ]] || return 1
  marker="${subject%% *}"
  case "${marker%️}" in
    🎨|⚡|🔥|🐛|🚑|✨|📝|🚀|💄|🎉|✅|🔒|🔐|🔖|🚨|🚧|💚|⬇|⬆|📌|👷|📈|♻|➕|➖|🔧|🔨|🌐|✏|💩|⏪|🔀|📦|👽|🚚|📄|💥|🍱|♿|💡|🍻|💬|🗃|🔊|🔇|👥|🚸|🏗|📱|🤡|🥚|🙈|📸|⚗|🔍|🏷|🌱|🚩|🥅|💫|🗑|🛂|🩹|🧐|⚰|🧪|👔|🩺|🧱|💸|🧵|🦺|🛟) return 0 ;;
    *) return 1 ;;
  esac
}

read_series() {
  local sha message subject remainder target features=$'\n' series="base $1"
  while IFS= read -r -d '' sha; do
    [[ "$sha" =~ ^[0-9a-f]{40}$ ]] || refuse 'invalid commit ID in history record'
    IFS= read -r -d '' message || refuse "missing commit message for $sha"
    subject="${message%%$'\n'*}"
    remainder="${message#*$'\n'}"
    [[ "$message" != *$'\r\n'* ]] || refuse "CRLF line endings in commit message: $sha"
    if [[ "$message" != "$subject" && -n "${remainder%%$'\n'*}" ]]; then
      refuse "commit message needs a blank line after the subject: $sha"
    fi
    if [[ "$subject" == [[:space:]]* || "$subject" == *[[:space:]] || "$subject" == *[$'\t\r']* ]]; then
      refuse "subject must start with one GitMoji and a description: $subject"
    fi
    case "$subject" in
      'fixup! '*)
        target="${subject#fixup! }"
        [[ "$features" == *$'\n'"$target"$'\n'* ]] || refuse "fixup has no earlier feature: $target"
        series+=$'\n'"fixup $sha $target"
        ;;
      *)
        is_feature_subject "$subject" || refuse "subject must start with one GitMoji and a description: $subject"
        [[ "$features" != *$'\n'"$subject"$'\n'* ]] || refuse "duplicate feature subject: $subject"
        features+="$subject"$'\n'
        series+=$'\n'"feature $sha $subject"
        ;;
    esac
  done
  printf '%s\n' "$series"
}

usage='usage: verify-series.sh [--repo <dir>] [--commit-only] [--print] [<commit>]'
repo=.
commit_only=false
print_series=false
while [ "$#" -gt 0 ]; do
  case "$1" in
    --repo) [ "$#" -ge 2 ] && [ -n "$2" ] || refuse "$usage"; repo="$2"; shift ;;
    --commit-only) commit_only=true ;;
    --print) print_series=true ;;
    --) shift; break ;;
    -*) refuse "$usage" ;;
    *) break ;;
  esac
  shift
done
[ "$#" -le 1 ] || refuse "$usage"
cd -- "$repo" 2>/dev/null || refuse "cannot enter repository $repo"
canonical_upstream='https://github.com/router-for-me/CLIProxyAPI.git'
expected_url="${FLEET_UPSTREAM_URL:-$canonical_upstream}"
if [ "$expected_url" != "$canonical_upstream" ]; then
  printf 'WARNING: non-canonical upstream %s\n' "$expected_url" >&2
fi
revision="${1-HEAD}"
commit="$(git rev-parse --verify --end-of-options "${revision}^{commit}" 2>/dev/null)" || refuse "unknown commit: $revision"

if ! "$commit_only"; then
  worktree="$(git status --porcelain --untracked-files=normal --ignore-submodules=none 2>/dev/null)" || refuse 'cannot read worktree status'
  [ -z "$worktree" ] || refuse 'worktree is dirty'
fi

upstream="$(git rev-parse --verify 'refs/remotes/upstream/main^{commit}' 2>/dev/null)" || refuse 'upstream/main is unknown'
tags="$(release_tags "$upstream")" || refuse 'cannot read upstream release tags'
first_parents="$(git rev-list --first-parent "$commit" 2>/dev/null)" || refuse "cannot read first-parent history of $commit"
base_line="$(awk 'FNR == NR { if (NF == 2 && !($1 in tags)) tags[$1] = $2; next }
  $1 in tags { print tags[$1], $1; exit }' <(printf '%s\n' "$tags") <(printf '%s\n' "$first_parents"))"
[ -n "$base_line" ] || refuse 'no upstream release tag on first-parent history'
base="${base_line#* }"
merges="$(git rev-list --merges "$base..$commit" 2>/dev/null)" || refuse "cannot read commits above ${base_line%% *}"
[ -z "$merges" ] || refuse "merge commit above ${base_line%% *}: ${merges%%$'\n'*}"

series="$(
  { git log -z --reverse --no-show-signature --no-notes --encoding=none --format='%H%x00%B' "$base..$commit" 2>/dev/null ||
    refuse "cannot read subjects above ${base_line%% *}"; } | read_series "$base_line"
)" || exit 1
verify_release_tag "${base_line%% *}" "$base"

if "$print_series"; then
  printf '%s\n' "$series"
fi
