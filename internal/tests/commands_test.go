package tests

import (
	"net/http"
	"testing"
	"time"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

func TestValuesCommands(t *testing.T) {
	application := newApp(t, 1000, "")

	status, body, raw := application.post(t, protocol.Set, "user", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("SET %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Get, "user", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("GET %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Exists, "user", "1", 60)
	if status != http.StatusOK || body.Value != true {
		t.Fatalf("EXISTS %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Incr, "user", "1", 60)
	if status != http.StatusOK || body.Value != float64(2) {
		t.Fatalf("INCR %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Decr, "user", "1", 60)
	if status != http.StatusOK || body.Value != float64(1) {
		t.Fatalf("DECR %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Keys, "user", "1", 60)
	keys, _ := body.Value.([]any)
	if status != http.StatusOK || len(keys) != 1 || keys[0] != "user" {
		t.Fatalf("KEYS %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Rename, "user", "account", 60)
	if status != http.StatusOK || body.Key != "user" || body.Value != "1" {
		t.Fatalf("RENAME %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Get, "account", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("GET renamed %d %s", status, raw)
	}

	status, _, raw = application.post(t, protocol.Get, "user", "1", 60)
	if status != http.StatusNotFound {
		t.Fatalf("GET old key %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Delete, "account", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("DELETE %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Exists, "account", "1", 60)
	if status != http.StatusOK || body.Value != false {
		t.Fatalf("EXISTS after delete %d %s", status, raw)
	}

	cmds, err := application.journal.Load()
	if err != nil {
		t.Fatalf("journal: %v", err)
	}
	got := make([]string, 0, len(cmds))
	for _, cmd := range cmds {
		got = append(got, cmd.Op)
		if cmd.TTL != 60*time.Second {
			t.Fatalf("journal ttl: %+v", cmd)
		}
	}
	want := []string{"SET", "INCR", "DECR", "RENAME", "DELETE"}
	if len(got) != len(want) {
		t.Fatalf("journal ops %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("journal ops %v", got)
		}
	}
}
