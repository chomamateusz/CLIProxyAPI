#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
TEST_ROOT="$(mktemp -d "${TMPDIR:-${HOME}/repositories/claude-tmp}/cliproxy-series-guard-test.XXXXXX")"
trap 'rm -rf "$TEST_ROOT"' EXIT
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null
export GIT_CEILING_DIRECTORIES="$TEST_ROOT" GIT_ALLOW_PROTOCOL=file
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE DEPLOY_ALLOW_DROPPING_RUNNING
# shellcheck source-path=SCRIPTDIR
# shellcheck source=test-series-fixture.sh
source "$SCRIPT_DIR/test-series-fixture.sh"
series_fixture

NEW_SUBJECT='✨ Add fleet feature'
DROPPED_SUBJECT='🐛 Running-only feature must not disappear'
UNKNOWN=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa
UPSTREAM_URL="$TEST_UPSTREAM"
CASES=0

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  [ ! -f "$TEST_ROOT/output" ] || cat "$TEST_ROOT/output" >&2
  exit 1
}

pass() {
  CASES=$((CASES + 1))
  printf 'PASS: %s\n' "$1"
}

run_guard() {
  RESULT=0
  bash -eu -o pipefail -c '
    source "$1"
    series_guard "$2" "$3" "$4"
    series_preflight_summary "$3" "$4"
  ' bash "${GUARD_SCRIPT:-$SCRIPT_DIR/series-guard.sh}" "$REPO" "$1" "$2" > "$TEST_ROOT/output" 2>&1 || RESULT=$?
}

expect_line() {
  grep -Fxq -- "$1" "$TEST_ROOT/output" || fail "missing line: $1"
}

expect_refusal() {
  [ "$RESULT" -eq 1 ] || fail "expected refusal, got $RESULT"
  grep -Fq -- "gate deploy refused: $1" "$TEST_ROOT/output" || fail "missing refusal: $1"
  if grep -q '^preflight ok' "$TEST_ROOT/output"; then fail 'refusal printed a success summary'; fi
}

expect_success() {
  [ "$RESULT" -eq 0 ] || fail "expected success, got $RESULT"
  expect_line "preflight ok new=$1 running=$2 base=$3 features=$4 upstream=$UPSTREAM_URL"
  expect_line "WARNING: non-canonical upstream $UPSTREAM_URL"
}

running_refusal() {
  local new="$1" running="$2" base="$3" count="$4" reason="$5"
  run_guard "$new" "$running"
  expect_refusal "$reason"
  expect_line "If intentional, set DEPLOY_ALLOW_DROPPING_RUNNING=$running for one invocation."
  DEPLOY_ALLOW_DROPPING_RUNNING="$running" run_guard "$new" "$running"
  expect_success "$new" "$running" "$base" "$count"
  expect_line "WARNING: DEPLOY_ALLOW_DROPPING_RUNNING=$running; $reason"
}

commit() {
  git -C "$REPO" commit --quiet --allow-empty -m "$1"
  git -C "$REPO" rev-parse HEAD
}

retirement_commit() {
  git -C "$REPO" checkout --quiet --detach "$NEW"
  cat > "$REPO/scripts/fleet/retired-features.txt"
  local candidate
  git -C "$REPO" add -- scripts/fleet/retired-features.txt
  candidate="$(commit '📝 Record retirements')"
  git -C "$REPO" push --quiet origin "$candidate:refs/heads/carry/v1.9.0--$candidate"
  printf '%s\n' "$candidate"
}

run_guard "$NEW" "$BASE"
expect_success "$NEW" "$BASE" v1.9.0 1
pass 'G0–G9 accept a valid unmodified series and a running release'

DEPLOY_ALLOW_DROPPING_RUNNING="$BASE" run_guard "$NEW" "$BASE"
expect_success "$NEW" "$BASE" v1.9.0 1
if grep -q '^WARNING: DEPLOY_ALLOW_DROPPING_RUNNING=' "$TEST_ROOT/output"; then fail 'override warning emitted without a running-build refusal'; fi
DEPLOY_ALLOW_DROPPING_RUNNING="$NEW" run_guard "$NEW" "$BASE"
expect_refusal "DEPLOY_ALLOW_DROPPING_RUNNING must equal running commit $BASE (new commit $NEW)"
DEPLOY_ALLOW_DROPPING_RUNNING='' run_guard "$NEW" "$BASE"
expect_refusal "DEPLOY_ALLOW_DROPPING_RUNNING must equal running commit $BASE (new commit $NEW)"
pass 'an override is not a wildcard, and a stale value is refused even on a valid deployment'

