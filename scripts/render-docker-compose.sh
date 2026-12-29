#!/bin/sh
set -eu
image=${1:?usage: render-docker-compose.sh IMAGE OUTPUT_DIR}
out=${2:?output directory required}
case "$image" in
  *[!a-zA-Z0-9._:/-]*|*'@'*|'') echo "Invalid image reference" >&2; exit 1 ;;
esac
root=$(CDPATH='' cd -- "$(dirname -- "$0")/.." && pwd)
mkdir -p "$out"
sed "s|@HOST_MCP_IMAGE@|$image|g" "$root/deploy/docker/compose.yaml" > "$out/compose.yaml"
cp "$root/deploy/docker/env.example" "$out/env.example"
for mode in traefik traefik-cloudflared ngrok; do
  cp "$root/deploy/docker/compose.$mode.yaml" "$out/compose.$mode.yaml"
done
