//go:build e2e

package observability_test

import (
	logging "github.com/tchx-dev/host-mcp/tests/testkit/logging"
	"testing"
)

func TestLevels(t *testing.T) {
	logs, _ := scenario(t)
	for _, e := range logging.Events(t, logs) {
		if e["tool"] == "poll_session" {
			t.Fatal("polling logged at INFO")
		}
	}
}
