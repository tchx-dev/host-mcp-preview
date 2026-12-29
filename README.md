# Host MCP

[![CI](https://github.com/tchx-dev/host-mcp/actions/workflows/ci.yml/badge.svg?event=pull_request)](https://github.com/tchx-dev/host-mcp/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/tchx-dev/host-mcp)](https://github.com/tchx-dev/host-mcp/releases) [![License](https://img.shields.io/github/license/tchx-dev/host-mcp)](LICENSE)

A minimal MCP server for filesystem access and command execution.

## Quick start

Install a published release without building from source:

- [Docker Compose installation](docs/docker-installation.md) (Linux, Docker Compose v2)
- [Native installation](docs/installation.md) or [automatic installer](docs/installer.md)

## Development

Go 1.25. Streamable HTTP at /mcp. Health at /healthz.

Local development only: HOST_MCP_AUTH_MODE=none go run ./cmd/host-mcp

Environment:
- HOST_MCP_LISTEN: explicit IP address (loopback required without OAuth), default 127.0.0.1:8080
- HOST_MCP_ROOT: filesystem root and default command cwd, default current directory
- HOST_MCP_DISABLED_TOOLS: comma-separated tool names removed from discovery and invocation

OAuth is required by default. See [Authentication](docs/authentication.md). Never expose mode none remotely.
Commands run with the server user's host permissions; filesystem root is not a command sandbox.
Only the host backend is implemented. Sandbox isolation is planned.

See docs/architecture.md.

See [Observability](docs/observability.md) for logging and deployment configuration.

See [Native installation](docs/installation.md) for standalone binaries.

## License

Apache License 2.0. See [LICENSE](LICENSE).

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

See [Automatic installer](docs/installer.md).
