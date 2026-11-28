package tests

import (
	"strings"
	"testing"
)

func TestValuesRejectsBadRequest(t *testing.T) {
	application := newApp(t, 1000, "")

	if raw := application.command(t, "CLEAR"); !strings.HasPrefix(raw, "ERR ") {
		t.Fatalf("CLEAR %s", raw)
	}
	if raw := application.command(t, "NOPE user"); !strings.Contains(raw, "unknown command") {
		t.Fatalf("unknown op %s", raw)
	}
	if raw := application.command(t, "SET user 1 0"); !strings.Contains(raw, "ttl") {
		t.Fatalf("ttl %s", raw)
	}
}
