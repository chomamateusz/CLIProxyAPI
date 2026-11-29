#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
TEST_ROOT="$(mktemp -d "${TMPDIR:-${HOME}/repositories/claude-tmp}/cliproxy-verify-series-test.XXXXXX")"
trap 'rm -rf "$TEST_ROOT"' EXIT
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_ALLOW_PROTOCOL=file
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
REPO="$TEST_ROOT/repo"
export FLEET_UPSTREAM_URL="$TEST_ROOT/upstream.git"
git init --quiet --bare "$FLEET_UPSTREAM_URL"
git init --quiet --initial-branch=fleet "$REPO"
git -C "$REPO" remote add upstream "$FLEET_UPSTREAM_URL"
git -C "$REPO" config user.name 'Verify series test'
git -C "$REPO" config user.email verify-series@example.invalid

commit() {
  git -C "$REPO" commit --quiet --allow-empty -m "$1"
  git -C "$REPO" rev-parse HEAD
}

verify() {
  bash "$SCRIPT_DIR/verify-series.sh" --repo "$REPO" "$@"
}

fail() {
  printf 'FAIL: %s\n' "$1" >&2
  [ ! -f "$TEST_ROOT/error" ] || cat "$TEST_ROOT/error" >&2
  exit 1
}

refuses() {
  local reason="$1" status=0
  shift
  verify --print "$@" > "$TEST_ROOT/output" 2> "$TEST_ROOT/error" || status=$?
  [ "$status" -eq 1 ] || fail "expected exit 1 for: $reason (got $status)"
  [ ! -s "$TEST_ROOT/output" ] || fail 'refused series printed a partial result'
  grep -Fq "series refused: $reason" "$TEST_ROOT/error" || fail "missing reason: $reason"
  printf 'PASS: refuses %s\n' "$reason"
}

OLD="$(commit 'older upstream release')"
git -C "$REPO" tag v1.9.0 "$OLD"
BASE="$(commit 'upstream working tree')"
git -C "$REPO" tag -a v1.10.0 -m 'release' "$BASE"
git -C "$REPO" tag v1.10.0-rc1 "$BASE"
git -C "$REPO" push --quiet upstream "$BASE:refs/heads/main" refs/tags/v1.9.0 refs/tags/v1.10.0
git -C "$REPO" update-ref refs/remotes/upstream/main "$BASE"
FEATURE="$(commit '✨ Add feature with [literal] characters')"
FIXUP="$(commit 'fixup! ✨ Add feature with [literal] characters')"
OTHER="$(GIT_COMMITTER_DATE='2026-01-02T00:34:56+12:00' commit '♻️ Refactor a separate feature')"
git -C "$REPO" tag v9.0.0 "$OTHER"
git -C "$REPO" tag v10.0 "$OTHER"
printf 'base v1.10.0 %s\nfeature %s ✨ Add feature with [literal] characters\nfixup %s ✨ Add feature with [literal] characters\nfeature %s ♻️ Refactor a separate feature\n' \
  "$BASE" "$FEATURE" "$FIXUP" "$OTHER" > "$TEST_ROOT/expected"
verify --print "$OTHER" > "$TEST_ROOT/output" 2> "$TEST_ROOT/error"
diff -u "$TEST_ROOT/expected" "$TEST_ROOT/output"
grep -Fxq "WARNING: non-canonical upstream $FLEET_UPSTREAM_URL" "$TEST_ROOT/error" || fail 'missing upstream warning on stderr'
[ -z "$(verify 2> "$TEST_ROOT/error")" ] || fail 'successful verification without --print wrote to stdout'
printf 'PASS: nearest upstream release, annotated tag, features and fixup\n'

REPLACEMENT="$(git -C "$REPO" commit-tree -p "$FIXUP" -m '✨ Alternate feature' "$OTHER^{tree}")"
git -C "$REPO" replace "$OTHER" "$REPLACEMENT"
verify --print "$OTHER" > "$TEST_ROOT/output" 2> "$TEST_ROOT/error"
diff -u "$TEST_ROOT/expected" "$TEST_ROOT/output"
git -C "$REPO" replace -d "$OTHER" >/dev/null
printf 'PASS: verifier reads the real commit even with a local replacement ref\n'

BUILD_DIST="$TEST_ROOT/build output"
BUILD="$REPO/scripts/fleet/build.sh"
mkdir -p "$REPO/scripts/fleet" "$TEST_ROOT/no-build"
printf '/scripts/\n' >> "$REPO/.git/info/exclude"
[ -f "$SCRIPT_DIR/build.sh" ] || fail 'missing build recipe'
cp "$SCRIPT_DIR/"{build,verify-series}.sh "$REPO/scripts/fleet/"
cat > "$TEST_ROOT/no-build/go" <<'SHIM'
#!/usr/bin/env bash
: > "$TEST_GO_CALLED"
exit 99
SHIM
chmod +x "$TEST_ROOT/no-build/go"
export TEST_GO_CALLED="$TEST_ROOT/go-called"
PATH="$TEST_ROOT/no-build:$PATH" bash "$BUILD" --print "$BUILD_DIST" > "$TEST_ROOT/output" 2> "$TEST_ROOT/error" || fail 'build --print failed'
{
  printf 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build'
  printf ' %q' "-ldflags=-s -w -X 'main.Version=1.10.0-fleet.${OTHER:0:8}' -X 'main.Commit=$OTHER' -X 'main.BuildDate=2026-01-01T12:34:56Z'" \
    -o "$BUILD_DIST/fleet-${OTHER:0:8}/cli-proxy-api" ./cmd/server/
  printf '\n'
} > "$TEST_ROOT/build-expected"
diff -u "$TEST_ROOT/build-expected" "$TEST_ROOT/output" || fail 'wrong build recipe'
[ ! -e "$TEST_GO_CALLED" ] && [ ! -e "$BUILD_DIST" ] || fail '--print called Go or created an artifact directory'
printf 'PASS: build --print renders the exact recipe without touching Go or dist\n'

