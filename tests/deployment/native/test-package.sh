#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/../../.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
export HOME="$tmp/home" XDG_CONFIG_HOME="$tmp/config" XDG_DATA_HOME="$tmp/data" XDG_STATE_HOME="$tmp/state"
mkdir -p "$HOME"
tar -xzf dist/host-mcp-linux-amd64.tar.gz -C "$tmp"
cd "$tmp/host-mcp"
cp env.example .env
./install.sh
./install.sh
test -x "$HOME/.local/bin/host-mcp"
test -f "$XDG_CONFIG_HOME/host-mcp/config.env"
./uninstall.sh --purge
test ! -e "$HOME/.local/bin/host-mcp"
test ! -e "$XDG_CONFIG_HOME/host-mcp/config.env"
./uninstall.sh
# Unmanaged executable must not be overwritten or registered.
printf 'unmanaged\n' > "$HOME/.local/bin/host-mcp"
if ./install.sh; then echo "Expected conflict" >&2; exit 1; fi
grep -Fxq unmanaged "$HOME/.local/bin/host-mcp"
test ! -e "$XDG_STATE_HOME/host-mcp/installation.env"
rm "$HOME/.local/bin/host-mcp"
# Missing provider configuration must fail before installing files.
sed -i 's/INSTALL_PROFILE=binary/INSTALL_PROFILE=traefik/' .env
sed -i "s@^TRAEFIK_URL=.*@TRAEFIK_URL=https://invalid.example/traefik@" .env
mkdir -p "$tmp/mock"
printf '#!/bin/sh\nexit 0\n' > "$tmp/mock/systemctl"
chmod +x "$tmp/mock/systemctl"
if PATH="$tmp/mock:$PATH" ./install.sh; then echo "Expected missing provider" >&2; exit 1; fi
test ! -e "$HOME/.local/bin/host-mcp"
test ! -e "$XDG_STATE_HOME/host-mcp/installation.env"
sed -i 's/INSTALL_PROFILE=traefik/INSTALL_PROFILE=binary/;s@^TRAEFIK_URL=.*@TRAEFIK_URL=@' .env
./install.sh
before=$(stat -c %i "$HOME/.local/bin/host-mcp")
./install.sh
test "$before" = "$(stat -c %i "$HOME/.local/bin/host-mcp")"
./uninstall.sh
test -f "$XDG_CONFIG_HOME/host-mcp/config.env"
# Exercise service orchestration without contacting the host user manager.
cat > "$tmp/mock/systemctl" <<'MOCK'
#!/bin/bash
printf '%s\n' "$*" >> "$MOCK_LOG"
case "$2" in
  restart) [[ ! -e "$MOCK_FAIL" ]] || exit 1;;
esac
exit 0
MOCK
export MOCK_LOG="$tmp/systemctl.log" MOCK_FAIL="$tmp/fail"
export PATH="$tmp/mock:$PATH"
for provider in traefik cloudflared ngrok; do
  printf '#!/bin/sh\nexit 0\n' > "ingress/$provider/$provider"
  chmod +x "ingress/$provider/$provider"
  (cd "ingress/$provider"; sha256sum "$provider" > SHA256SUMS)
done
for profile in standalone traefik cloudflared traefik-cloudflared ngrok; do
  rm -f "$XDG_CONFIG_HOME/host-mcp/config.env"
  cp env.example .env
  sed -i "s/INSTALL_PROFILE=binary/INSTALL_PROFILE=$profile/;s/^CLOUDFLARED_TUNNEL_TOKEN=.*/CLOUDFLARED_TUNNEL_TOKEN=test/;s/^NGROK_AUTHTOKEN=.*/NGROK_AUTHTOKEN=test/" .env
  touch "$MOCK_FAIL"
  if ./install.sh; then echo "Expected restart failure" >&2; exit 1; fi
  test -f "$XDG_STATE_HOME/host-mcp/restart-required"
  rm "$MOCK_FAIL"
  ./install.sh
  test ! -e "$XDG_STATE_HOME/host-mcp/restart-required"
  : > "$MOCK_LOG"
  ./install.sh
  if grep -E 'restart|daemon-reload' "$MOCK_LOG"; then exit 1; fi
  ./uninstall.sh --purge
  test ! -e "$XDG_STATE_HOME/host-mcp"
  test ! -e "$XDG_CONFIG_HOME/host-mcp"
  test ! -e "$XDG_DATA_HOME/host-mcp"
  test ! -e "$HOME/.local/bin/host-mcp"
  test ! -e "$XDG_CONFIG_HOME/systemd/user/host-mcp.service"
done

