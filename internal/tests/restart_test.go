package tests

import "testing"

func TestValuesSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	application := newApp(t, 1000, dir)

	if raw := application.command(t, "SET user 1 60"); raw != "OK 1" {
		t.Fatalf("SET %s", raw)
	}
	application.stop(t)

	again := newApp(t, 1000, dir)
	if raw := again.command(t, "GET user"); raw != "OK 1" {
		t.Fatalf("GET after restart %s", raw)
	}
}
