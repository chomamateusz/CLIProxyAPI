#!/usr/bin/env bash

export GIT_NO_REPLACE_OBJECTS=1

series_refuse() {
  printf 'gate deploy refused: %s\n' "$1" >&2
  exit 1
}

series_fetch() {
  local error
  if ! error="$(git -C "$repo" fetch --no-progress --no-tags --no-prune-tags --refmap= "$@" 2>&1 >/dev/null)"; then
    series_refuse "git fetch failed in $repo: ${error%%$'\n'*}"
  fi
}

series_running_refusal() {
  local reason="$1" details="${2-}"
  if [ "${DEPLOY_ALLOW_DROPPING_RUNNING-}" = "$running" ]; then
    printf 'WARNING: DEPLOY_ALLOW_DROPPING_RUNNING=%s; %s\n%s' "$running" "$reason" "$details" >&2
  else
    printf 'gate deploy refused: %s\n%sIf intentional, set DEPLOY_ALLOW_DROPPING_RUNNING=%s for one invocation.\n' \
      "$reason" "$details" "$running" >&2
    exit 1
  fi
}

series_verify() {
  local stderr line status=0 detail=''
  stderr="$(mktemp "${TMPDIR:-/tmp}/fleet-verify.XXXXXX")" || series_refuse 'cannot capture verifier diagnostics'
  verified_series="$(bash "$verify" --repo "$repo" --print "$@" 2> "$stderr")" || status=$?
  verify_error=''
  if [ "$status" -ne 0 ]; then
    while IFS= read -r line || [ -n "$line" ]; do
      if [ "$status" -eq 1 ] && [[ "$line" == 'series refused: '?* ]]; then
        verify_error="${line#series refused: }"
        break
      fi
      case "$line" in
        ''|'WARNING: non-canonical upstream '*) ;;
        *) detail="${detail:-$line}" ;;
      esac
    done < "$stderr"
    verify_error="${verify_error:-verifier exited with status $status without a series refused: diagnostic${detail:+: $detail}}"
  fi
  rm -f -- "$stderr" || series_refuse 'cannot remove verifier diagnostics'
  return "$status"
}

series_base_tag() {
  local line="${1%%$'\n'*}"
  [[ "$line" =~ ^base\ (v[0-9]+\.[0-9]+\.[0-9]+)\ [0-9a-f]{40}$ ]] || return 1
  printf '%s\n' "${BASH_REMATCH[1]}"
}

series_kept_refs() {
  git -C "$repo" for-each-ref --contains "$1" --format='%(refname)' \
    refs/remotes/origin/fleet 'refs/remotes/origin/fleet-on-v*' 'refs/remotes/origin/carry/v*'
}

series_read_running() {
  local kept
  if [ "$running" = unidentified ]; then
    series_running_refusal 'the running commit cannot be identified'
    return 0
  fi
  if [ "$(git -C "$repo" cat-file -t "$running" 2>/dev/null)" != commit ]; then
    git -C "$repo" fetch --quiet --no-tags --no-prune --no-prune-tags --refmap= origin "$running" >/dev/null 2>&1 || true
  fi
  if [ "$(git -C "$repo" cat-file -t "$running" 2>/dev/null)" != commit ]; then
    series_running_refusal "running commit $running is unknown on origin"
    return 0
  fi
  kept="$(series_kept_refs "$running")" || series_refuse "cannot read origin refs containing running commit $running"
  if [ -z "$kept" ]; then
    series_running_refusal "running commit $running is not kept on origin fleet, fleet-on-v* or carry/v*"
  fi
  if series_verify --commit-only "$running"; then
    running_series="$verified_series"
    running_base="$(series_base_tag "$running_series")" || \
      series_refuse 'running build is not a fleet series: missing or invalid base record'
  else
    case "$verify_error" in
      'no upstream release tag on first-parent history'|'merge commit above '*|\
      'CRLF line endings in commit message: '*|'commit message needs a blank line after the subject: '*|\
      'subject must start with one GitMoji and a description: '*|'duplicate feature subject: '*|'fixup has no earlier feature: '*)
        series_running_refusal "running build is not a fleet series: $verify_error" ;;
      *) series_refuse "$verify_error" ;;
    esac
  fi
}

series_contains() {
  [[ "$1" == *$'\n'"$2"$'\n'* ]]
}

series_retirement_text() {
  local data
  if IFS= read -r -d '' data || [[ "$data" == *$'\r'* ]]; then
    return 2
  fi
  printf '%s' "$data"
}

