# Persistent configuration

Host MCP reads config.env from the host-mcp subdirectory of the OS user
configuration directory (on Linux, XDG_CONFIG_HOME or ~/.config).
A missing file is allowed. Explicit environment variables take precedence,
including empty values. Invalid or duplicate keys fail startup.

Use plain KEY=value lines, blank lines and full-line # comments. Values are
literal: no shell execution, quoting, variable expansion or inline comments.
Use absolute paths for filesystem roots.

Example:

```ini
HOST_MCP_AUTH_MODE=oauth
HOST_MCP_AUTH_ISSUER=https://id.example.com/realms/example
HOST_MCP_AUTH_RESOURCE=https://host.example.com/mcp
HOST_MCP_AUTH_CLIENT_ID=host-client
HOST_MCP_AUTH_REQUIRED_SCOPES=host_mcp_access
HOST_MCP_LISTEN=127.0.0.1:8080
```

OAuth remains the default. Configure a distinct OAuth client ID, resource URL, audience and required scopes
for each independently protected host. The file does not provide user-level
authorization or change the permissions of the operating-system account.
