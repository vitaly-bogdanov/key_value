package tests

import (
	"net/http"
	"testing"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

func TestValuesRejectsBadRequest(t *testing.T) {
	application := newApp(t, 1000, "")

	status, _, raw := application.post(t, protocol.Clear, "user", "1", 60)
	if status != http.StatusBadRequest {
		t.Fatalf("CLEAR %d %s", status, raw)
	}

	status, _, raw = application.post(t, "NOPE", "user", "1", 60)
	if status != http.StatusBadRequest {
		t.Fatalf("unknown op %d %s", status, raw)
	}

	status, _, raw = application.post(t, protocol.Set, "user", "1", 0)
	if status != http.StatusBadRequest {
		t.Fatalf("ttl %d %s", status, raw)
	}
}
