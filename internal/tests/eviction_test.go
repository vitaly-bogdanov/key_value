package tests

import (
	"net/http"
	"testing"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

func TestValuesEvictsLeastRecentlyUsed(t *testing.T) {
	application := newApp(t, 2, "")

	for _, key := range []string{"a", "b"} {
		status, _, raw := application.post(t, protocol.Set, key, key, 60)
		if status != http.StatusOK {
			t.Fatalf("SET %s %d %s", key, status, raw)
		}
	}
	status, _, raw := application.post(t, protocol.Get, "a", "a", 60)
	if status != http.StatusOK {
		t.Fatalf("GET a %d %s", status, raw)
	}
	status, _, raw = application.post(t, protocol.Set, "c", "c", 60)
	if status != http.StatusOK {
		t.Fatalf("SET c %d %s", status, raw)
	}

	status, _, raw = application.post(t, protocol.Get, "b", "b", 60)
	if status != http.StatusNotFound {
		t.Fatalf("GET b %d %s", status, raw)
	}
	status, body, raw := application.post(t, protocol.Get, "a", "a", 60)
	if status != http.StatusOK || body.Value != "a" {
		t.Fatalf("GET a %d %s", status, raw)
	}
	status, body, raw = application.post(t, protocol.Get, "c", "c", 60)
	if status != http.StatusOK || body.Value != "c" {
		t.Fatalf("GET c %d %s", status, raw)
	}
}
