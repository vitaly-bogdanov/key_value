package tests

import (
	"strings"
	"testing"
)

func TestValuesStoreErrorKeepsJournal(t *testing.T) {
	application := newApp(t, 1000, "")

	if raw := application.command(t, "SET n x 60"); raw != "OK x" {
		t.Fatalf("SET %s", raw)
	}
	if raw := application.command(t, "INCR n"); !strings.Contains(raw, "Invalid value") {
		t.Fatalf("INCR %s", raw)
	}

	cmds, err := application.journal.Load()
	if err != nil {
		t.Fatalf("journal: %v", err)
	}
	if len(cmds) != 2 || cmds[0].Op != "SET" || cmds[1].Op != "INCR" {
		t.Fatalf("journal ops %+v", cmds)
	}
}
