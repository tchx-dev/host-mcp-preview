#!/bin/bash
set -euo pipefail
umask 077
die(){ echo "$*" >&2; exit 1; }
[[ $(id -u) != 0 ]] || die "Run as the target non-root user"
cd -- "$(dirname -- "$0")"
[[ -x host-mcp ]] || die "Extract the release package first"
mode=${1:-install}
[[ $# -le 1 && ( $mode == install || $mode == --update ) ]] || die "Usage: install.sh [--update]"
bin=$HOME/.local/bin
conf=${XDG_CONFIG_HOME:-$HOME/.config}/host-mcp
units=${XDG_CONFIG_HOME:-$HOME/.config}/systemd/user
share=${XDG_DATA_HOME:-$HOME/.local/share}/host-mcp
state=${XDG_STATE_HOME:-$HOME/.local/state}/host-mcp
# Lock the stable state parent directory, not a file removed by purge.
mkdir -p "$(dirname "$state")"
exec 9<"$(dirname "$state")"; flock -n 9 || die "Another installation is running"
mkdir -p "$bin" "$conf" "$share" "$state"
# Coordinate with an existing legacy installation during migration.
if [[ -e $state/lock ]]; then
  [[ -f $state/lock && ! -L $state/lock ]] || die "Invalid legacy lock"
  exec 8<"$state/lock"; flock -n 8 || die "Another installation is running"
fi
manifest=$state/installation.env
if [[ $mode == --update ]]; then
  [[ -f $manifest && ! -L $manifest ]] || die "No managed installation"
  profile=$(head -n1 "$manifest")
  [[ ! -e $state/restart-required ]] || die "Finish the previous installation before updating"
else
[[ -f .env ]] || die "Extract the release package and copy env.example to .env"
declare -A cfg
while IFS= read -r line || [[ -n $line ]]; do
  [[ $line =~ ^[[:space:]]*(#|$) ]] && continue
  [[ $line =~ ^([A-Z_][A-Z0-9_]*)=(.*)$ ]] || die "Invalid .env entry"
  key=${BASH_REMATCH[1]}; val=${BASH_REMATCH[2]}
  [[ ! -v cfg[$key] ]] || die "Duplicate key: $key"
  case "$key" in INSTALL_PROFILE|HOST_MCP_AUTH_MODE|HOST_MCP_AUTH_ISSUER|HOST_MCP_AUTH_RESOURCE|HOST_MCP_AUTH_CLIENT_ID|HOST_MCP_AUTH_REQUIRED_SCOPES|HOST_MCP_LISTEN|HOST_MCP_ROOT|HOST_MCP_DISABLED_TOOLS|HOST_MCP_LOG_LEVEL|HOST_MCP_LOG_FORMAT|TRAEFIK_HOST|TRAEFIK_LISTEN|CLOUDFLARED_TUNNEL_TOKEN|NGROK_AUTHTOKEN|NGROK_DOMAIN|TRAEFIK_URL|TRAEFIK_SHA256|CLOUDFLARED_URL|CLOUDFLARED_SHA256|NGROK_URL|NGROK_SHA256) ;; *) die "Unknown key: $key";; esac
  cfg[$key]=$val
done < .env
profile=${cfg[INSTALL_PROFILE]:-binary}
case "$profile" in binary|standalone|traefik|cloudflared|traefik-cloudflared|traefik-cloudflared-docker|ngrok) ;; *) die "Unknown profile";; esac
fi
case "$profile" in binary|standalone|traefik|cloudflared|traefik-cloudflared|traefik-cloudflared-docker|ngrok) ;; *) die "Unknown profile";; esac
if [[ $mode != --update && -e $state/update-restart-required ]]; then
  die "Finish the previous update with --update first"
fi
marker=$state/restart-required
[[ $mode != --update ]] || marker=$state/update-restart-required
if [[ -f $manifest ]]; then
  [[ $(head -n1 "$manifest") == "$profile" ]] || die "Uninstall before changing profile"
