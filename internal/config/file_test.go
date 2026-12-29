package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigFile(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("HOST_MCP_AUTH_MODE", "none")
	t.Setenv("HOST_MCP_LISTEN", "127.0.0.1:9000")
	path := filepath.Join(dir, "host-mcp", "config.env")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# comment\nHOST_MCP_AUTH_MODE=oauth\nHOST_MCP_AUTH_CLIENT_ID=host-client\nHOST_MCP_LISTEN=127.0.0.1:8000\nHOST_MCP_DISABLED_TOOLS=read_file, write_file\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c, err := Load()
	if err != nil || c.Auth.Mode != "none" || c.Auth.ClientID != "host-client" || c.Listen != "127.0.0.1:9000" || !c.Disabled["read_file"] {
		t.Fatal(c, err)
	}
}

func TestInvalidConfigFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.env")
	if _, err := readConfigFile(path); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{"export HOST_MCP_AUTH_MODE=none", "HOST_MCP_ROOT", "HOST_MCP_ROOT=a\nHOST_MCP_ROOT=b", "UNKNOWN=value"} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readConfigFile(path); err == nil {
			t.Fatal("accepted invalid config")
		}
	}
}
