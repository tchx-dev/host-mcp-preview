package mcpserver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOperationsContext(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	if strings.Contains(operationsContext(), "Managed hybrid ingress") {
		t.Fatal("unexpected hybrid context")
	}
	dir := filepath.Join(state, "host-mcp")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "installation.env"), []byte("traefik-cloudflared-docker\nsecret-path\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got := operationsContext()
	if !strings.Contains(got, "host-mcp-ingress") || strings.Contains(got, "secret-path") {
		t.Fatal("incorrect context")
	}
}
