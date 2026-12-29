# Authentication

host-mcp is an OAuth resource server. Keycloak issues tokens; the official
Go MCP SDK handles Bearer middleware, scope checks and RFC 9728 discovery.
go-oidc validates RS256 signatures, issuer, audience and expiry using JWKS.
Keycloak access tokens must have typ=Bearer and a nonempty sub.
Future nbf is rejected. No token contents are logged.

Configuration (example values only):

```env
HOST_MCP_AUTH_MODE=oauth
HOST_MCP_AUTH_ISSUER=https://id.example.com/realms/example
HOST_MCP_AUTH_RESOURCE=https://host.example.com/mcp
HOST_MCP_AUTH_CLIENT_ID=host-client
HOST_MCP_AUTH_REQUIRED_SCOPES=host:access
```

OAuth is the default; issuer and resource are required HTTPS URLs.
The OAuth client ID is mandatory and must exactly match the access token azp claim.
Existing OAuth deployments must configure this value before upgrading.
Use distinct client IDs, audiences and required scopes for independent instances.
The resource must be the public /mcp URL and match a JWT audience exactly.
Scopes are space-separated and all configured scopes are required.
Configure the Keycloak audience mapper and access policy before exposure.
The service fails startup if discovery fails. No client secret is needed.
The public metadata endpoint is /.well-known/oauth-protected-resource/mcp.
Health remains public; all /mcp methods require a valid token.
HTTP failure logs cover 401/403 without additional success logs.

The listener defaults to loopback. OAuth permits explicit IP addresses including wildcard addresses; mode none requires loopback. For native deployment,
configure /etc/host-mcp/auth.env and a trusted HTTPS reverse proxy.
The release Docker Compose uses bridge networking and an OAuth wildcard
listener without publishing host ports. See [Docker installation](docker-installation.md).
Mode none is an explicit local/test opt-out, never for remote exposure.

All authorized identities share the server user's filesystem and terminal
privileges and terminal sessions; this is not multi-tenant isolation.
Grant access only to trusted operators. Local JWT validation does not
immediately detect revocation; use short-lived tokens.
Keycloak and ChatGPT interoperability has been validated with a native Linux deployment. Token refresh and multi-user isolation remain unverified.
