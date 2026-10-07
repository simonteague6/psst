#!/bin/sh
# Build versioned standalone executables without bundling source listings.
set -eu
if [ "$#" -ne 2 ]; then
  echo 'usage: sh scripts/build-release.sh vMAJOR.MINOR.PATCH OUTPUT_DIR' >&2
  exit 2
fi
if ! printf '%s\n' "$1" | grep -Eq '^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'; then
  echo 'version must be vMAJOR.MINOR.PATCH (Semantic Versioning)' >&2
  exit 2
fi
version=$1
out=$2
repo=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
mkdir -p "$out"
out=$(CDPATH= cd -- "$out" && pwd)
cd "$repo"
for target in darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do
  os=${target%/*}
  arch=${target#*/}
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags "-s -w -X main.version=$version" -o "$out/psst_${version}_${os}_${arch}" ./cmd/psst
done
(
  cd "$out"
  shasum -a 256 psst_"$version"_* > SHA256SUMS
  shasum -a 256 -c SHA256SUMS
)
