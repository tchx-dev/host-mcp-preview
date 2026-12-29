//go:build deployment

package systemd_test

import (
	"fmt"
	container "github.com/tchx-dev/host-mcp/tests/testkit/container"
	"path/filepath"
	"testing"
	"time"
)

func prepare(t *testing.T) func(...string) string {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	project := fmt.Sprintf("host-mcp-systemd-%d", time.Now().UnixNano())
	run := func(a ...string) string {
		return container.Command(t, []string{"HOST_MCP_TEST_BASE=" + project + "-host-mcp"}, "docker", append([]string{"compose", "-f", filepath.Join(root, "tests", "deployment", "compose.yaml"), "-p", project}, a...)...)
	}
	t.Cleanup(func() { run("down", "--rmi", "local") })
	run("build", "host-mcp")
	run("build", "systemd-test")
	run("run", "--rm", "--no-deps", "--entrypoint", "systemd-analyze", "systemd-test", "verify", "/etc/systemd/system/host-mcp.service")
	return run
}
