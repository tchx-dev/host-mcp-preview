#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
dir=${1:-dist}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for arch in amd64 arm64; do
  mkdir -p "$tmp/host-mcp"
  cp deploy/native/install.sh deploy/native/uninstall.sh deploy/native/env.example "$tmp/host-mcp/"
  mkdir -p "$tmp/host-mcp/systemd"
  cp deploy/native/systemd/host-mcp.service "$tmp/host-mcp/systemd/"
  for provider in traefik cloudflared ngrok; do
    mkdir -p "$tmp/host-mcp/ingress/$provider"
    cp deploy/native/ingress/"$provider"/*.example deploy/native/ingress/"$provider"/compose.yaml "$tmp/host-mcp/ingress/$provider/"
  done
  mkdir -p "$tmp/host-mcp/ingress/traefik-cloudflared-docker"
  cp deploy/native/ingress/traefik-cloudflared-docker/compose.yaml "$tmp/host-mcp/ingress/traefik-cloudflared-docker/"
  install -m 755 "$dir/host-mcp-linux-$arch" "$tmp/host-mcp/host-mcp"
  tar -C "$tmp" -czf "$dir/host-mcp-linux-$arch.tar.gz" host-mcp
done
(cd "$dir"; sha256sum host-mcp-linux-amd64 host-mcp-linux-arm64 host-mcp-linux-amd64.tar.gz host-mcp-linux-arm64.tar.gz > SHA256SUMS)