series_read_retired() {
  local path=scripts/fleet/retired-features.txt entry data line subject reason target line_number=0
  entry="$(git -C "$repo" ls-tree "$new" -- "$path")" || series_refuse "cannot read $path at $new"
  [ -n "$entry" ] || return 0
  data="$(git -C "$repo" cat-file blob "$new:$path" | series_retirement_text)" || {
    if [ "$?" -eq 2 ]; then
      series_refuse 'retired-features.txt must not contain NUL bytes or carriage returns'
    fi
    series_refuse "cannot read $path at $new"
  }
  while IFS= read -r line; do
    line_number=$((line_number + 1))
    [[ "$line" =~ ^[[:space:]]*(#|$) ]] && continue
    subject="${line%%$'\t'*}"
    reason="${line#*$'\t'}"
    if [[ "$line" != *$'\t'* || ! "$subject" =~ [^[:space:]] || ! "$reason" =~ [^[:space:]] || "$reason" == *$'\t'* ]]; then
      series_refuse "retired-features.txt line $line_number is malformed"
    fi
    if [[ "$reason" == 'renamed to:'* ]]; then
      [[ "$reason" == 'renamed to: '* ]] || series_refuse "retired-features.txt line $line_number is malformed"
      target="${reason#renamed to: }"
      series_contains "$new_features" "$target" || series_refuse "renamed target missing: $target"
    fi
    retired+="$subject"$'\n'
  done <<< "$data"
}

series_base_is_older() {
  local LC_ALL=C
  local left="${1#v}" right="${2#v}" a b _
  for _ in 1 2 3; do
    a="${left%%.*}" b="${right%%.*}"
    left="${left#*.}" right="${right#*.}"
    a="${a#"${a%%[!0]*}"}" b="${b#"${b%%[!0]*}"}"
    if [ "${#a}" -ne "${#b}" ]; then
      [ "${#a}" -lt "${#b}" ]
      return
    elif [ "$a" != "$b" ]; then
      [[ "$a" < "$b" ]]
      return
    fi
  done
  return 1
}

series_guard() {
  local repo="$1" new="$2" running="$3" verify
  local canonical_upstream='https://github.com/router-for-me/CLIProxyAPI.git' upstream_url
  local verified_series verify_error new_series running_series='' new_features=$'\n' retired=$'\n' line subject
  local kept running_base downgrade dropped_count=0 dropped=''
  verify="${BASH_SOURCE[0]%/*}/verify-series.sh"
  upstream_url="${FLEET_UPSTREAM_URL:-$canonical_upstream}"
  SERIES_UPSTREAM=canonical
  if [ "$upstream_url" != "$canonical_upstream" ]; then
    SERIES_UPSTREAM="$upstream_url"
    printf 'WARNING: non-canonical upstream %s\n' "$upstream_url" >&2
  fi

  [ "$(git -C "$repo" remote get-url --all upstream 2>/dev/null)" = "$upstream_url" ] || \
    series_refuse "upstream remote must be $upstream_url"
  series_fetch --prune origin '+refs/heads/fleet:refs/remotes/origin/fleet' \
    '+refs/heads/fleet-on-v*:refs/remotes/origin/fleet-on-v*' '+refs/heads/carry/v*:refs/remotes/origin/carry/v*'
  series_fetch --no-prune upstream '+refs/heads/main:refs/remotes/upstream/main' 'refs/tags/v*:refs/tags/v*'

  series_verify "$new" || series_refuse "new build is not a fleet series: $verify_error"
  new_series="$verified_series"
  [ "$(git -C "$repo" cat-file -t "$new" 2>/dev/null)" = commit ] || \
    series_refuse "new build is not a fleet series: unknown commit: $new"
  SERIES_BASE="$(series_base_tag "$new_series")" || \
    series_refuse 'new build is not a fleet series: missing or invalid base record'
  kept="$(series_kept_refs "$new")" || series_refuse "cannot read origin refs containing new commit $new"
  [ -n "$kept" ] || series_refuse "new commit $new is not kept on origin fleet, fleet-on-v* or carry/v*: push it as carry/$SERIES_BASE first"
  SERIES_FEATURE_COUNT=0
  while IFS= read -r line; do
    [[ "$line" =~ ^feature\ [0-9a-f]{40}\ (.*)$ ]] || continue
    subject="${BASH_REMATCH[1]}"
    new_features+="$subject"$'\n'
    SERIES_FEATURE_COUNT=$((SERIES_FEATURE_COUNT + 1))
  done <<< "$new_series"

  if [ "${DEPLOY_ALLOW_DROPPING_RUNNING+x}" = x ] && [ "$DEPLOY_ALLOW_DROPPING_RUNNING" != "$running" ]; then
    series_refuse "DEPLOY_ALLOW_DROPPING_RUNNING must equal running commit $running (new commit $new)"
  fi
  series_read_running
  series_read_retired
  [ -n "$running_series" ] || return 0

  while IFS= read -r line; do
    [[ "$line" =~ ^feature\ [0-9a-f]{40}\ (.*)$ ]] || continue
    subject="${BASH_REMATCH[1]}"
    if ! series_contains "$new_features" "$subject" && ! series_contains "$retired" "$subject"; then
      dropped_count=$((dropped_count + 1))
      if [ "$dropped_count" -le 20 ]; then
        dropped+="$subject"$'\n'
      fi
    fi
  done <<< "$running_series"
  if [ "$dropped_count" -gt 0 ]; then
    series_running_refusal "the new build drops $dropped_count running feature(s):" "$dropped"
  fi
  if series_base_is_older "$SERIES_BASE" "$running_base"; then
    downgrade="the new build's base $SERIES_BASE is older than the running base $running_base; use --rollback"
    if [ "${DEPLOY_ALLOW_DROPPING_RUNNING-}" = "$running" ]; then
      series_running_refusal "$downgrade"
    fi
    series_refuse "$downgrade"
  fi
}

series_preflight_summary() {
  printf 'preflight ok new=%s running=%s base=%s features=%s upstream=%s\n' "$1" "$2" "$SERIES_BASE" "$SERIES_FEATURE_COUNT" "$SERIES_UPSTREAM"
}
