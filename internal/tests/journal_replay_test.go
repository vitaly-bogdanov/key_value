package tests

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

func TestValuesSurvivesJournalReplay(t *testing.T) {
	dir := t.TempDir()
	application := newApp(t, 1000, dir)

	status, _, raw := application.post(t, protocol.Set, "user", "42", 60)
	if status != http.StatusOK {
		t.Fatalf("SET %d %s", status, raw)
	}

	journalPath := filepath.Join(dir, "journal.json")
	journalBytes, err := os.ReadFile(journalPath)
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	application.stop(t)

	// Краш без снимка: оставляем только WAL.
	if err := os.Remove(filepath.Join(dir, "storage.json")); err != nil && !os.IsNotExist(err) {
		t.Fatalf("remove snapshot: %v", err)
	}
	if err := os.WriteFile(journalPath, journalBytes, 0o644); err != nil {
		t.Fatalf("restore journal file: %v", err)
	}

	again := newApp(t, 1000, dir)
	status, body, raw := again.post(t, protocol.Get, "user", "42", 60)
	if status != http.StatusOK || body.Value != "42" {
		t.Fatalf("GET after journal replay %d %s", status, raw)
	}
}
