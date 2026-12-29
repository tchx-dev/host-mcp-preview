//go:build deployment

package docker_test

import (
	"encoding/json"
	container "github.com/tchx-dev/host-mcp/tests/testkit/container"
	"strings"
	"testing"
)

func TestLogVolume(t *testing.T) {
	id, client := container.Compose(t, false)
	t.Log(client("-test.run=^TestClientLoad$"))
	logs := container.Command(t, nil, "docker", "logs", id)
	counts := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(logs), "\n") {
		var e map[string]any
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatal(err)
		}
		if e["tool"] == "poll_session" {
			t.Fatal("polling noise")
		}
		event, _ := e["event"].(string)
		counts[event]++
	}
	if counts["tool.completed"] != 2002 || counts["process.started"] != 100 || counts["process.exited"] != 100 {
		t.Fatal(counts)
	}
	if len(logs) > 2*1024*1024 {
		t.Fatal("log volume exceeds budget", len(logs))
	}
	t.Logf("5102 calls, %d JSON bytes, %v", len(logs), counts)
}
