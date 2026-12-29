//go:build deployment

package systemd_test

import (
	container "github.com/tchx-dev/host-mcp/tests/testkit/container"
	"strings"
	"testing"
)

func TestJournalPersistence(t *testing.T) {
	id, client, journal := runtime(t)
	client("TestClientTools")
	before := journal()
	if !strings.Contains(before, "process.started") || strings.Contains(before, "SECRET_DEPLOYMENT") {
		t.Fatal("unexpected journal", before)
	}
	container.Command(t, nil, "docker", "exec", id, "systemctl", "restart", "host-mcp.service")
	client("TestClientHealth")
	if !strings.Contains(journal(), "process.started") {
		t.Fatal("journal lost on restart")
	}
	client("TestClientLoad")
	container.Command(t, nil, "docker", "exec", id, "journalctl", "--namespace=host-mcp", "--sync")
	if !strings.Contains(journal(), "read_file") {
		t.Fatal("missing load records")
	}
}
