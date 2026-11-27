package protocol

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

var errMiss = errors.New("miss")

type stubStore struct {
	calls []string

	value   string
	err     error
	n       int
	keys    []string
	exists  bool
	length  int
	cleared bool

	gotKey   string
	gotValue string
	gotTTL   time.Duration
	gotOld   string
	gotNew   string
}

// Get фиксирует вызов GET и возвращает фикстуру.
func (s *stubStore) Get(key string) (string, error) {
	s.calls = append(s.calls, "GET")
	s.gotKey = key
	return s.value, s.err
}

// Set фиксирует вызов SET и аргументы записи.
func (s *stubStore) Set(key string, value string, ttl time.Duration) (string, error) {
	s.calls = append(s.calls, "SET")
	s.gotKey = key
	s.gotValue = value
	s.gotTTL = ttl
	return s.value, s.err
}

// Delete фиксирует вызов DELETE.
func (s *stubStore) Delete(key string) (string, error) {
	s.calls = append(s.calls, "DELETE")
	s.gotKey = key
	return s.value, s.err
}

// Len фиксирует вызов LEN и возвращает настроенную длину.
func (s *stubStore) Len() int {
	s.calls = append(s.calls, "LEN")
	return s.length
}

// Keys фиксирует вызов KEYS и возвращает настроенный список.
func (s *stubStore) Keys() []string {
	s.calls = append(s.calls, "KEYS")
	return s.keys
}

// Clear фиксирует вызов CLEAR.
func (s *stubStore) Clear() {
	s.calls = append(s.calls, "CLEAR")
	s.cleared = true
}

// Rename фиксирует вызов RENAME и ключи.
func (s *stubStore) Rename(oldKey string, newKey string) (string, error) {
	s.calls = append(s.calls, "RENAME")
	s.gotOld = oldKey
	s.gotNew = newKey
	return s.value, s.err
}

// Incr фиксирует вызов INCR.
func (s *stubStore) Incr(key string) (int, error) {
	s.calls = append(s.calls, "INCR")
	s.gotKey = key
	return s.n, s.err
}

// Decr фиксирует вызов DECR.
func (s *stubStore) Decr(key string) (int, error) {
	s.calls = append(s.calls, "DECR")
	s.gotKey = key
	return s.n, s.err
}

// Exists фиксирует вызов EXISTS.
func (s *stubStore) Exists(key string) bool {
	s.calls = append(s.calls, "EXISTS")
	s.gotKey = key
	return s.exists
}

