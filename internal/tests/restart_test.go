package tests

import (
	"net/http"
	"testing"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

func TestValuesSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	application := newApp(t, 1000, dir)

	status, _, raw := application.post(t, protocol.Set, "user", "1", 60)
	if status != http.StatusOK {
		t.Fatalf("SET %d %s", status, raw)
	}
	application.stop(t)

	again := newApp(t, 1000, dir)
	status, body, raw := again.post(t, protocol.Get, "user", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("GET after restart %d %s", status, raw)
	}
}