: > "$TEST_GIT_EVENTS"
git -C "$REPO" remote set-url upstream https://example.invalid/not-upstream.git
DEPLOY_ALLOW_DROPPING_RUNNING="$BASE" run_guard "$NEW" "$BASE"
expect_refusal "upstream remote must be $UPSTREAM_URL"
[ ! -s "$TEST_GIT_EVENTS" ] || fail 'fetch started with an invalid upstream URL'
git -C "$REPO" remote set-url upstream "$UPSTREAM_URL"
pass 'G0 refuses a wrong upstream before fetch, even with the override'

git -C "$REPO" remote set-url origin "$TEST_ROOT/missing.git"
DEPLOY_ALLOW_DROPPING_RUNNING="$BASE" run_guard "$NEW" "$BASE"
expect_refusal "git fetch failed in $REPO: fatal:"
[ "$(grep -vc '^WARNING: non-canonical upstream ' "$TEST_ROOT/output")" -eq 1 ] || fail 'fetch refusal must expose only the first stderr line'
git -C "$REPO" remote set-url origin "$TEST_ROOT/origin.git"
pass 'G1 refuses failed fetches and reports the first stderr line'

printf 'dirty\n' > "$REPO/dirty"
DEPLOY_ALLOW_DROPPING_RUNNING="$BASE" run_guard "$NEW" "$BASE"
expect_refusal 'new build is not a fleet series: worktree is dirty'
mv "$REPO/dirty" "$TEST_ROOT/was-dirty"
DEPLOY_ALLOW_DROPPING_RUNNING="$BASE" run_guard "$UNKNOWN" "$BASE"
expect_refusal "new build is not a fleet series: unknown commit: $UNKNOWN"
pass 'G2 requires a known, valid candidate and a clean worktree, even with the override'

git -C "$REPO" checkout --quiet --detach "$NEW"
UNKEPT_NEW="$(commit '✨ Add an unpublished feature')"
DEPLOY_ALLOW_DROPPING_RUNNING="$BASE" run_guard "$UNKEPT_NEW" "$BASE"
expect_refusal "new commit $UNKEPT_NEW is not kept on origin fleet, fleet-on-v* or carry/v*: push it as carry/v1.9.0 first"
git -C "$REPO" push --quiet origin "$UNKEPT_NEW:refs/heads/series/test"
run_guard "$UNKEPT_NEW" "$BASE"
expect_refusal "new commit $UNKEPT_NEW is not kept on origin"
git -C "$REPO" push --quiet origin "$UNKEPT_NEW:refs/heads/carry/v1.9.0"
run_guard "$UNKEPT_NEW" "$BASE"
expect_success "$UNKEPT_NEW" "$BASE" v1.9.0 2
git --git-dir="$TEST_ROOT/origin.git" update-ref -d refs/heads/carry/v1.9.0 "$UNKEPT_NEW"
git -C "$REPO" checkout --quiet fleet
pass 'G2 refuses a local or unkept candidate even with the override, then accepts it on a carry ref'

running_refusal "$NEW" unidentified v1.9.0 1 'the running commit cannot be identified'
pass 'G3/R1 refuses an unidentified running build; exact override can continue'

: > "$TEST_GIT_EVENTS"
running_refusal "$NEW" "$UNKNOWN" v1.9.0 1 "running commit $UNKNOWN is unknown on origin"
grep -Fq "origin $UNKNOWN" "$TEST_GIT_EVENTS" || fail 'no direct fetch attempted for the unknown running commit'
pass 'G4/R2 attempts a direct fetch before refusing a running SHA; exact override can continue'

git clone --quiet --branch fleet "$TEST_ROOT/origin.git" "$TEST_ROOT/other"
git -C "$TEST_ROOT/other" -c user.name=Fleet-test -c user.email=fleet-test@example.invalid \
  commit --quiet --allow-empty -m '⚡ Keep on an unrelated branch only'
UNKEPT="$(git -C "$TEST_ROOT/other" rev-parse HEAD)"
git -C "$TEST_ROOT/other" push --quiet origin HEAD:refs/heads/unkept
if git -C "$REPO" cat-file -e "$UNKEPT" 2>/dev/null; then fail 'remote-only SHA already exists locally'; fi
running_refusal "$NEW" "$UNKEPT" v1.9.0 1 "running commit $UNKEPT is not kept on origin fleet, fleet-on-v* or carry/v*"
expect_line "WARNING: DEPLOY_ALLOW_DROPPING_RUNNING=$UNKEPT; the new build drops 1 running feature(s):"
expect_line '⚡ Keep on an unrelated branch only'
git -C "$REPO" cat-file -e "$UNKEPT" || fail 'the direct fetch did not bring in the running SHA'
pass 'G5/R3 refuses a fetched running commit kept only on an unrelated branch'