printf 'untracked\n' > "$REPO/untracked"
build_status=0
PATH="$TEST_ROOT/no-build:$PATH" bash "$BUILD" "$BUILD_DIST" > "$TEST_ROOT/output" 2> "$TEST_ROOT/error" || build_status=$?
if [ "$build_status" -ne 1 ] || ! grep -Fq 'worktree is dirty' "$TEST_ROOT/error"; then
  fail 'build did not refuse the dirty checkout'
fi
[ ! -e "$TEST_GO_CALLED" ] && [ ! -e "$BUILD_DIST" ] || fail 'dirty build reached Go or created an artifact directory'
printf 'PASS: build refuses a dirty checkout before calling Go\n'
refuses 'worktree is dirty' "$OTHER"
verify --commit-only --print "$OTHER" > "$TEST_ROOT/output"
diff -u "$TEST_ROOT/expected" "$TEST_ROOT/output"
printf 'PASS: commit-only ignores a dirty checkout\n'

git -C "$REPO" add -- untracked
refuses 'worktree is dirty' "$OTHER"
git -C "$REPO" rm --quiet --force -- untracked

git -C "$REPO" checkout --quiet -b side "$BASE"
SIDE="$(commit '🐛 Add side feature')"
git -C "$REPO" checkout --quiet fleet
git -C "$REPO" merge --quiet --no-ff -m 'merge branch' "$SIDE"
refuses 'merge commit above v1.10.0:' HEAD

git -C "$REPO" checkout --quiet -b invalid-subject "$BASE"
BAD="$(commit 'Add a feature with no GitMoji')"
refuses 'subject must start with one GitMoji and a description:' "$BAD"
git -C "$REPO" checkout --quiet -b missing-fixup "$BASE"
commit 'fixup! ✨ Not yet added' >/dev/null
commit '✨ Not yet added' >/dev/null
refuses 'fixup has no earlier feature: ✨ Not yet added' HEAD
git -C "$REPO" checkout --quiet -b duplicate "$FEATURE"
BAD="$(commit '✨ Add feature with [literal] characters')"
refuses 'duplicate feature subject:' "$BAD"
git -C "$REPO" checkout --quiet -b squash "$BASE"
BAD="$(commit 'squash! ✨ Not a fixup')"
refuses 'subject must start with one GitMoji and a description:' "$BAD"

for subject in ' ✨ Leading space' '✨ Trailing space ' $'✨ Embedded\ttab' $'✨ Embedded\rreturn' \
  ' fixup! ✨ Add feature with [literal] characters' 'amend! ✨ Add feature with [literal] characters'; do
  git -C "$REPO" checkout --quiet --detach "$FEATURE"
  git -C "$REPO" commit --quiet --allow-empty --cleanup=verbatim -m "$subject"
  refuses 'subject must start with one GitMoji and a description:' HEAD
done

git -C "$REPO" checkout --quiet --detach "$FEATURE"
git -C "$REPO" commit --quiet --allow-empty --cleanup=verbatim -m $'✨ Correct subject\nbody with no separator'
refuses 'commit message needs a blank line after the subject' HEAD
git -C "$REPO" checkout --quiet --detach "$FEATURE"
git -C "$REPO" commit --quiet --allow-empty --cleanup=verbatim -m $'✨ Correct subject\r\n\r\nbody\r\n'
refuses 'CRLF line endings' HEAD

git -C "$REPO" switch --quiet --orphan no-release
ORPHAN="$(commit 'not an upstream release')"
git -C "$REPO" update-ref refs/remotes/upstream/main "$ORPHAN"
git -C "$REPO" tag v2.0.0-rc1 "$ORPHAN"
refuses 'no upstream release tag on first-parent history' "$ORPHAN"

git -C "$REPO" update-ref refs/remotes/upstream/main "$BASE"
git -C "$REPO" tag v9.1.0 "$OLD"
refuses 'cannot verify upstream publication of v9.1.0: tag is not published' "$OLD"
git -C "$REPO" tag -d v9.1.0 >/dev/null
verify --print "$OLD" > "$TEST_ROOT/output"
grep -Fxq "base v1.9.0 $OLD" "$TEST_ROOT/output" || fail 'published lightweight tag was not verified'

git -C "$REPO" tag -a v9.2.0 -m 'local-only tag' "$BASE"
refuses 'cannot verify upstream publication of v9.2.0: tag is not published' "$BASE"
git -C "$REPO" tag -d v9.2.0 >/dev/null

git --git-dir="$FLEET_UPSTREAM_URL" update-ref refs/tags/v1.10.0 "$OLD"
refuses 'cannot verify upstream publication of v1.10.0: it points to a different commit' "$BASE"
git -C "$REPO" remote set-url upstream "$TEST_ROOT/missing.git"
FLEET_UPSTREAM_URL="$TEST_ROOT/missing.git" refuses 'cannot verify upstream publication of v1.10.0: upstream is unreachable' "$BASE"

printf 'All verify series tests passed.\n'
