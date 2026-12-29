//go:build deployment

package systemd_test

import (
	container "github.com/tchx-dev/host-mcp/tests/testkit/container"
	"os"
	"strings"
	"testing"
)

func runtime(t *testing.T) (string, func(string), func() string) {
	run := prepare(t)
	probe := run("run", "--rm", "--no-deps", "--entrypoint", "/bin/sh", "systemd-test", "-c", "if test -w /sys/fs/cgroup; then echo writable; else echo read-only; fi")
	if strings.Contains(probe, "read-only") {
		t.Skip("systemd requires writable delegated cgroup v2; static verification passed")
	}
	run("up", "-d", "--no-deps", "systemd-test")
	id := strings.TrimSpace(run("ps", "-q", "systemd-test"))
	if id == "" {
		t.Fatal("systemd container not running")
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	client := func(test string) {
		t.Log(container.Command(t, nil, "docker", "run", "--rm", "--network", "container:"+id, "-v", bin+":/client:ro", "--entrypoint", "/client", "debian:bookworm-slim", "-test.v", "-test.run=^"+test+"$"))
	}
	journal := func() string {
		return container.Command(t, nil, "docker", "exec", id, "journalctl", "--namespace=host-mcp", "-u", "host-mcp.service", "-o", "cat", "--no-pager")
	}
	return id, client, journal
}
