package config

import (
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOST_MCP_AUTH_MODE", "none")
	t.Setenv("HOST_MCP_LISTEN", "")
	t.Setenv("HOST_MCP_ROOT", "")
	t.Setenv("HOST_MCP_DISABLED_TOOLS", "")
	c, e := Load()
	if e != nil || c.Listen != "127.0.0.1:8080" || !filepath.IsAbs(c.Root) {
		t.Fatal(c, e)
	}
	t.Setenv("HOST_MCP_ROOT", t.TempDir())
	t.Setenv("HOST_MCP_DISABLED_TOOLS", "read_file, write_file")
	c, e = Load()
	if e != nil || !c.Disabled["read_file"] || !c.Disabled["write_file"] {
		t.Fatal(c, e)
	}
	for _, v := range []string{"0.0.0.0:8080", "[::]:8080", "192.0.2.1:8080", "bad", "localhost:8080"} {
		t.Setenv("HOST_MCP_LISTEN", v)
		if _, e = Load(); e == nil {
			t.Fatal(v)
		}
	}
}

func TestOAuthDefault(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOST_MCP_AUTH_MODE", "")
	t.Setenv("HOST_MCP_AUTH_ISSUER", "")
	t.Setenv("HOST_MCP_AUTH_RESOURCE", "")
	t.Setenv("HOST_MCP_AUTH_CLIENT_ID", "")
	t.Setenv("HOST_MCP_LISTEN", "")
	if _, err := Load(); err == nil {
		t.Fatal("missing OAuth config accepted")
	}
	t.Setenv("HOST_MCP_AUTH_ISSUER", "https://id.example/realms/test")
	t.Setenv("HOST_MCP_AUTH_RESOURCE", "https://host.example/mcp")
	t.Setenv("HOST_MCP_AUTH_CLIENT_ID", "host-client")
	c, err := Load()
	if err != nil || c.Auth.Mode != "oauth" || c.Auth.ClientID != "host-client" {
		t.Fatal(c, err)
	}
}

func TestOAuthClientIDRequired(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOST_MCP_AUTH_MODE", "oauth")
	t.Setenv("HOST_MCP_AUTH_ISSUER", "https://id.example/realms/test")
	t.Setenv("HOST_MCP_AUTH_RESOURCE", "https://host.example/mcp")
	for _, id := range []string{"", " ", " host-client"} {
		t.Setenv("HOST_MCP_AUTH_CLIENT_ID", id)
		if _, err := Load(); err == nil {
			t.Fatalf("accepted client ID %q", id)
		}
	}
}

func TestOAuthListen(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("HOST_MCP_AUTH_MODE", "oauth")
	t.Setenv("HOST_MCP_AUTH_ISSUER", "https://id.example/realms/test")
	t.Setenv("HOST_MCP_AUTH_RESOURCE", "https://host.example/mcp")
	t.Setenv("HOST_MCP_AUTH_CLIENT_ID", "host-client")
	t.Setenv("HOST_MCP_LISTEN", "192.0.2.1:8080")
	if _, err := Load(); err != nil {
		t.Fatal(err)
	}
	for _, listen := range []string{"0.0.0.0:8080", "[::]:8080"} {
		t.Setenv("HOST_MCP_LISTEN", listen)
		if _, err := Load(); err != nil {
			t.Fatal(listen, err)
		}
	}
}
