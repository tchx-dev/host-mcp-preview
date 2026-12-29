package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
	"path/filepath"
)

type ExecCommandInput struct {
	Command string `json:"command"`
	Cwd     string `json:"cwd,omitempty"`
	TTY     bool   `json:"tty,omitempty"`
	Yield   int    `json:"yield_time_ms,omitempty"`
	Timeout int    `json:"timeout_ms,omitempty"`
}

const ExecCommandName = "exec_command"
const ExecCommandDescription = "Execute a shell command on the host; cwd defaults to the configured root."

func ExecCommand(m *session.Manager, root string, i ExecCommandInput) (any, error) {
	cwd := i.Cwd
	if cwd == "" {
		cwd = root
	} else if !filepath.IsAbs(cwd) {
		cwd = filepath.Join(root, cwd)
	}
	v, e := m.Start(i.Command, cwd, i.TTY, i.Timeout)
	if e != nil {
		return nil, e
	}
	if i.Yield == 0 {
		i.Yield = 1000
	}
	return v.Poll(0, i.Yield), nil
}