fi
owned(){ [[ -f $manifest ]] && grep -Fxq -- "$1" "$manifest"; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
declare -a sources=() destinations=() modes=()
put(){
  local src=$1 dst=$2 mode=$3
  [[ ! -L $dst ]] || die "Refusing symlink: $dst"
  if [[ -e $dst ]]; then
    owned "$dst" || die "Existing unmanaged file: $dst"
    [[ -f $dst ]] || die "Not a regular file: $dst"
  fi
  sources+=("$src"); destinations+=("$dst"); modes+=("$mode"); return 0
}
apply(){
  local i dst stage changed=0
  [[ -f $manifest ]] || printf '%s\n' "$profile" > "$manifest"
  for i in "${!destinations[@]}"; do
    dst=${destinations[i]}
    if [[ -f $dst ]] && cmp -s "${sources[i]}" "$dst"; then chmod "${modes[i]}" "$dst"; continue; fi
    mkdir -p "$(dirname "$dst")"
    stage=$(mktemp "$(dirname "$dst")/.host-mcp.XXXXXX")
    install -m "${modes[i]}" "${sources[i]}" "$stage" || { rm -f "$stage"; return 1; }
    owned "$dst" || printf '%s\n' "$dst" >> "$manifest"
    touch "$marker"
    mv -fT "$stage" "$dst"
    changed=1
  done
  if [[ $changed == 1 ]]; then touch "$marker"; fi
}
if [[ $mode == --update ]]; then
  # Update only the application and its uninstall helper, never ingress.
  for dst in "$bin/host-mcp" "$share/uninstall.sh" "$conf/config.env"; do
    owned "$dst" && [[ -f $dst && ! -L $dst ]] || die "Missing managed file: $dst"
  done
  if [[ $profile != binary ]]; then
    dst=$units/host-mcp.service
    owned "$dst" && [[ -f $dst && ! -L $dst ]] || die "Missing managed unit"
    systemctl --user show-environment >/dev/null || die "User systemd unavailable"
  fi
  put uninstall.sh "$share/uninstall.sh" 755
  put host-mcp "$bin/host-mcp" 755
  apply
  if [[ $profile != binary ]]; then
    if [[ -f $marker ]]; then systemctl --user restart host-mcp.service; fi
    systemctl --user is-active --quiet host-mcp.service || die "Service not active: host-mcp"
  fi
  rm -f "$marker"
  echo "Updated Host MCP ($profile); configuration and ingress preserved"
  exit 0
fi
put uninstall.sh "$share/uninstall.sh" 755
put host-mcp "$bin/host-mcp" 755
effective=$conf/config.env
[[ ! -L $effective ]] || die "Refusing symlink config"
if [[ ! -e $effective ]]; then
  for key in "${!cfg[@]}"; do [[ $key != HOST_MCP_* ]] || printf '%s=%s\n' "$key" "${cfg[$key]}"; done | sort > "$tmp/config"
  put "$tmp/config" "$effective" 600
  effective=$tmp/config
fi
if [[ $profile == binary ]]; then
  apply
  rm -f "$state/restart-required"
  echo "Installed $bin/host-mcp"
  exit 0
fi
systemctl --user show-environment >/dev/null || die "User systemd unavailable"
for path in "$HOME" "$conf" "$share"; do
  [[ $path =~ ^/[a-zA-Z0-9_./-]+$ ]] || die "Unsupported path for systemd unit"
done
sed "/^WorkingDirectory=/a Environment=XDG_CONFIG_HOME=${conf%/host-mcp}" systemd/host-mcp.service > "$tmp/host-unit"
put "$tmp/host-unit" "$units/host-mcp.service" 644
services=(host-mcp)
# Download only selected providers, with an explicitly trusted artifact hash.
provider(){
  local name=$1 key=${1^^} url hash src
  url=${cfg[${key}_URL]:-}; hash=${cfg[${key}_SHA256]:-}
  local arch format=archive
  case $(uname -m) in x86_64) arch=amd64;; aarch64) arch=arm64;; *) die "Unsupported architecture";; esac
  if [[ -z $url && -z $hash ]]; then
    case "$name:$arch" in
      traefik:amd64) hash=f15defb142fb5f2e5d4129942dc9efe01a407dcc5f64469f7a91f473ed24e2f2;;
      traefik:arm64) hash=8a3a19d8a29da5910b45571577fa766bf63caf21950f5d7b1973ca9996646d31;;
      cloudflared:amd64) hash=758796d8fdea3c095a6899865e50a7a80b99d12d63a6e0e881ac14dcb1da51c2;;
      cloudflared:arm64) hash=4dcab96c353485a9b7f3919c2762f2875560553469460c821a696b6f16e2d947;;
      ngrok:amd64) hash=42c314cc8f64977496f4100fa0f756e2a8c4bdff883963dcf3317d17de460623;;
      ngrok:arm64) hash=def106ad0cfe40449d6b9e5edfb99fb7412bc9dd5709eb8993a4d575003d4c41;;
    esac
    case "$name" in
      traefik) url=https://github.com/traefik/traefik/releases/download/v3.7.22/traefik_v3.7.22_linux_$arch.tar.gz;;
      cloudflared) url=https://github.com/cloudflare/cloudflared/releases/download/2026.12.2/cloudflared-linux-$arch;;
      ngrok) url=https://ngrok-agent.s3.amazonaws.com/pool/main/n/ngrok/ngrok_3.39.17-0_$arch.deb; format=deb;;
    esac
  fi
  if [[ -x ingress/$name/$name && -f ingress/$name/SHA256SUMS ]]; then
    (cd "ingress/$name"; awk -v n="$name" '$2 == n {print; c++} END {if(c!=1) exit 1}' SHA256SUMS > "$tmp/provider.sum"; sha256sum -c "$tmp/provider.sum")
    src=ingress/$name/$name
  else
    [[ $url == https://* && $hash =~ ^[a-fA-F0-9]{64}$ ]] || die "Set ${key}_URL and trusted ${key}_SHA256"
    curl -fsSL --proto '=https' --proto-redir '=https' "$url" -o "$tmp/download"
    printf '%s  %s\n' "$hash" "$tmp/download" | sha256sum -c -
    if [[ $name == cloudflared ]]; then
      src=$tmp/$name
      cp "$tmp/download" "$src"
    elif [[ $format == deb ]]; then
      command -v dpkg-deb >/dev/null || die "ngrok default requires dpkg-deb"
      dpkg-deb -x "$tmp/download" "$tmp/ngrok-deb"
      src=$(find "$tmp/ngrok-deb" -type f -name ngrok -print -quit)
      [[ -n $src ]] || die "Missing ngrok executable"
    else
      tar -xOzf "$tmp/download" "$name" > "$tmp/$name"
      src=$tmp/$name
    fi
  fi
  put "$src" "$share/bin/$name" 755
}

unit(){
  local name=$1 command=$2
  printf '[Unit]\nDescription=Host MCP %s\nAfter=host-mcp.service\n[Service]\nExecStart=%s\nRestart=on-failure\n[Install]\nWantedBy=default.target\n' "$name" "$command" > "$tmp/unit-$name"
  put "$tmp/unit-$name" "$units/host-mcp-$name.service" 644
  services+=("host-mcp-$name")
}
listen=${cfg[HOST_MCP_LISTEN]:-127.0.0.1:8080}
if [[ $profile != standalone ]]; then
  [[ ! -L $conf/config.env ]] || die "Refusing symlink config"
  [[ ${cfg[HOST_MCP_AUTH_MODE]:-oauth} == oauth ]] || die "Ingress requires OAuth"
  grep -Fxq 'HOST_MCP_AUTH_MODE=oauth' "$effective" || die "Persisted config must explicitly enable OAuth"
  grep -Fxq "HOST_MCP_LISTEN=$listen" "$effective" || die "Persisted listen address differs from .env"
  [[ $listen =~ ^127\.0\.0\.1:[0-9]+$ ]] || die "Native ingress requires IPv4 loopback"
fi
if [[ $profile == traefik || $profile == traefik-cloudflared ]]; then
  provider traefik
  host=${cfg[TRAEFIK_HOST]:-}; addr=${cfg[TRAEFIK_LISTEN]:-127.0.0.1:8081}
  [[ $host =~ ^[a-zA-Z0-9.-]+$ && $addr =~ ^127\.0\.0\.1:[0-9]+$ ]] || die "Invalid Traefik host/listen"
  printf 'http:\n  routers:\n    host-mcp:\n      rule: "Host(`%s`) && (Path(`/mcp`) || Path(`/.well-known/oauth-protected-resource/mcp`))"\n      service: host-mcp\n  services:\n    host-mcp:\n      loadBalancer:\n        passHostHeader: false\n        servers:\n          - url: http://%s\n' "$host" "$listen" > "$tmp/dynamic"
  [[ ! -L $conf/traefik.yaml ]] || die "Refusing symlink provider config"
  [[ -e $conf/traefik.yaml ]] || put "$tmp/dynamic" "$conf/traefik.yaml" 600
  unit traefik "\"$share/bin/traefik\" --entrypoints.web.address=$addr --providers.file.filename=\"$conf/traefik.yaml\""
fi
if [[ $profile == cloudflared || $profile == traefik-cloudflared ]]; then
  provider cloudflared
  token=${cfg[CLOUDFLARED_TUNNEL_TOKEN]:-}
  [[ $token =~ ^[A-Za-z0-9_+=/-]+$ ]] || die "Missing or invalid tunnel token"
  printf '%s' "$token" > "$tmp/token"
  [[ ! -L $conf/cloudflared.token ]] || die "Refusing symlink provider config"
  [[ -e $conf/cloudflared.token ]] || put "$tmp/token" "$conf/cloudflared.token" 600
  unit cloudflared "\"$share/bin/cloudflared\" tunnel --no-autoupdate run --token-file \"$conf/cloudflared.token\""
fi
if [[ $profile == traefik-cloudflared-docker ]]; then
  host=${cfg[TRAEFIK_HOST]:-}; addr=${cfg[TRAEFIK_LISTEN]:-127.0.0.1:8081}
  token=${cfg[CLOUDFLARED_TUNNEL_TOKEN]:-}
  [[ $host =~ ^[a-zA-Z0-9.-]+$ && $addr =~ ^127\.0\.0\.1:[0-9]+$ && $addr != "$listen" ]] || die "Invalid Traefik host/listen"
  [[ $token =~ ^[A-Za-z0-9_+=/-]+$ ]] || die "Missing or invalid tunnel token"
  docker compose version >/dev/null
  docker info >/dev/null
  project=host-mcp-$(printf '%s' "$conf" | sha256sum | cut -c1-16)
  if [[ ! -f $manifest ]]; then
    [[ -z $(docker ps -aq --filter "label=com.docker.compose.project=$project") ]] || die "Existing unmanaged Compose project"
  fi
  sed "s/__LISTEN__/$addr/g" ingress/traefik-cloudflared-docker/compose.yaml > "$tmp/docker-compose.yaml"
  printf 'http:\n  routers:\n    host-mcp:\n      rule: "Host(`%s`) && (Path(`/mcp`) || Path(`/.well-known/oauth-protected-resource/mcp`))"\n      service: host-mcp\n  services:\n    host-mcp:\n      loadBalancer:\n        passHostHeader: false\n        servers:\n          - url: http://%s\n' "$host" "$listen" > "$tmp/docker-traefik.yaml"
  printf 'TUNNEL_TOKEN=%s\n' "$token" > "$tmp/docker-cloudflared.env"
  for file in docker-compose.yaml docker-traefik.yaml docker-cloudflared.env; do
    [[ ! -L $conf/$file ]] || die "Refusing symlink: $conf/$file"
    if [[ -e $conf/$file ]]; then
      [[ -f $conf/$file ]] || die "Not a regular file: $conf/$file"
      if [[ $file == docker-compose.yaml ]]; then owned "$conf/$file" || die "Existing unmanaged file: $conf/$file"; fi
    fi
    if [[ $file == docker-compose.yaml || ! -e $conf/$file ]]; then
      put "$tmp/$file" "$conf/$file" 600
    fi
  done
fi
if [[ $profile == ngrok ]]; then
  provider ngrok
  token=${cfg[NGROK_AUTHTOKEN]:-}; domain=${cfg[NGROK_DOMAIN]:-}
  [[ $token =~ ^[A-Za-z0-9_-]+$ && $domain =~ ^[A-Za-z0-9.-]+$ ]] || die "Invalid ngrok settings"
  printf 'version: 3\nagent:\n  authtoken: %s\n' "$token" > "$tmp/ngrok"
  [[ ! -L $conf/ngrok.yaml ]] || die "Refusing symlink provider config"
  [[ -e $conf/ngrok.yaml ]] || put "$tmp/ngrok" "$conf/ngrok.yaml" 600
  unit ngrok "\"$share/bin/ngrok\" http --config \"$conf/ngrok.yaml\" --url=https://$domain http://$listen"
fi
apply
if [[ -f $state/restart-required ]]; then systemctl --user daemon-reload; fi
for svc in "${services[@]}"; do
  systemctl --user is-enabled --quiet "$svc.service" || systemctl --user enable "$svc.service"
  if [[ -f $state/restart-required ]]; then
    systemctl --user restart "$svc.service"
  else
    systemctl --user is-active --quiet "$svc.service" || systemctl --user start "$svc.service"
  fi
  systemctl --user is-active --quiet "$svc.service" || die "Service not active: $svc"
done
if [[ $profile == traefik-cloudflared-docker ]]; then
  docker network inspect host-mcp-ingress >/dev/null 2>&1 || docker network create --driver bridge host-mcp-ingress >/dev/null
  docker compose -p "$project" -f "$conf/docker-compose.yaml" config --quiet
  docker compose -p "$project" -f "$conf/docker-compose.yaml" up -d --wait
fi
rm -f "$state/restart-required"
echo "Installed $profile. For boot persistence check loginctl show-user \"$(id -un)\" -p Linger."
