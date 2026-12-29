package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
)

type WriteStdinInput struct {
	ID    string `json:"session_id"`
	Chars string `json:"chars"`
}

const WriteStdinName = "write_stdin"
const WriteStdinDescription = "Send input to an execution session."

func WriteStdin(m *session.Manager, i WriteStdinInput) (any, error) {
	v, e := m.Get(i.ID)
	if e != nil {
		return nil, e
	}
	return ok(v.Write(i.Chars))
}
