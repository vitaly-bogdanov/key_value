package tests

import (
	"net/http"
	"testing"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

func TestValuesStoreErrorKeepsJournal(t *testing.T) {
	application := newApp(t, 1000, "")

	status, _, raw := application.post(t, protocol.Set, "n", "x", 60)
	if status != http.StatusOK {
		t.Fatalf("SET %d %s", status, raw)
	}

	status, _, raw = application.post(t, protocol.Incr, "n", "x", 60)
	if status != http.StatusBadRequest {
		t.Fatalf("INCR %d %s", status, raw)
	}

	cmds, err := application.journal.Load()
	if err != nil {
		t.Fatalf("journal: %v", err)
	}
	if len(cmds) != 2 || cmds[0].Op != "SET" || cmds[1].Op != "INCR" {
		t.Fatalf("journal ops %+v", cmds)
	}
}
