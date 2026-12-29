//go:build e2e

package observability_test

import (
	"strings"
	"testing"
)

func TestRedaction(t *testing.T) {
	logs, _ := scenario(t)
	if strings.Contains(logs, secret) || strings.Contains(logs, "private.txt") {
		t.Fatal("sensitive data leaked")
	}
}
