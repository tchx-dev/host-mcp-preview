# Docker Compose installation

Requires Linux, Docker Engine and Docker Compose v2.23.1 or newer (inline
configs). No source checkout or build is needed. Select a release containing
the ingress assets listed below.

```sh
mkdir host-mcp
cd host-mcp
VERSION=REPLACE_WITH_RELEASE_TAG
BASE="https://github.com/tchx-dev/host-mcp/releases/download/$VERSION"
for file in compose.yaml compose.traefik.yaml compose.traefik-cloudflared.yaml compose.ngrok.yaml env.example; do
  curl -fLO "$BASE/$file" || exit 1
done
umask 077
cp env.example .env
```

Replace the version placeholder with an actual release tag. Configure the
issuer, public resource URL, OAuth client ID and required scopes in .env.
See [Authentication](authentication.md). Keep the resource URL equal to the
public HTTPS /mcp URL. Do not expose mode none remotely.

## Custom ingress

```sh
docker compose up -d
```

Connect your HTTPS proxy to the project's default Docker network and forward
/mcp and /.well-known/oauth-protected-resource/mcp to host-mcp:8080.
No host ports are published.

## Existing Traefik

Set TRAEFIK_NETWORK to the existing external network, TRAEFIK_ENTRYPOINT to
its entrypoint and TRAEFIK_HOST to the public hostname. The existing proxy
must enable its Docker provider. Use a unique Compose project name for each
instance to avoid router name collisions.

```sh
docker compose -f compose.yaml -f compose.traefik.yaml up -d
```

Configure the existing HTTPS ingress or tunnel to reach Traefik.

## Traefik and Cloudflared

Set TRAEFIK_HOST and CLOUDFLARED_TUNNEL_TOKEN. In Cloudflare configure the
public hostname to forward to http://traefik:80. The tunnel and DNS must
already exist. The bundled Traefik uses a file provider, not the Docker socket.

```sh
docker compose -f compose.yaml -f compose.traefik-cloudflared.yaml up -d
```

## ngrok

Set NGROK_AUTHTOKEN and NGROK_DOMAIN to a stable domain available in your
ngrok account. Use the same domain in the OAuth resource URL. The agent
forwards to host-mcp:8080; it does not configure OAuth on your behalf.

```sh
docker compose -f compose.yaml -f compose.ngrok.yaml up -d
```

## Security and lifecycle

All modes use bridge networking, no published ports, a non-root Host MCP
user and a persistent workspace volume. Network access is not a sandbox;
only trusted operators should have MCP access. Tunnel credentials are
passed only to their respective agents. Protect .env and never commit it.
Exported shell variables override .env; unset conflicting variables before deployment.
OAuth client secrets belong to the MCP client, not Host MCP.

For logs, pull, updates and down, use the same Compose files and project name
as for up. Download the matching assets when updating, review .env changes,
then pull and recreate. Only use down -v to intentionally delete the workspace.

## Updating an existing release

Release Compose files pin the Host MCP image to the selected release.
Running pull alone with an old bundle does not select a new release.

Download the new release Compose assets into a separate staging directory.
Compare them with the deployed files, back up the existing Compose files
and .env securely, and review new env.example keys without replacing .env.
Keep the existing project directory, project name, volume names and ingress
overlay. Replace the reviewed Compose files in that directory.

For example, for the bundled Traefik and Cloudflared profile (use the same
project name and file flags as the original installation):

```sh
docker compose -f compose.yaml -f compose.traefik-cloudflared.yaml config --quiet
docker compose -f compose.yaml -f compose.traefik-cloudflared.yaml pull
docker compose -f compose.yaml -f compose.traefik-cloudflared.yaml up -d
docker compose -f compose.yaml -f compose.traefik-cloudflared.yaml ps
```

For a Host MCP-only update, after reviewing the new base Compose file,
use pull host-mcp and up -d --no-deps host-mcp with the same flags.
Verify the public MCP connection after recreation. Do not run down -v.
Existing workspace data and .env are retained; active command sessions
are lost on container replacement. Use an independent management connection.

For manual rollback restore the previous Compose files and compatible .env,
then pull and up -d with the original project and overlay. No automatic
rollback or data migration is provided.
