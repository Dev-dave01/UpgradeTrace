#!/usr/bin/env bash
# Local release build: static binary per platform + checksums.
set -euo pipefail
VERSION=${1:?usage: release.sh <version>}
mkdir -p dist
for platform in linux/amd64 darwin/amd64 darwin/arm64; do
  os=${platform%/*}; arch=${platform#*/}
  out=dist/upgradetrace-${os}-${arch}
  CGO_ENABLED=0 GOOS=$os GOARCH=$arch \
    go build -ldflags="-s -w -X github.com/upgrade-trace/upgradetrace/internal/version.Version=$VERSION" \
    -o "$out" ./cmd/upgradetrace
  sha256sum "$out" > "$out.sha256"
done
ls -la dist/
