package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func readConfig() (map[string]string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("resolve configuration directory: %w", err)
	}
	return readConfigFile(filepath.Join(dir, "host-mcp", "config.env"))
}

func readConfigFile(path string) (map[string]string, error) {
	values := map[string]string{}
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return values, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open configuration: %w", err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for line := 1; scanner.Scan(); line++ {
		raw := strings.TrimSpace(scanner.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		key, value, ok := strings.Cut(raw, "=")
		key = strings.TrimSpace(key)
		switch key {
		case "HOST_MCP_AUTH_MODE", "HOST_MCP_AUTH_ISSUER", "HOST_MCP_AUTH_RESOURCE", "HOST_MCP_AUTH_CLIENT_ID", "HOST_MCP_AUTH_REQUIRED_SCOPES", "HOST_MCP_LISTEN", "HOST_MCP_ROOT", "HOST_MCP_DISABLED_TOOLS", "HOST_MCP_LOG_LEVEL", "HOST_MCP_LOG_FORMAT":
		default:
			ok = false
		}
		if _, exists := values[key]; exists {
			ok = false
		}
		if !ok {
			return nil, fmt.Errorf("invalid configuration at line %d", line)
		}
		values[key] = strings.TrimSpace(value)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read configuration: %w", err)
	}
	return values, nil
}
