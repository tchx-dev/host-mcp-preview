//go:build deployment

package docker_test

import (
	"encoding/json"
	container "github.com/tchx-dev/host-mcp/tests/testkit/container"
	"strings"
	"testing"
)

func TestLogRotation(t *testing.T) {
	id, client := container.Compose(t, true)
	initial := container.Command(t, nil, "docker", "logs", id)
	if !strings.Contains(initial, "server.starting") {
		t.Fatal(initial)
	}
	t.Log(client("-test.run=^TestClientLoad$"))
	logs := container.Command(t, nil, "docker", "logs", id)
	if strings.Contains(logs, "server.starting") {
		t.Fatal("old records not evicted")
	}
	if !strings.Contains(logs, "\"tool\":\"read_file\"") {
		t.Fatal("recent records missing")
	}
	if strings.Contains(logs, "\"tool\":\"poll_session\"") {
		t.Fatal("polling noise")
	}
	for _, line := range strings.Split(strings.TrimSpace(logs), "\n") {
		if !json.Valid([]byte(line)) {
			t.Fatal("invalid retained JSON", line)
		}
	}
	t.Logf("retained uncompressed log bytes: %d", len(logs))
	t.Log(client("-test.run=^TestClientHealth$"))
}
