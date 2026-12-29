package mcpserver

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const serverInstructions = "Host MCP provides terminal and filesystem access to a Linux environment for development, deployment and troubleshooting. Discover available tools and infrastructure before making changes. Preserve existing services, credentials and user data. Read host-mcp://guides/operations for operational guidance when supported."

const operationsURI = "host-mcp://guides/operations"
const operationsGuide = `# Host MCP operations
Inspect the available tools before use; some may be disabled.
Use terminal commands to inspect the environment and filesystem tools for targeted file changes.
For long-running commands, retain the session ID and poll; use stdin for interactive sessions.
Commands do not share shell state. Use an explicit working directory.
Verify changes with tests and service status. Do not assume Docker, systemd, ingress or administrative access is available.
Do not disclose credentials or modify unrelated services. Obtain authorization before destructive changes or public exposure.
`

const hybridGuide = `
## Managed hybrid ingress
The native installation manifest declares traefik-cloudflared-docker. This is installation metadata, not a live health check.
Verify Docker access, container status and the host-mcp-ingress bridge before deployment.
Attach applications to the external host-mcp-ingress network. Set traefik.enable=true, traefik.docker.network=host-mcp-ingress, traefik.http.routers.<name>.rule=Host(` + "`app.example.com`" + `), traefik.http.routers.<name>.entrypoints=web and traefik.http.services.<name>.loadbalancer.server.port to the internal application port.
Configure the corresponding public hostname in Cloudflare to the existing Traefik origin, preserving the public Host. Do not assume access to Cloudflare administration.
Do not publish application ports unnecessarily. Application authentication is separate from Host MCP OAuth.
`

func operationsContext() string {
	// Native installations use XDG state, not the configuration directory.
	state := os.Getenv("XDG_STATE_HOME")
	if state == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return operationsGuide
		}
		state = filepath.Join(home, ".local", "state")
	}
	data, err := os.ReadFile(filepath.Join(state, "host-mcp", "installation.env"))
	if err == nil && strings.SplitN(string(data), "\n", 2)[0] == "traefik-cloudflared-docker" {
		return operationsGuide + hybridGuide
	}
	return operationsGuide
}

func registerContext(s *mcp.Server) {
	s.AddResource(&mcp.Resource{URI: operationsURI, Name: "Host MCP operations", Description: "Operational guidance and declared installation context", MIMEType: "text/markdown"}, func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: operationsURI, MIMEType: "text/markdown", Text: operationsContext()}}}, nil
	})
}