# Update from a prior bundle without .env or provider downloads.
for profile in binary standalone traefik cloudflared traefik-cloudflared ngrok; do
  rm -f "$XDG_CONFIG_HOME/host-mcp/config.env"
  cp env.example .env
  sed -i "s/INSTALL_PROFILE=binary/INSTALL_PROFILE=$profile/;s/^CLOUDFLARED_TUNNEL_TOKEN=.*/CLOUDFLARED_TUNNEL_TOKEN=test/;s/^NGROK_AUTHTOKEN=.*/NGROK_AUTHTOKEN=test/" .env
  ./install.sh
  cp host-mcp "$tmp/original"
  printf '\nupdated bundle\n' >> host-mcp
  rm .env
  cp -a "$XDG_CONFIG_HOME" "$tmp/config-before"
  : > "$MOCK_LOG"
  if [[ $profile != binary ]]; then
    touch "$MOCK_FAIL"
    if ./install.sh --update; then exit 1; fi
    test -f "$XDG_STATE_HOME/host-mcp/update-restart-required"
    rm "$MOCK_FAIL"
  fi
  ./install.sh --update
  cmp host-mcp "$HOME/.local/bin/host-mcp"
  diff -r "$tmp/config-before" "$XDG_CONFIG_HOME"
  rm -rf "$tmp/config-before"
  if grep -E 'restart host-mcp-|daemon-reload' "$MOCK_LOG"; then exit 1; fi
  : > "$MOCK_LOG"
  ./install.sh --update
  if grep restart "$MOCK_LOG"; then exit 1; fi
  mv "$tmp/original" host-mcp
  ./install.sh --update
  cmp host-mcp "$HOME/.local/bin/host-mcp"
  ./uninstall.sh --purge
  test ! -e "$XDG_STATE_HOME/host-mcp"
  test ! -e "$XDG_CONFIG_HOME/host-mcp"
  test ! -e "$XDG_DATA_HOME/host-mcp"
done
if ./install.sh --update; then echo "Expected missing installation" >&2; exit 1; fi

# Hybrid profile: mock lifecycle, validate the real generated Compose separately.
cat > "$tmp/mock/docker" <<'MOCK'
#!/bin/bash
printf '%s\n' "$*" >> "$DOCKER_LOG"
exit 0
MOCK
chmod +x "$tmp/mock/docker"
export DOCKER_LOG="$tmp/docker.log"
rm -f "$XDG_CONFIG_HOME/host-mcp/config.env"
cp env.example .env
sed -i 's/INSTALL_PROFILE=binary/INSTALL_PROFILE=traefik-cloudflared-docker/;s/^CLOUDFLARED_TUNNEL_TOKEN=.*/CLOUDFLARED_TUNNEL_TOKEN=test/' .env
./install.sh
conf="$XDG_CONFIG_HOME/host-mcp"
grep -Fq 'passHostHeader: false' "$conf/docker-traefik.yaml"
grep -Fq '127.0.0.1:8081' "$conf/docker-compose.yaml"
test "$(stat -c %a "$conf/docker-cloudflared.env")" = 600
grep -Fq 'providers.docker.exposedbydefault=false' "$conf/docker-compose.yaml"
grep -Fq 'network inspect host-mcp-ingress' "$DOCKER_LOG"
grep -Fq 'up -d --wait' "$DOCKER_LOG"
# Use the real Compose parser, not the mock.
PATH="${PATH#*:}" docker compose -f "$conf/docker-compose.yaml" config --quiet
: > "$DOCKER_LOG"
rm .env
./install.sh --update
test ! -s "$DOCKER_LOG"
./uninstall.sh --purge
grep -q ' down$' "$DOCKER_LOG"
test ! -e "$conf/docker-compose.yaml"
test ! -e "$conf/docker-cloudflared.env"

test ! -e "$XDG_STATE_HOME/host-mcp"
test ! -e "$XDG_CONFIG_HOME/host-mcp"
test ! -e "$XDG_DATA_HOME/host-mcp"

# Preserve user files and remove the legacy lock while holding the parent lock.
cp env.example .env
./install.sh
touch "$XDG_STATE_HOME/host-mcp/lock"
printf 'user backup\n' > "$XDG_CONFIG_HOME/host-mcp/config.env.bak"
(
  flock -n 7
  if ./uninstall.sh --purge; then exit 1; fi
  if ./install.sh; then exit 1; fi
) 7<"$XDG_STATE_HOME"
./uninstall.sh --purge
test ! -e "$XDG_STATE_HOME/host-mcp"
test ! -e "$XDG_DATA_HOME/host-mcp"
test "$(cat "$XDG_CONFIG_HOME/host-mcp/config.env.bak")" = "user backup"
test ! -e "$XDG_CONFIG_HOME/host-mcp/config.env"
./install.sh
./uninstall.sh --purge
test ! -e "$XDG_STATE_HOME/host-mcp"