git -C "$REPO" push --quiet origin "$NEW:refs/heads/carry/v1.9.0"
git -C "$REPO" push --quiet origin "$UNKEPT:refs/heads/carry/v1.10.0"
run_guard "$NEW" "$UNKEPT"
expect_refusal 'the new build drops 1 running feature(s):'
git --git-dir="$TEST_ROOT/origin.git" update-ref -d refs/heads/carry/v1.10.0
run_guard "$NEW" "$UNKEPT"
expect_refusal "running commit $UNKEPT is not kept on origin fleet, fleet-on-v* or carry/v*"
pass 'G5 accepts a live carry ref but not a stale tracking ref'

git -C "$REPO" checkout --quiet -b legacy
GIT_MERGE_AUTOEDIT=no git -C "$REPO" merge --quiet --no-ff -m 'merge feature branch' "$DIVERGED"
LEGACY="$(git -C "$REPO" rev-parse HEAD)"
git -C "$REPO" push --quiet origin "$LEGACY:refs/heads/fleet-on-v1.9.0--legacy"
git -C "$REPO" checkout --quiet fleet
running_refusal "$NEW" "$LEGACY" v1.9.0 1 "running build is not a fleet series: merge commit above v1.9.0: $LEGACY"
DEPLOY_ALLOW_DROPPING_RUNNING="$BASE" run_guard "$LEGACY" "$BASE"
expect_refusal 'new build is not a fleet series: merge commit above'
pass 'G6/R4 permits only an exact override for the running legacy merge'

MALFORMED="$(retirement_commit < <(printf '# heading\n\nmissing tab\n'))"
MISSING_RENAME="$(retirement_commit < <(printf '%s\trenamed to: ✨ Missing new feature\n' "$DROPPED_SUBJECT"))"
RETIRED="$(retirement_commit < <(printf '%s\tProvided by upstream now\n' "$DROPPED_SUBJECT"))"
RENAMED="$(retirement_commit < <(printf '%s\trenamed to: %s' "$DROPPED_SUBJECT" "$NEW_SUBJECT"))"
NUL_MANIFEST="$(retirement_commit < <(printf '%s\000%s\tReason\n' "${DROPPED_SUBJECT% disappear}" ' disappear'))"
CR_MANIFEST="$(retirement_commit < <(printf '%s\tReason\r\n' "$DROPPED_SUBJECT"))"
git -C "$REPO" checkout --quiet fleet
DEPLOY_ALLOW_DROPPING_RUNNING="$DIVERGED" run_guard "$MALFORMED" "$DIVERGED"
expect_refusal 'retired-features.txt line 3 is malformed'
DEPLOY_ALLOW_DROPPING_RUNNING=unidentified run_guard "$MALFORMED" unidentified
expect_refusal 'retired-features.txt line 3 is malformed'
DEPLOY_ALLOW_DROPPING_RUNNING="$DIVERGED" run_guard "$MISSING_RENAME" "$DIVERGED"
expect_refusal 'renamed target missing: ✨ Missing new feature'
run_guard "$RETIRED" "$DIVERGED"
expect_success "$RETIRED" "$DIVERGED" v1.9.0 2
run_guard "$RENAMED" "$DIVERGED"
expect_success "$RENAMED" "$DIVERGED" v1.9.0 2
pass 'G7/R5 reads retirements from the candidate tree and verifies rename targets without an override'

for manifest in "$NUL_MANIFEST" "$CR_MANIFEST"; do
  run_guard "$manifest" "$DIVERGED"
  expect_refusal 'retired-features.txt must not contain NUL bytes or carriage returns'
  DEPLOY_ALLOW_DROPPING_RUNNING="$DIVERGED" run_guard "$manifest" "$DIVERGED"
  expect_refusal 'retired-features.txt must not contain NUL bytes or carriage returns'
done
pass 'G7/R5 refuses binary retirement manifests even with the exact override'

NO_RENAME_SPACE="$(retirement_commit < <(printf '%s\trenamed to:%s\n' "$DROPPED_SUBJECT" "$NEW_SUBJECT"))"
TAB_IN_REASON="$(retirement_commit < <(printf '%s\tReason with a\ttab\n' "$DROPPED_SUBJECT"))"
git -C "$REPO" checkout --quiet fleet
for manifest in "$NO_RENAME_SPACE" "$TAB_IN_REASON"; do
  DEPLOY_ALLOW_DROPPING_RUNNING="$DIVERGED" run_guard "$manifest" "$DIVERGED"
  expect_refusal 'retired-features.txt line 1 is malformed'
