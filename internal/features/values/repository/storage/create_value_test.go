package values_repository

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/vitaly-bogdanov/key_value/internal/journal"
	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

type stubStore struct {
	err    error
	value  string
	n      int
	keys   []string
	exists bool
	length int

	gotKey   string
	gotValue string
	gotTTL   time.Duration
}

// Get запоминает key и возвращает настроенные value/err.
func (s *stubStore) Get(key string) (string, error) {
	s.gotKey = key
	return s.value, s.err
}

// Set запоминает аргументы записи и возвращает фикстуру.
func (s *stubStore) Set(key string, value string, ttl time.Duration) (string, error) {
	s.gotKey = key
	s.gotValue = value
	s.gotTTL = ttl
	return s.value, s.err
}

// Delete запоминает key и возвращает фикстуру удаления.
func (s *stubStore) Delete(key string) (string, error) {
	s.gotKey = key
	return s.value, s.err
}

// Rename запоминает oldKey/newKey в gotKey/gotValue.
func (s *stubStore) Rename(oldKey string, newKey string) (string, error) {
	s.gotKey = oldKey
	s.gotValue = newKey
	return s.value, s.err
}

// Clear — пустая реализация для интерфейса store.
func (s *stubStore) Clear() {}

// Len возвращает настроенную длину.
func (s *stubStore) Len() int { return s.length }

// Keys возвращает настроенный список ключей.
func (s *stubStore) Keys() []string { return s.keys }

// Incr запоминает key и возвращает настроенное число.
func (s *stubStore) Incr(key string) (int, error) {
	s.gotKey = key
	return s.n, s.err
}

// Decr запоминает key и возвращает настроенное число.
func (s *stubStore) Decr(key string) (int, error) {
	s.gotKey = key
	return s.n, s.err
}

// Exists запоминает key и возвращает настроенный флаг.
func (s *stubStore) Exists(key string) bool {
	s.gotKey = key
	return s.exists
}

// newRepo поднимает ValuesRepository с временным журналом над store.
func newRepo(t *testing.T, store protocol.Store) (*ValuesRepository, *journal.Journal) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "journal.json")
	t.Setenv("JOURNAL_FILE_PATH", path)
	j := journal.NewJournal()
	t.Cleanup(func() { _ = j.Close() })

	return NewValuesRepository(protocol.NewProtocol(store), j), j
}

func TestCreateValueAppendsMutations(t *testing.T) {
	ops := []protocol.Operation{
		protocol.Set,
		protocol.Delete,
		protocol.Rename,
		protocol.Clear,
		protocol.Incr,
		protocol.Decr,
	}

	for _, op := range ops {
		t.Run(string(op), func(t *testing.T) {
			store := &stubStore{value: "1", n: 2}
			repo, j := newRepo(t, store)

			got, err := repo.CreateValue(context.Background(), op, "user", "account", 60)
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			if op == protocol.Incr || op == protocol.Decr {
				if got != 2 {
					t.Fatalf("expected 2, got %#v", got)
				}
			}

			cmds, err := j.Load()
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if len(cmds) != 1 {
				t.Fatalf("expected 1 journal command, got %d", len(cmds))
			}
			if cmds[0].Op != string(op) || cmds[0].Key != "user" || cmds[0].Value != "account" {
				t.Fatalf("journal command: %+v", cmds[0])
			}
			if cmds[0].TTL != 60*time.Second {
				t.Fatalf("expected ttl %s, got %s", 60*time.Second, cmds[0].TTL)
			}
		})
	}
}

func TestCreateValueSkipsReads(t *testing.T) {
	ops := []protocol.Operation{protocol.Get, protocol.Exists, protocol.Len, protocol.Keys}

	for _, op := range ops {
		t.Run(string(op), func(t *testing.T) {
			store := &stubStore{value: "1", exists: true, length: 3, keys: []string{"user"}}
			repo, j := newRepo(t, store)

			if _, err := repo.CreateValue(context.Background(), op, "user", "1", 60); err != nil {
				t.Fatalf("create: %v", err)
			}

			cmds, err := j.Load()
			if err != nil {
				t.Fatalf("load: %v", err)
			}
			if len(cmds) != 0 {
				t.Fatalf("expected empty journal, got %+v", cmds)
			}
		})
	}
}

func TestCreateValuePassesStoreResult(t *testing.T) {
	store := &stubStore{keys: []string{"a", "b"}}
	repo, _ := newRepo(t, store)

	got, err := repo.CreateValue(context.Background(), protocol.Keys, "user", "1", 60)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	keys, ok := got.([]string)
	if !ok || len(keys) != 2 || keys[0] != "a" || keys[1] != "b" {
		t.Fatalf("expected keys, got %#v", got)
	}
}

func TestCreateValueConvertsTTL(t *testing.T) {
	store := &stubStore{value: "1"}
	repo, _ := newRepo(t, store)

	if _, err := repo.CreateValue(context.Background(), protocol.Set, "user", "1", 60); err != nil {
		t.Fatalf("create: %v", err)
	}
	if store.gotKey != "user" || store.gotValue != "1" || store.gotTTL != 60*time.Second {
		t.Fatalf("store got key=%s value=%s ttl=%s", store.gotKey, store.gotValue, store.gotTTL)
	}
}

func TestCreateValueDispatchErrorKeepsJournal(t *testing.T) {
	store := &stubStore{err: errors.New("store full")}
	repo, j := newRepo(t, store)

	_, err := repo.CreateValue(context.Background(), protocol.Set, "user", "1", 60)
	if !errors.Is(err, store.err) {
		t.Fatalf("expected store full, got %v", err)
	}

	cmds, loadErr := j.Load()
	if loadErr != nil {
		t.Fatalf("load: %v", loadErr)
	}
	if len(cmds) != 1 || cmds[0].Op != "SET" {
		t.Fatalf("expected journal SET before failed apply, got %+v", cmds)
	}
}

func TestCreateValueAppendError(t *testing.T) {
	store := &stubStore{value: "1"}
	repo, j := newRepo(t, store)
	if err := j.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	_, err := repo.CreateValue(context.Background(), protocol.Set, "user", "1", 60)
	if err == nil {
		t.Fatal("expected append error")
	}
	if store.gotKey != "" {
		t.Fatalf("store must not be mutated when journal append fails, got key %q", store.gotKey)
	}
}

func TestCreateValueCancelledContext(t *testing.T) {
	store := &stubStore{value: "1"}
	repo, j := newRepo(t, store)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := repo.CreateValue(ctx, protocol.Set, "user", "1", 60)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected canceled, got %v", err)
	}

	cmds, loadErr := j.Load()
	if loadErr != nil {
		t.Fatalf("load: %v", loadErr)
	}
	if len(cmds) != 0 {
		t.Fatalf("expected empty journal, got %+v", cmds)
	}
}
