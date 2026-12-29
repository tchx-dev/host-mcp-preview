# Native installation

Host MCP runs as the current Linux user. It inherits that user's permissions;
the filesystem root is not a command sandbox. Use a trusted operator account.

See [release installer](installer.md) for native profiles and the automated
traefik-cloudflared-docker profile. Other hybrid setups and existing ingress
use standalone with manual ingress configuration. See [ingress compatibility](ingress.md).

## Ingress combinations

| Traefik | Cloudflared | Origin |
|---|---|---|
| native | none | Traefik to loopback Host MCP |
| Docker | none | Traefik to host bridge IP |
| none | native | tunnel to loopback Host MCP |
| none | Docker | tunnel to host bridge IP |
| native | native | tunnel to loopback Traefik |
| Docker | Docker | tunnel to Traefik container |
| native | Docker | tunnel to host bridge IP of Traefik |
| Docker | native | tunnel to published loopback Traefik port |

ngrok can run natively or in Docker and forward directly to Host MCP.
A custom HTTPS proxy can forward /mcp and
/.well-known/oauth-protected-resource/mcp to the configured listen address.

## Native components

The release includes ingress/traefik/traefik.yaml.example and
dynamic.yaml.example. Install the official Traefik executable, copy and
edit these files, then run traefik --configFile=/absolute/path/to/traefik.yaml.
For an existing Traefik enable its file provider and add only the dynamic
router/service, using the existing entrypoint. Keep the public hostname and
OAuth resource consistent. TLS must terminate at a trusted HTTPS frontend.

For cloudflared install the official executable. For a locally managed
tunnel use ingress/cloudflared/config.yaml.example and run
cloudflared tunnel --config /absolute/path/to/config.yaml run.
For remotely managed tunnels configure the origin in the dashboard and run
cloudflared tunnel run --token-file /absolute/path/to/token.
For ngrok install the official v3 executable, copy ngrok.yaml.example,
set its token and run ngrok http --config /absolute/path/to/ngrok.yaml
--url=https://host.example.com http://127.0.0.1:8080.
Protect credentials with mode 600. For persistence use the native installer
or the provider's user service instructions.

## Docker ingress with native Host MCP

The ingress component directories contain Compose examples using Linux host
networking. They can reach native loopback services; they share the host
network namespace and are not network-isolated. Copy dynamic.yaml.example
to dynamic.yaml before starting Traefik. Set the required tunnel token or
ngrok token/domain in the corresponding Compose environment. Run
docker compose up -d from each selected component directory.
For a combined stack start Traefik first and set the tunnel origin to
http://127.0.0.1:8081. These examples also work with native/Docker mixtures.

For existing bridge-network containers, do not switch their network mode.
Find the host gateway IP on the existing Docker network, configure Host MCP
to listen on that explicit IP, and configure Traefik's file provider service
URL to that IP and port. For direct cloudflared/ngrok use the same reachable
origin. If native cloudflared fronts bridge-network Traefik, publish its
HTTP entrypoint on host loopback. If Docker cloudflared fronts native
Traefik, bind Traefik to the reachable host gateway. Restrict access to
trusted proxies using host firewall/network policy. Never expose mode none.
Check reachability from the actual proxy namespace before enabling routing.
Do not expose health publicly unless intended.

See [configuration](configuration.md) and [authentication](authentication.md).
