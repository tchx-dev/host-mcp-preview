//go:build e2e

package observability_test

import (
	logging "github.com/tchx-dev/host-mcp/tests/testkit/logging"
	"strings"
	"testing"
)

func TestCorrelation(t *testing.T) {
	logs, id := scenario(t)
	for _, e := range logging.Events(t, logs) {
		event, _ := e["event"].(string)
		if event == "tool.completed" && (e["request_id"] == nil || e["tool_call_id"] == nil) {
			t.Fatal("missing correlation", e)
		}
		if strings.HasPrefix(event, "process.") && e["session_id"] != id {
			t.Fatal("session correlation", e)
		}
	}
}
