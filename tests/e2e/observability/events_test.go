//go:build e2e

package observability_test

import (
	logging "github.com/tchx-dev/host-mcp/tests/testkit/logging"
	"testing"
)

func TestEvents(t *testing.T) {
	logs, _ := scenario(t)
	counts := map[string]int{}
	for _, e := range logging.Events(t, logs) {
		event, _ := e["event"].(string)
		counts[event]++
	}
	for _, event := range []string{"server.starting", "http.listening", "server.stopped", "process.started", "process.exited"} {
		if counts[event] != 1 {
			t.Fatal(event, counts)
		}
	}
	if counts["tool.completed"] != 2 {
		t.Fatal(counts)
	}
	t.Logf("captured %d bytes", len(logs))
}
