//go:build deployment

package docker_test

import (
	container "github.com/tchx-dev/host-mcp/tests/testkit/container"
	"strings"
	"testing"
)

func TestLogPersistence(t *testing.T) {
	id, client := container.Compose(t, false)
	t.Log(client("-test.run=^TestClientTools$"))
	logs := container.Command(t, nil, "docker", "logs", id)
	for _, event := range []string{"process.started", "process.exited", "tool.completed"} {
		if !strings.Contains(logs, event) {
			t.Fatal(event)
		}
	}
	if strings.Contains(logs, "SECRET_DEPLOYMENT") {
		t.Fatal("secret leaked")
	}
	container.Command(t, nil, "docker", "restart", id)
	t.Log(client("-test.run=^TestClientHealth$"))
	after := container.Command(t, nil, "docker", "logs", id)
	if !strings.Contains(after, "process.started") {
		t.Fatal("logs lost on restart")
	}
}
