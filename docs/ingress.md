# Ingress compatibility

Host MCP retains the Go MCP SDK's localhost DNS rebinding protection.
When the actual HTTP listener is loopback, the SDK rejects non-loopback
Host headers. A valid OAuth token does not bypass this check. A 401 before
authentication does not establish that the proxy is correctly configured.

## Cloudflared directly to native Host MCP

A native Debian deployment with Cloudflared forwarding to
http://127.0.0.1:8080 returned HTTP 403 (invalid Host header) after
successful OAuth. Setting the remotely managed tunnel route's HTTP Host
Header (Additional application settings / HTTP settings) to
127.0.0.1:8080 resolved the connection. Use the actual backend address
and port. This applies to native or containerized Cloudflared reaching a
loopback listener. Keep the public OAuth resource URL, issuer, client ID,
scope and public hostname unchanged. Do not disable SDK protection.

## Traefik and other external proxies

For Traefik routing to a loopback backend, match the public Host at the
router and set loadBalancer.passHostHeader: false on the upstream service.
New native Traefik configurations and the automated hybrid profile include
this setting. Existing configuration is preserved by the installer;
add it manually to the existing service and reload Traefik.
For Cloudflared in front of Traefik, preserve the public Host on the
Cloudflared-to-Traefik hop. Do not rewrite it to loopback before routing.
A non-loopback backend listener does not trigger this specific SDK check,
but must still be protected from unintended access.

For ngrok or another external reverse proxy targeting loopback, configure
the upstream Host rewrite to the actual loopback address. For ngrok,
consult the installed agent's supported host-header rewrite or Traffic
Policy configuration. The same SDK condition applies; a live ngrok
connection and its exact rewrite configuration have not been validated.
No ngrok flags are changed by this release.

## Verification

Check local health, public protected-resource metadata, unauthenticated
MCP rejection and an authenticated MCP tool call. Confirm that an
unexpected public Host sent directly to the loopback listener is rejected
after authentication. Traefik routes only /mcp and
/.well-known/oauth-protected-resource/mcp; direct tunnels may also expose
/healthz. Never treat a successful health check as proof of OAuth or
MCP transport compatibility.
