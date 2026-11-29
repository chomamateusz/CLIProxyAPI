#!/usr/bin/env bash

series_fixture() {
  TEST_ROOT="$(cd -- "$TEST_ROOT" && pwd -P)"
  REPO="$TEST_ROOT/repo"
  export TEST_UPSTREAM="$TEST_ROOT/upstream.git"
  export FLEET_UPSTREAM_URL="$TEST_UPSTREAM"
  export TEST_GIT_EVENTS="$TEST_ROOT/git-events"
  TEST_REAL_GIT="$(command -v git)"
  export TEST_REAL_GIT
  git init --quiet --bare "$TEST_ROOT/origin.git"
  git init --quiet --bare "$TEST_UPSTREAM"
  git init --quiet --initial-branch=fleet "$REPO"
  git -C "$REPO" config user.name 'Fleet test'
  git -C "$REPO" config user.email fleet-test@example.invalid
  mkdir -p "$REPO/scripts/fleet"
  cp "$SCRIPT_DIR/"{gate-deploy,deploy,series-guard,verify-series}.sh "$REPO/scripts/fleet/"
  printf 'base\n' > "$REPO/feature"
  git -C "$REPO" add .
  git -C "$REPO" commit --quiet -m 'upstream release'
  BASE="$(git -C "$REPO" rev-parse HEAD)"
  git -C "$REPO" tag -a v1.9.0 -m 'upstream release'
  git -C "$REPO" push --quiet "$TEST_UPSTREAM" HEAD:refs/heads/main refs/tags/v1.9.0
  printf 'new\n' > "$REPO/feature"
  git -C "$REPO" commit --quiet -am '✨ Add fleet feature'
  NEW="$(git -C "$REPO" rev-parse HEAD)"
  git -C "$REPO" checkout --quiet -b fleet-on-v1.9.0 "$BASE"
  printf 'keep this feature\n' > "$REPO/running-feature"
  git -C "$REPO" add running-feature
  git -C "$REPO" commit --quiet -m '🐛 Running-only feature must not disappear'
  DIVERGED="$(git -C "$REPO" rev-parse HEAD)"
  export BASE NEW DIVERGED
  git -C "$REPO" checkout --quiet fleet
  git -C "$REPO" remote add origin "$TEST_ROOT/origin.git"
  git -C "$REPO" remote add upstream "$TEST_UPSTREAM"
  git -C "$REPO" push --quiet --all origin

  mkdir -p "$TEST_ROOT/git-shims"
  cat > "$TEST_ROOT/git-shims/git" <<'SHIM'
#!/usr/bin/env bash
set -euo pipefail
if [ "${1-}" = -C ] && [ "${3-}" = fetch ]; then
  printf '%s\n' "$*" >> "$TEST_GIT_EVENTS"
fi
exec "$TEST_REAL_GIT" "$@"
SHIM
  chmod +x "$TEST_ROOT/git-shims/git"
  export PATH="$TEST_ROOT/git-shims:$PATH"
}