done
pass 'G7/R5 refuses a rename without the space and a tab inside a reason'

running_refusal "$NEW" "$DIVERGED" v1.9.0 1 'the new build drops 1 running feature(s):'
expect_line "$DROPPED_SUBJECT"
pass 'G8/R6 lists the missing running feature, with or without the exact override'

git -C "$REPO" checkout --quiet -b many-features "$DIVERGED"
for ((i=1; i<=20; i++)); do commit "✨ Extra feature $i" >/dev/null; done
MANY="$(git -C "$REPO" rev-parse HEAD)"
git -C "$REPO" push --quiet origin "$MANY:refs/heads/carry/v1.9.1"
git -C "$REPO" checkout --quiet fleet
run_guard "$NEW" "$MANY"
expect_refusal 'the new build drops 21 running feature(s):'
expect_line "If intentional, set DEPLOY_ALLOW_DROPPING_RUNNING=$MANY for one invocation."
[ "$(grep -vc '^WARNING: non-canonical upstream ' "$TEST_ROOT/output")" -eq 22 ] || fail 'the dropped-feature list must have at most 20 entries'
expect_line '✨ Extra feature 19'
if grep -Fxq '✨ Extra feature 20' "$TEST_ROOT/output"; then fail 'showed a 21st dropped feature'; fi
pass 'G8 reports the total count and caps the list at 20'

git -C "$REPO" checkout --quiet -b upstream-next "$BASE"
NEXT_BASE="$(commit 'next upstream release')"
git -C "$REPO" tag v1.10.0 "$NEXT_BASE"
git -C "$REPO" push --quiet "$TEST_UPSTREAM" HEAD:refs/heads/main refs/tags/v1.10.0
commit "$NEW_SUBJECT" >/dev/null
CARRIED="$(commit "fixup! $NEW_SUBJECT")"
NEWER_UNKEPT="$(commit '✨ Keep this newer running feature')"
git -C "$REPO" push --quiet origin "$CARRIED:refs/heads/carry/v1.10.0" "$NEWER_UNKEPT:refs/heads/unkept-newer"
git -C "$REPO" checkout --quiet fleet
run_guard "$CARRIED" "$NEW"
expect_success "$CARRIED" "$NEW" v1.10.0 1

git -C "$REPO" checkout --quiet --detach "$BASE"
LEGACY_SUBJECT="$(commit 'Legacy feature with no GitMoji')"
git -C "$REPO" push --quiet origin "$LEGACY_SUBJECT:refs/heads/fleet-on-v1.9.0--subject"
git -C "$REPO" checkout --quiet fleet
LOCAL_TAG="$(git -C "$REPO" rev-parse refs/tags/v1.9.0)"
git --git-dir="$TEST_UPSTREAM" update-ref -d refs/tags/v1.9.0 "$LOCAL_TAG"
running_refusal "$CARRIED" "$LEGACY" v1.10.0 1 "running build is not a fleet series: merge commit above v1.9.0: $LEGACY"
running_refusal "$CARRIED" "$LEGACY_SUBJECT" v1.10.0 1 'running build is not a fleet series: subject must start with one GitMoji and a description: Legacy feature with no GitMoji'
DEPLOY_ALLOW_DROPPING_RUNNING="$NEW" run_guard "$CARRIED" "$NEW"
expect_refusal 'cannot verify upstream publication of v1.9.0: tag is not published'
git --git-dir="$TEST_UPSTREAM" update-ref refs/tags/v1.9.0 "$LOCAL_TAG"
pass 'G6/R4 checks legacy series shape before publication but still verifies a valid running series upstream'

DOWNGRADE="the new build's base v1.9.0 is older than the running base v1.10.0; use --rollback"
run_guard "$NEW" "$CARRIED"
expect_refusal "$DOWNGRADE"
DEPLOY_ALLOW_DROPPING_RUNNING="$CARRIED" run_guard "$NEW" "$CARRIED"
expect_refusal "$DOWNGRADE"
expect_line "WARNING: DEPLOY_ALLOW_DROPPING_RUNNING=$CARRIED; $DOWNGRADE"
pass 'G9/R7 compares numeric base tags, accepts a carry without commit ancestry, and does not count fixups as features'

