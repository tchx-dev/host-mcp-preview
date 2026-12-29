#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p dist
for arch in amd64 arm64; do
    CGO_ENABLED=0 GOOS=linux GOARCH="$arch" go build -trimpath -o "dist/host-mcp-linux-$arch" ./cmd/host-mcp
done
(cd dist && sha256sum host-mcp-linux-amd64 host-mcp-linux-arm64 > SHA256SUMS)
