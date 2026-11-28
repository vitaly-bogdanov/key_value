package tests

import "testing"

func TestValuesEvictsLeastRecentlyUsed(t *testing.T) {
	application := newApp(t, 2, "")

	for _, key := range []string{"a", "b"} {
		if raw := application.command(t, "SET "+key+" "+key+" 60"); raw != "OK "+key {
			t.Fatalf("SET %s %s", key, raw)
		}
	}
	if raw := application.command(t, "GET a"); raw != "OK a" {
		t.Fatalf("GET a %s", raw)
	}
	if raw := application.command(t, "SET c c 60"); raw != "OK c" {
		t.Fatalf("SET c %s", raw)
	}
	if raw := application.command(t, "GET b"); raw != "ERR Key Not Found" {
		t.Fatalf("GET b %s", raw)
	}
	if raw := application.command(t, "GET a"); raw != "OK a" {
		t.Fatalf("GET a %s", raw)
	}
	if raw := application.command(t, "GET c"); raw != "OK c" {
		t.Fatalf("GET c %s", raw)
	}
}