DEPLOY_ALLOW_DROPPING_RUNNING="$NEWER_UNKEPT" run_guard "$NEW" "$NEWER_UNKEPT"
expect_refusal "$DOWNGRADE"
expect_line "WARNING: DEPLOY_ALLOW_DROPPING_RUNNING=$NEWER_UNKEPT; running commit $NEWER_UNKEPT is not kept on origin fleet, fleet-on-v* or carry/v*"
expect_line "WARNING: DEPLOY_ALLOW_DROPPING_RUNNING=$NEWER_UNKEPT; the new build drops 1 running feature(s):"
expect_line '✨ Keep this newer running feature'
expect_line "WARNING: DEPLOY_ALLOW_DROPPING_RUNNING=$NEWER_UNKEPT; $DOWNGRADE"
pass 'a readable unkept running series still reports drops and refuses a known base downgrade'

mkdir "$TEST_ROOT/noisy-verifier"
cp "$SCRIPT_DIR/series-guard.sh" "$TEST_ROOT/noisy-verifier/series-guard.sh"
export TEST_REAL_VERIFY="$SCRIPT_DIR/verify-series.sh"
cat > "$TEST_ROOT/noisy-verifier/verify-series.sh" <<'SHIM'
#!/usr/bin/env bash
set -euo pipefail
if [ "${@: -1}" = "${TEST_CRASH_FOR-}" ]; then
  printf 'fixture verifier crashed\n' >&2
  exit 42
fi
if [ "${@: -1}" = "${TEST_ERROR_FOR-}" ]; then
  printf 'series refused: %s\n' "$TEST_ERROR" >&2
  exit 1
fi
printf 'bash: warning: fixture locale warning\n' >&2
if [ "${@: -1}" = "${TEST_DROP_BASE_FOR-}" ]; then
  bash "$TEST_REAL_VERIFY" "$@" | sed '/^base /d'
else
  exec bash "$TEST_REAL_VERIFY" "$@"
fi
SHIM
GUARD_SCRIPT="$TEST_ROOT/noisy-verifier/series-guard.sh" run_guard "$NEW" "$CARRIED"
expect_refusal "the new build's base v1.9.0 is older than the running base v1.10.0; use --rollback"
GUARD_SCRIPT="$TEST_ROOT/noisy-verifier/series-guard.sh" TEST_DROP_BASE_FOR="$NEW" run_guard "$NEW" "$CARRIED"
expect_refusal 'new build is not a fleet series: missing or invalid base record'
GUARD_SCRIPT="$TEST_ROOT/noisy-verifier/series-guard.sh" TEST_DROP_BASE_FOR="$CARRIED" \
  DEPLOY_ALLOW_DROPPING_RUNNING="$CARRIED" run_guard "$NEW" "$CARRIED"
expect_refusal 'running build is not a fleet series: missing or invalid base record'
pass 'G9 uses verifier stdout only and refuses missing base records'

GUARD_SCRIPT="$TEST_ROOT/noisy-verifier/series-guard.sh" TEST_CRASH_FOR="$CARRIED" \
  DEPLOY_ALLOW_DROPPING_RUNNING="$CARRIED" run_guard "$NEW" "$CARRIED"
expect_refusal 'verifier exited with status 42 without a series refused: diagnostic: fixture verifier crashed'
for verifier_error in 'upstream/main is unknown' 'cannot read upstream release tags'; do
  GUARD_SCRIPT="$TEST_ROOT/noisy-verifier/series-guard.sh" TEST_ERROR_FOR="$CARRIED" TEST_ERROR="$verifier_error" \
    DEPLOY_ALLOW_DROPPING_RUNNING="$CARRIED" run_guard "$NEW" "$CARRIED"
  expect_refusal "$verifier_error"
  if grep -q '^WARNING: DEPLOY_ALLOW_DROPPING_RUNNING=' "$TEST_ROOT/output"; then fail 'override applied to verifier failure'; fi
done
pass 'G6/R4 refuses verifier crashes and upstream read failures even with the exact override'

ORIGINAL_TAG="$(git -C "$REPO" rev-parse refs/tags/v1.9.0)"
git --git-dir="$TEST_UPSTREAM" update-ref refs/tags/v1.9.0 "$NEXT_BASE"
DEPLOY_ALLOW_DROPPING_RUNNING="$BASE" run_guard "$NEW" "$BASE"
expect_refusal "git fetch failed in $REPO: From "
[ "$(git -C "$REPO" rev-parse refs/tags/v1.9.0)" = "$ORIGINAL_TAG" ] || fail 'local release tag was replaced'
pass 'G1 refuses a moved upstream tag without overwriting the local tag'

printf 'All %s series guard tests passed.\n' "$CASES"
