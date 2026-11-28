package tests

import (
	"testing"
	"time"
)

func TestValuesCommands(t *testing.T) {
	application := newApp(t, 1000, "")

	if raw := application.command(t, "SET user 1 60"); raw != "OK 1" {
		t.Fatalf("SET %s", raw)
	}
	if raw := application.command(t, "GET user"); raw != "OK 1" {
		t.Fatalf("GET %s", raw)
	}
	if raw := application.command(t, "EXISTS user"); raw != "OK true" {
		t.Fatalf("EXISTS %s", raw)
	}
	if raw := application.command(t, "INCR user"); raw != "OK 2" {
		t.Fatalf("INCR %s", raw)
	}
	if raw := application.command(t, "DECR user"); raw != "OK 1" {
		t.Fatalf("DECR %s", raw)
	}
	if raw := application.command(t, "KEYS"); raw != "OK user" {
		t.Fatalf("KEYS %s", raw)
	}
	if raw := application.command(t, "RENAME user account"); raw != "OK 1" {
		t.Fatalf("RENAME %s", raw)
	}
	if raw := application.command(t, "GET account"); raw != "OK 1" {
		t.Fatalf("GET renamed %s", raw)
	}
	if raw := application.command(t, "GET user"); raw != "ERR Key Not Found" {
		t.Fatalf("GET old key %s", raw)
	}
	if raw := application.command(t, "DELETE account"); raw != "OK 1" {
		t.Fatalf("DELETE %s", raw)
	}
	if raw := application.command(t, "EXISTS account"); raw != "OK false" {
		t.Fatalf("EXISTS after delete %s", raw)
	}

	cmds, err := application.journal.Load()
	if err != nil {
		t.Fatalf("journal: %v", err)
	}
	want := []struct {
		op  string
		ttl time.Duration
	}{
		{"SET", 60 * time.Second},
		{"INCR", 0},
		{"DECR", 0},
		{"RENAME", 0},
		{"DELETE", 0},
	}
	if len(cmds) != len(want) {
		t.Fatalf("journal ops %+v", cmds)
	}
	for i := range want {
		if cmds[i].Op != want[i].op || cmds[i].TTL != want[i].ttl {
			t.Fatalf("journal command %+v", cmds[i])
		}
	}
}