func TestDispatch(t *testing.T) {
	t.Run("GetSuccess", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value"}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Get, Key: "test_key"})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		if value != "test_value" {
			t.Errorf("expected test_value, got %v", value)
		}
		if store.gotKey != "test_key" {
			t.Errorf("expected key test_key, got %s", store.gotKey)
		}
	})

	t.Run("GetErrorDropsValue", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value", err: errMiss}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Get, Key: "test_key"})

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}
		if value != "" {
			t.Errorf("expected empty string, got %v", value)
		}
	})

	t.Run("SetSuccess", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value"}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{
			Op:    Set,
			Key:   "test_key",
			Value: "test_value",
			TTL:   time.Minute,
		})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		if value != "test_value" {
			t.Errorf("expected test_value, got %v", value)
		}
		if store.gotKey != "test_key" || store.gotValue != "test_value" || store.gotTTL != time.Minute {
			t.Errorf("expected set test_key test_value %s, got %s %s %s", time.Minute, store.gotKey, store.gotValue, store.gotTTL)
		}
	})

	t.Run("SetErrorDropsValue", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value", err: errMiss}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Set, Key: "test_key", Value: "test_value"})

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}
		if value != "" {
			t.Errorf("expected empty string, got %v", value)
		}
	})

	t.Run("DeleteSuccess", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value"}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Delete, Key: "test_key"})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		if value != "test_value" {
			t.Errorf("expected test_value, got %v", value)
		}
		if store.gotKey != "test_key" {
			t.Errorf("expected key test_key, got %s", store.gotKey)
		}
	})

	t.Run("DeleteErrorDropsValue", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value", err: errMiss}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Delete, Key: "test_key"})

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}
		if value != "" {
			t.Errorf("expected empty string, got %v", value)
		}
	})

	t.Run("RenameSuccess", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value"}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Rename, Key: "old_key", Value: "new_key"})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		if value != "test_value" {
			t.Errorf("expected test_value, got %v", value)
		}
		if store.gotOld != "old_key" || store.gotNew != "new_key" {
			t.Errorf("expected rename old_key to new_key, got %s to %s", store.gotOld, store.gotNew)
		}
	})

	t.Run("RenameErrorDropsValue", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value", err: errMiss}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Rename, Key: "old_key", Value: "new_key"})

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}
		if value != "" {
			t.Errorf("expected empty string, got %v", value)
		}
	})

	t.Run("IncrSuccess", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{n: 2}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Incr, Key: "a"})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		if value != 2 {
			t.Errorf("expected 2, got %v", value)
		}
		if store.gotKey != "a" {
			t.Errorf("expected key a, got %s", store.gotKey)
		}
	})

	t.Run("IncrErrorDropsValue", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{n: 2, err: errMiss}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Incr, Key: "a"})

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}
		if value != "" {
			t.Errorf("expected empty string, got %v", value)
		}
	})

	t.Run("DecrSuccess", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{n: -1}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Decr, Key: "a"})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		if value != -1 {
			t.Errorf("expected -1, got %v", value)
		}
		if store.gotKey != "a" {
			t.Errorf("expected key a, got %s", store.gotKey)
		}
	})

	t.Run("DecrErrorDropsValue", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{n: 1, err: errMiss}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Decr, Key: "a"})

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}
		if value != "" {
			t.Errorf("expected empty string, got %v", value)
		}
	})

	t.Run("Len", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{length: 3}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Len})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		if value != 3 {
			t.Errorf("expected 3, got %v", value)
		}
	})

	t.Run("Keys", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{keys: []string{"a", "b"}}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Keys})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		keys, ok := value.([]string)
		if !ok || !reflect.DeepEqual(keys, []string{"a", "b"}) {
			t.Errorf("expected [a b], got %v", value)
		}
	})

	t.Run("Exists", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{exists: true}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Exists, Key: "a"})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		if value != true {
			t.Errorf("expected true, got %v", value)
		}
		if store.gotKey != "a" {
			t.Errorf("expected key a, got %s", store.gotKey)
		}
	})

	t.Run("Clear", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: Clear})

		if err != nil {
			t.Errorf("error: %v", err)
		}
		if value != "" {
			t.Errorf("expected empty string, got %v", value)
		}
		if !store.cleared {
			t.Errorf("expected clear to reach the store")
		}
	})

	t.Run("InvalidOperation", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{}
		protocol := &Protocol{store: store}

		value, err := protocol.Dispatch(context.Background(), Command{Op: "NOPE"})

		if err == nil {
			t.Errorf("expected invalid operation error")
		}
		if value != nil {
			t.Errorf("expected nil, got %v", value)
		}
		if len(store.calls) != 0 {
			t.Errorf("expected no store calls, got %v", store.calls)
		}
	})
}

func TestRestoreOnBoot(t *testing.T) {
	t.Run("RunsCommandsInOrder", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{}
		protocol := &Protocol{store: store}

		protocol.RestoreOnBoot([]Command{
			{Op: Set, Key: "a", Value: "b"},
			{Op: Delete, Key: "a"},
		})

		want := []string{"SET", "DELETE"}
		if !reflect.DeepEqual(store.calls, want) {
			t.Errorf("expected calls %v, got %v", want, store.calls)
		}
	})

	t.Run("ContinuesAfterError", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{err: errMiss}
		protocol := &Protocol{store: store}

		protocol.RestoreOnBoot([]Command{
			{Op: Set, Key: "a", Value: "b"},
			{Op: Delete, Key: "a"},
		})

		want := []string{"SET", "DELETE"}
		if !reflect.DeepEqual(store.calls, want) {
			t.Errorf("expected calls %v, got %v", want, store.calls)
		}
	})
}
