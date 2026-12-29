package config

import (
	"fmt"
	appauth "github.com/tchx-dev/host-mcp/internal/auth"
	"net"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Listen    string
	Root      string
	Disabled  map[string]bool
	LogLevel  string
	LogFormat string
	Auth      appauth.Config
}

func Load() (Config, error) {
	values, err := readConfig()
	if err != nil {
		return Config{}, err
	}
	return load(func(key string) string {
		if value, ok := os.LookupEnv(key); ok {
			return value
		}
		return values[key]
	})
}

func load(getenv func(string) string) (Config, error) {
	c := Config{Listen: "127.0.0.1:8080", Root: ".", Disabled: map[string]bool{}}
	c.Auth = appauth.Config{Mode: getenv("HOST_MCP_AUTH_MODE"), Issuer: getenv("HOST_MCP_AUTH_ISSUER"), Resource: getenv("HOST_MCP_AUTH_RESOURCE"), ClientID: getenv("HOST_MCP_AUTH_CLIENT_ID"), Scopes: strings.Fields(getenv("HOST_MCP_AUTH_REQUIRED_SCOPES"))}
	if c.Auth.Mode == "" {
		c.Auth.Mode = "oauth"
	}
	if err := c.Auth.Validate(); err != nil {
		return c, err
	}
	c.LogLevel = getenv("HOST_MCP_LOG_LEVEL")
	c.LogFormat = getenv("HOST_MCP_LOG_FORMAT")
	if v := getenv("HOST_MCP_LISTEN"); v != "" {
		c.Listen = v
	}
	host, _, e := net.SplitHostPort(c.Listen)
	if e != nil {
		return c, e
	}
	ip := net.ParseIP(host)
	if ip == nil || (c.Auth.Mode == "none" && !ip.IsLoopback()) {
		return c, fmt.Errorf("listen requires an explicit IP address; unauthenticated mode requires loopback")
	}
	if v := getenv("HOST_MCP_ROOT"); v != "" {
		c.Root = v
	}
	c.Root, e = filepath.Abs(c.Root)
	if e != nil {
		return c, e
	}
	for _, v := range strings.Split(getenv("HOST_MCP_DISABLED_TOOLS"), ",") {
		if v = strings.TrimSpace(v); v != "" {
			c.Disabled[v] = true
		}
	}
	return c, nil
}
