//go:build deployment

package container

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func Command(t *testing.T, env []string, name string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, name, args...)
	c.Env = append(os.Environ(), env...)
	out, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v: %s", name, args, err, out)
	}
	return string(out)
}
func Compose(t *testing.T, rotate bool) (string, func(...string) string) {
	t.Helper()
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	project := fmt.Sprintf("host-mcp-test-%d", time.Now().UnixNano())
	size, files := "10m", "5"
	if rotate {
		size, files = "64k", "3"
	}
	env := []string{"HOST_MCP_LOG_MAX_SIZE=" + size, "HOST_MCP_LOG_MAX_FILE=" + files, "HOST_MCP_LOG_LEVEL=info", "HOST_MCP_LOG_FORMAT=json"}
	run := func(args ...string) string {
		return Command(t, env, "docker", append([]string{"compose", "-f", filepath.Join(root, "tests", "deployment", "compose.yaml"), "-p", project}, args...)...)
	}
	t.Cleanup(func() { run("down", "--rmi", "local") })
	run("up", "-d", "--build", "--no-deps", "host-mcp")
	id := strings.TrimSpace(run("ps", "-q", "host-mcp"))
	if id == "" {
		t.Fatal("missing container")
	}
	// Reuse the compiled test executable as the independent client.
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return id, func(args ...string) string {
		return Command(t, nil, "docker", append([]string{"run", "--rm", "--network", "container:" + id, "-v", bin + ":/client:ro", "--entrypoint", "/client", "debian:bookworm-slim", "-test.v"}, args...)...)
	}
}
