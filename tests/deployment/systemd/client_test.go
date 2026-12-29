//go:build deployment

package systemd_test

import (
	mcpclient "github.com/tchx-dev/host-mcp/tests/testkit/mcp"
	"testing"
)

func TestClientHealth(t *testing.T) { mcpclient.Health(t) }
func TestClientTools(t *testing.T)  { mcpclient.Tools(t) }
func TestClientLoad(t *testing.T)   { mcpclient.Load(t) }
