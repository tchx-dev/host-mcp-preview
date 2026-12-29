#!/bin/bash
set -euo pipefail
[[ $(id -u) != 0 ]] || exit 1
[[ $# == 0 || ( $# == 1 && $1 == --purge ) ]] || exit 1
state=${XDG_STATE_HOME:-$HOME/.local/state}/host-mcp
conf=${XDG_CONFIG_HOME:-$HOME/.config}/host-mcp
units=${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user
share=${XDG_DATA_HOME:-$HOME/.local/share}/host-mcp
manifest=$state/installation.env
[[ -d $(dirname "$state") ]] || exit 0
exec 9<"$(dirname "$state")"; flock -n 9
[[ -f $manifest && ! -L $manifest ]] || exit 0
if [[ -e $state/lock ]]; then
  [[ -f $state/lock && ! -L $state/lock ]] || exit 1
  exec 8<"$state/lock"; flock -n 8
fi
mapfile -t files < <(tail -n +2 "$manifest")
if [[ $(head -n1 "$manifest") == traefik-cloudflared-docker ]]; then
  project=host-mcp-$(printf '%s' "$conf" | sha256sum | cut -c1-16)
  if grep -Fxq "$conf/docker-compose.yaml" "$manifest" && [[ -f $conf/docker-compose.yaml && ! -L $conf/docker-compose.yaml ]]; then
    docker compose -p "$project" -f "$conf/docker-compose.yaml" down
  fi
fi
# Stop ingress before the backend.
for ((i=${#files[@]}-1; i>=0; i--)); do
  f=${files[i]}
  case "$f" in "$units"/host-mcp-*.service) if [[ -f $f ]]; then systemctl --user disable --now "${f##*/}"; rm -f -- "$f"; fi;; esac
done
for f in "${files[@]}"; do
  case "$f" in "$units"/host-mcp.service|"$units"/host-mcp-traefik.service|"$units"/host-mcp-cloudflared.service|"$units"/host-mcp-ngrok.service)
    if [[ -f $f ]]; then systemctl --user disable --now "${f##*/}"; rm -f -- "$f"; fi;;
  esac
done
for f in "${files[@]}"; do
  case "$f" in
    "$HOME/.local/bin/host-mcp"|"$share/bin/traefik"|"$share/bin/cloudflared"|"$share/bin/ngrok") rm -f -- "$f";;
    "$conf/docker-compose.yaml") rm -f -- "$f";;
    "$conf/docker-traefik.yaml"|"$conf/docker-cloudflared.env"|"$conf/config.env"|"$conf/traefik.yaml"|"$conf/cloudflared.token"|"$conf/ngrok.yaml") if [[ ${1:-} == --purge ]]; then rm -f -- "$f"; fi;;
  esac
done
if [[ $(head -n1 "$manifest") != binary ]]; then systemctl --user daemon-reload; fi
rm -f -- "$manifest" "$state/restart-required" "$state/update-restart-required" "$share/uninstall.sh"
if [[ ${1:-} == --purge ]]; then
  rm -f -- "$state/lock"
  # Never recursively remove directories that may contain user files.
  for dir in "$share/bin" "$share" "$conf" "$state"; do
    rmdir -- "$dir" 2>/dev/null || true
  done
fi
echo "Uninstalled managed resources; user data preserved."
