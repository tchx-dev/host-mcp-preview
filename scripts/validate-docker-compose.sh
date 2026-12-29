#!/bin/sh
set -eu
dir=${1:?release directory required}
export CLOUDFLARED_TUNNEL_TOKEN=validation-only NGROK_AUTHTOKEN=validation-only
unset NGROK_DOMAIN TRAEFIK_HOST TRAEFIK_NETWORK TRAEFIK_ENTRYPOINT
docker compose --env-file "$dir/env.example" -f "$dir/compose.yaml" config --quiet
for mode in traefik traefik-cloudflared ngrok; do
  docker compose --env-file "$dir/env.example" -f "$dir/compose.yaml" -f "$dir/compose.$mode.yaml" config --quiet
done
