package terminaltools

import (
	"github.com/tchx-dev/host-mcp/internal/terminal/session"
)

type TerminateSessionInput struct {
	ID string `json:"session_id"`
}

const TerminateSessionName = "terminate_session"
const TerminateSessionDescription = "Terminate an execution process group."

func TerminateSession(m *session.Manager, i TerminateSessionInput) (any, error) {
	v, e := m.Get(i.ID)
	if e != nil {
		return nil, e
	}
	v.Stop()
	return v.Poll(0, 1000), nil
}
