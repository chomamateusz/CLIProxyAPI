#!/usr/bin/env bash
set -euo pipefail

export GIT_NO_REPLACE_OBJECTS=1

refuse() {
  printf 'build refused: %s\n' "$1" >&2
  exit 1
}

print_only=false
if [ "${1-}" = --print ]; then
  print_only=true
  shift
fi
[ "$#" -le 1 ] || refuse 'usage: build.sh [--print] [dist root]'
dist_root="${1-dist}"
[[ -n "$dist_root" && "$dist_root" != -* ]] || refuse 'usage: build.sh [--print] [dist root]'

script_dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)" || refuse 'cannot locate the build script'
cd -- "$script_dir/../.." || refuse 'cannot enter the repository'
revision="$(git rev-parse --verify HEAD)" || refuse 'cannot read HEAD'
[[ "$revision" =~ ^[0-9a-f]{40}$ ]] || refuse 'HEAD is not a 40-hex commit'
series="$(bash "$script_dir/verify-series.sh" --print "$revision")" || refuse 'cannot verify the fleet series'
base_line="${series%%$'\n'*}"
[[ "$base_line" =~ ^base\ v([0-9]+\.[0-9]+\.[0-9]+)\ [0-9a-f]{40}$ ]] || refuse 'missing or invalid base record'
short="${revision:0:8}"
version="${BASH_REMATCH[1]}-fleet.$short"
build_date="$(TZ=UTC0 git show -s --format=%cd --date='format-local:%Y-%m-%dT%H:%M:%SZ' "$revision")" || refuse 'cannot read the HEAD committer date'
[[ "$build_date" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$ ]] || refuse 'invalid HEAD committer date'
artifact="$dist_root/fleet-$short/cli-proxy-api"
args=(build "-ldflags=-s -w -X 'main.Version=$version' -X 'main.Commit=$revision' -X 'main.BuildDate=$build_date'" -o "$artifact" ./cmd/server/)

if "$print_only"; then
  printf 'CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go'
  printf ' %q' "${args[@]}"
  printf '\n'
  exit 0
fi

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go "${args[@]}" || refuse 'Go build failed'
info="$(go version -m "$artifact")" || refuse 'cannot read the binary build info'
if ! grep -Fxq -- $'\tbuild\tvcs.revision='"$revision" <<< "$info" || ! grep -Fxq -- $'\tbuild\tvcs.modified=false' <<< "$info"; then
  refuse "binary build info must contain vcs.revision=$revision and vcs.modified=false"
fi
if command -v sha256sum >/dev/null 2>&1; then
  digest="$(sha256sum < "$artifact")" || refuse 'cannot hash the binary'
else
  digest="$(shasum -a 256 < "$artifact")" || refuse 'cannot hash the binary'
fi
printf '%s\nsha256=%s\n' "$artifact" "${digest%% *}"
