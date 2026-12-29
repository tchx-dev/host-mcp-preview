# Observability

The service emits structured operational events to stderr using Go slog.
HOST_MCP_LOG_LEVEL accepts debug, info (default), warn, error.
HOST_MCP_LOG_FORMAT accepts json (default) or text.
Successful polling, session listing and exec tool completion are DEBUG;
process start and completion are INFO. Timeouts and truncation are WARN.
Tool arguments, file contents, commands, stdin and output are not logged.
Application errors use fixed reason codes rather than raw error strings.
The MCP SDK server and HTTP transport use the same configured logger,
with components mcp_sdk and mcp_http, at WARN or higher (also respecting
the global level). SDK diagnostics may include raw errors.
HTTP responses with status 4xx or 5xx emit http.failed at WARN or ERROR,
with status code and request ID but no request body or URL.
Request IDs correlate HTTP tool calls; session IDs correlate process events.
No application log files are created.

## Deployment

Compose defaults to an isolated network namespace with loopback-only MCP.
Use docker compose up -d --build and docker compose logs.
The local driver rotates at 10m with five files and compression.
HOST_MCP_LOG_MAX_SIZE and HOST_MCP_LOG_MAX_FILE override these settings.
No host filesystem is mounted. This is not a host backend deployment.
The native release uses a user-level systemd service. Inspect its logs with
journalctl --user -u host-mcp.service -o cat. Retention depends on the host's
journal configuration; the installer does not modify global journald settings.
See [Native installer](installer.md).

## Deployment tests

On a Linux host with Go and Docker Compose:
```sh
CGO_ENABLED=0 go test -tags=deployment -v ./tests/deployment/...
```
The suite creates unique temporary Compose projects, runs an independent
MCP SDK client in the server network namespace, and removes its containers
and project images. It uses explicit unauthenticated mode inside isolated test containers and checks all ten tools, restart persistence, rotation
with 64 KiB files, and uncompressed JSON volume under 5,102 calls.
On CME without native Go, compile the test executable in the Go container
and execute each package binary from its corresponding tests/deployment/docker or tests/deployment/systemd directory on the host.

Local development uses the root Dockerfile and compose.yaml. Published
containers use deploy/docker/Dockerfile and the release Compose templates.
Internal deployment tests use tests/deployment/compose.yaml, which extends the development service with explicit test-only auth mode none.
tests/deployment/systemd/Dockerfile inherits the locally built production image and adds systemd.
The systemd suite verifies its dedicated system-level fixture unit. The unit
and journald namespace configuration live in tests/deployment/systemd/fixtures
and are not distributed with the native release. The fixture targets 50 MiB
and seven days of journal retention. The suite and requires a writable delegated
cgroup v2 hierarchy for functional tests. With Docker's default read-only
cgroup mount on CME it explicitly skips runtime checks; no privileged mode
or host cgroup bind mount is enabled. Journald rotation is not yet validated.
