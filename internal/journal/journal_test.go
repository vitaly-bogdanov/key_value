package journal

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// openJournal создаёт временный Journal для тестов и закрывает fd в Cleanup.
func openJournal(t *testing.T) *Journal {
	t.Helper()

	path := filepath.Join(t.TempDir(), "journal.json")
	fd, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = fd.Close() })

	return &Journal{filename: path, fd: fd}
}

func TestAppendAndLoadKeepsOrder(t *testing.T) {
	j := openJournal(t)

	if err := j.Append("SET", "a", "1", time.Minute); err != nil {
		t.Fatalf("append: %v", err)
	}
	if err := j.Append("DELETE", "a", "", 0); err != nil {
		t.Fatalf("append: %v", err)
	}

	cmds, err := j.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(cmds) != 2 {
		t.Fatalf("expected 2 commands, got %d", len(cmds))
	}
	if cmds[0].Op != "SET" || cmds[0].Key != "a" || cmds[0].Value != "1" || cmds[0].TTL != time.Minute {
		t.Fatalf("first command: %+v", cmds[0])
	}
	if cmds[1].Op != "DELETE" || cmds[1].Key != "a" {
		t.Fatalf("second command: %+v", cmds[1])
	}
}

func TestLoadEmpty(t *testing.T) {
	j := openJournal(t)

	cmds, err := j.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(cmds) != 0 {
		t.Fatalf("expected empty journal, got %d", len(cmds))
	}
}

func TestAppendAfterLoad(t *testing.T) {
	j := openJournal(t)

	if err := j.Append("SET", "a", "1", time.Second); err != nil {
		t.Fatalf("append: %v", err)
	}
	if _, err := j.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := j.Append("SET", "b", "2", time.Second); err != nil {
		t.Fatalf("append after load: %v", err)
	}

	cmds, err := j.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(cmds) != 2 || cmds[1].Key != "b" {
		t.Fatalf("expected second key b, got %+v", cmds)
	}
}

func TestLoadStopsOnBadLine(t *testing.T) {
	j := openJournal(t)

	if err := j.Append("SET", "a", "1", time.Second); err != nil {
		t.Fatalf("append: %v", err)
	}
	if _, err := j.fd.WriteString("not-json\n"); err != nil {
		t.Fatalf("write: %v", err)
	}

	if _, err := j.Load(); err == nil {
		t.Fatal("expected load error")
	}
}

func TestTruncate(t *testing.T) {
	j := openJournal(t)

	if err := j.Append("SET", "a", "1", time.Second); err != nil {
		t.Fatalf("append: %v", err)
	}
	if err := j.Truncate(); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	cmds, err := j.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(cmds) != 0 {
		t.Fatalf("expected empty journal after truncate, got %+v", cmds)
	}

	if err := j.Append("SET", "b", "2", time.Second); err != nil {
		t.Fatalf("append after truncate: %v", err)
	}
	cmds, err = j.Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(cmds) != 1 || cmds[0].Key != "b" {
		t.Fatalf("expected only b, got %+v", cmds)
	}
}

func TestNewJournalUsesFilePath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "journal.json")
	t.Setenv("JOURNAL_FILE_PATH", path)

	j := NewJournal()
	t.Cleanup(func() { _ = j.Close() })

	if j.filename != path {
		t.Fatalf("expected file %s, got %s", path, j.filename)
	}
	if err := j.Append("SET", "a", "1", time.Second); err != nil {
		t.Fatalf("append: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Size() == 0 {
		t.Fatal("expected journal file to contain the command")
	}
}
