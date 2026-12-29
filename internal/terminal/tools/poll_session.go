package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
)

type PollSessionInput struct {
	ID     string `json:"session_id"`
	Cursor int64  `json:"cursor,omitempty"`
	Yield  int    `json:"yield_time_ms,omitempty"`
}

const PollSessionName = "poll_session"
const PollSessionDescription = "Read incremental combined output and process status."

func PollSession(m *session.Manager, i PollSessionInput) (any, error) {
	v, e := m.Get(i.ID)
	if e != nil {
		return nil, e
	}
	return v.Poll(i.Cursor, i.Yield), nil
}
