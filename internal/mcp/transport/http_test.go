package transport

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"net/http/httptest"
	"testing"
)

func TestHTTP(t *testing.T) {
	h := HTTP(mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1"}, nil))
	for _, c := range []struct {
		path string
		code int
	}{{"/healthz", 200}, {"/missing", 404}} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", c.path, nil))
		if w.Code != c.code {
			t.Fatal(w.Code)
		}
	}
}
