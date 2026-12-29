# Architecture

Go MCP SDK, Streamable HTTP, independent filesystem and execution components.

## Tools

list_directory, read_file, write_file, apply_patch, search_files,
exec_command, poll_session, write_stdin, terminate_session, list_sessions.

## Development security boundary

Loopback-only HTTP, OAuth resource server by default. Filesystem uses os.Root for relative path containment.
Host commands have the server user's privileges and can access paths outside that root.
Never expose unauthenticated mode through a reverse proxy. Tool disablement removes the tool from registration.

## Execution

Single process manager, short or long commands, bounded combined output with cursors,
optional PTY, process group termination, in-memory sessions. Host backend only.
Sandbox backend is future work. No process recovery after restart.

Commands receive a minimal user environment derived from the OS account: HOME,
USER, LOGNAME, SHELL (Bash), user bin directories and system PATH, LANG and
mode-specific TERM. Arbitrary service environment variables are not inherited.
This is not a security sandbox.

Commands remain non-interactive Bash commands by default, even with a PTY.
For a persistent interactive login shell, call exec_command with command
`exec bash -il` and tty=true, then use write_stdin and poll_session with the
returned session ID. Shell startup files may customize PATH and other settings.
Separate exec_command calls do not share shell state. Session timeouts still apply.

## Testing policy

Every tool has a dedicated source file and matching test file in internal/filesystem/tools or internal/terminal/tools.
Tool functions do not import MCP or HTTP. Direct tests use temporary directories and
managed local processes. Core packages have their own tests; server tests exercise
the real MCP client and HTTP transport. New behavior requires success and error tests.
Run go test -race ./... and go vet ./... before review. Coverage is measured, not a
substitute for meaningful assertions.

## Package navigation

The project follows domain-first organization. Keep meaningful directories and
colocate tests with production files.

- internal/filesystem/root: rooted filesystem operations and path restrictions.
- internal/filesystem/tools: filesystem tool inputs and operations.
- internal/terminal/process: OS process and PTY handling.
- internal/terminal/session: session state, lifecycle and manager.
- internal/terminal/output: bounded output buffer and cursors.
- internal/terminal/tools: terminal tool inputs and operations.
- internal/mcp: server composition and tool registry.
- internal/mcp/transport: HTTP transport and health endpoint.
- internal/config: application configuration.

Domain packages do not depend on MCP. Registry tests use an in-memory MCP
transport; server integration tests use real HTTP.

## End-to-end tests

The opt-in tests/e2e suite uses the official MCP client over loopback HTTP
against a separately compiled host-mcp executable. It imports no internal
packages. Each fixture starts a fresh server and temporary filesystem root,
checks readiness, and shuts down the process on cleanup.

Run from the repository root:

```sh
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -race -o "$tmp/host-mcp" ./cmd/host-mcp
HOST_MCP_E2E_BINARY="$tmp/host-mcp" go test -tags=e2e -race -v ./tests/e2e/...
```

The suite requires Linux, Bash and PTY support. It can run in a disposable
Go container. No authentication or sandbox isolation is implied.

Terminal workflow tests additionally cover natural completion across client
reconnection, cursor-based output recovery, buffer overflow signaling,
session capacity and recovery, conventional child-process termination, and
building and running a small Go program through MCP.

Terminal E2E tests are organized by responsibility:
- terminal_tools_test.go: individual tool contracts, errors and basic interactions.
- terminal_workflows_test.go: multi-tool agent workflows and resource behavior.

## MCP operational context

The initialize response includes server instructions. Clients supporting
resources can read host-mcp://guides/operations for operational guidance.
The guide includes hybrid ingress instructions only when the native
installation manifest declares traefik-cloudflared-docker. This is not
runtime discovery or a health check. No manifest paths or credentials are
returned. Clients may ignore instructions or resources; tool descriptions
remain available. No additional executable tools are introduced.
