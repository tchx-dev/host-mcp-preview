//go:build deployment

package systemd_test

import (
	container "github.com/tchx-dev/host-mcp/tests/testkit/container"
	"testing"
)

func TestServiceLifecycle(t *testing.T) {
	id, client, _ := runtime(t)
	client("TestClientTools")
	container.Command(t, nil, "docker", "exec", id, "systemctl", "restart", "host-mcp.service")
	client("TestClientHealth")
}
