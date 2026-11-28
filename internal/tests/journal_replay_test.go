package tests

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValuesSurvivesJournalReplay(t *testing.T) {
	dir := t.TempDir()
	application := newApp(t, 1000, dir)

	if raw := application.command(t, "SET user 42 60"); raw != "OK 42" {
		t.Fatalf("SET %s", raw)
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
	if raw := again.command(t, "GET user"); raw != "OK 42" {
		t.Fatalf("GET after journal replay %s", raw)
	}
}
