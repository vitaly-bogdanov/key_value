package storage

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestSet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := NewStore(1)

		test_key := "test_key"
		test_value := "test_value"

		value, err := store.Set(test_key, test_value, time.Minute)

		if err != nil {
			t.Errorf("error: %v", err)
		}

		if value != test_value {
			t.Errorf("expected %s, got %s", test_value, value)
		}

		got := store.data[test_key].value

		if got != test_value {
			t.Errorf("expected %s, got %s", test_value, got)
		}
	})

	t.Run("OverwritesExistingValue", func(t *testing.T) {
		t.Parallel()

		store := NewStore(1)

		test_key := "test_key"
		new_value := "other_value"

		store.Set(test_key, "test_value", time.Minute)

		value, err := store.Set(test_key, new_value, time.Minute)

		if err != nil {
			t.Errorf("error: %v", err)
		}

		if value != new_value {
			t.Errorf("expected %s, got %s", new_value, value)
		}

		got := store.data[test_key].value

		if got != new_value {
			t.Errorf("expected stored value %s, got %s", new_value, got)
		}
	})
}

func TestGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := NewStore(1)

		test_key := "test_key"
		test_value := "test_value"

		store.data = map[string]TTLEntry{
			test_key: {value: test_value, expiresAt: time.Now().Add(time.Minute)},
		}

		value, err := store.Get(test_key)

		if err != nil {
			t.Errorf("expected Key Not Found: %v", err)
		}

		if value != test_value {
			t.Errorf("expected %s, got %s", test_value, value)
		}
	})

	t.Run("KeyNotFoundError", func(t *testing.T) {
		t.Parallel()

		test_key := "test_key"

		store := NewStore(1)

		value, err := store.Get(test_key)

		if err != nil && !errors.Is(err, KeyNotFoundError) {
			t.Errorf("expected Key Not Found: %v", err)
		}

		if value != "" {
			t.Errorf("expected empty string, got %s", value)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()
		store := NewStore(1)

		test_key := "test_key"
		test_value := "test_value"

		store.data = map[string]TTLEntry{
			test_key: {value: test_value, expiresAt: time.Now().Add(time.Minute)},
		}

		value, err := store.Delete(test_key)

		if err != nil {
			t.Errorf("error: %v", err)
		}

		if value != test_value {
			t.Errorf("expected empty string, got %s", value)
		}
	})

	t.Run("KeyNotFoundError", func(t *testing.T) {
		t.Parallel()

		store := NewStore(1)

		test_key := "test_key"

		value, err := store.Delete(test_key)

		if err != nil && !errors.Is(err, KeyNotFoundError) {
			t.Errorf("expected error Key Not Found: %v", err)
		}

		if value != "" {
			t.Errorf("expected empty string, got %s", value)
		}

		got := store.data[test_key].value

		if got != "" {
			t.Errorf("expected empty string, got %s", got)
		}
	})

	t.Run("ExpiredKeyNotFound", func(t *testing.T) {
		t.Parallel()
		store := NewStore(1)
		store.data = map[string]TTLEntry{
			"a": {value: "stale", expiresAt: time.Now().Add(-time.Second)},
		}

		value, err := store.Delete("a")
		if !errors.Is(err, KeyNotFoundError) {
			t.Fatalf("expected Key Not Found, got %v", err)
		}
		if value != "" {
			t.Fatalf("expected empty value, got %q", value)
		}
		if _, ok := store.data["a"]; ok {
			t.Fatal("expired key should be purged")
		}
	})
}

func TestKeys(t *testing.T) {
	t.Run("ReturnsAllKeysSorted", func(t *testing.T) {
		t.Parallel()

		store := NewStore(3)

		store.data = map[string]TTLEntry{
			"b": {value: "value2", expiresAt: time.Now().Add(time.Minute)},
			"a": {value: "value1", expiresAt: time.Now().Add(time.Minute)},
			"c": {value: "value3", expiresAt: time.Now().Add(time.Minute)},
		}

		got := store.Keys()
		want := []string{"a", "b", "c"}

		if !reflect.DeepEqual(got, want) {
			t.Errorf("expected %v, got %v", want, got)
		}
	})

	t.Run("EmptyStore", func(t *testing.T) {
		store := NewStore(1)

		got := store.Keys()

		if len(got) != 0 {
			t.Errorf("expected empty array, got %v", got)
		}
	})

	t.Run("SkipsExpiredKeys", func(t *testing.T) {
		t.Parallel()
		store := NewStore(3)
		store.data = map[string]TTLEntry{
			"live":    {value: "1", expiresAt: time.Now().Add(time.Minute)},
			"expired": {value: "2", expiresAt: time.Now().Add(-time.Second)},
		}

		got := store.Keys()
		if !reflect.DeepEqual(got, []string{"live"}) {
			t.Fatalf("expected [live], got %v", got)
		}
	})
}

func TestLen(t *testing.T) {
	t.Run("ReturnsCorrectLength", func(t *testing.T) {
		t.Parallel()
		store := NewStore(3)

		store.data = map[string]TTLEntry{
			"a": {value: "value1", expiresAt: time.Now().Add(time.Minute)},
			"b": {value: "value2", expiresAt: time.Now().Add(time.Minute)},
			"c": {value: "value3", expiresAt: time.Now().Add(time.Minute)},
		}

		got := store.Len()
		want := 3

		if got != want {
			t.Errorf("expected %d, got %d", want, got)
		}
	})

	t.Run("EmptyStore", func(t *testing.T) {
		t.Parallel()
		store := NewStore(1)

		got := store.Len()
		want := 0

		if got != want {
			t.Errorf("expected %d, got %d", want, got)
		}
	})
}

func TestExists(t *testing.T) {
	t.Run("ReturnsTrue", func(t *testing.T) {
		t.Parallel()
		store := NewStore(1)

		store.data = map[string]TTLEntry{
			"a": {value: "value1", expiresAt: time.Now().Add(time.Minute)},
		}

		got := store.Exists("a")

		if !got {
			t.Errorf("expected true, got false")
		}
	})

	t.Run("ReturnsFalse", func(t *testing.T) {
		t.Parallel()
		store := NewStore(1)

		got := store.Exists("a")

		if got {
			t.Errorf("expected false, got true")
		}
	})

	t.Run("ExpiredReturnsFalse", func(t *testing.T) {
		t.Parallel()
		store := NewStore(1)
		store.data = map[string]TTLEntry{
			"a": {value: "stale", expiresAt: time.Now().Add(-time.Second)},
		}

		if store.Exists("a") {
			t.Fatal("expected false for expired key")
		}
		if _, ok := store.data["a"]; ok {
			t.Fatal("expired key should be purged")
		}
	})
}

func TestRename(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()
		store := NewStore(1)

		old_key := "old_key"
		new_key := "new_key"
		test_value := "test_value"

		store.data = map[string]TTLEntry{
			old_key: {value: test_value, expiresAt: time.Now().Add(time.Minute)},
		}

		value, err := store.Rename(old_key, new_key)

		if err != nil {
			t.Errorf("expected true, got false")
		}

		if value != test_value {
			t.Errorf("expected %s, got %s", test_value, value)
		}

		got := store.data[new_key].value

		if got != test_value {
			t.Errorf("expected %s, got %s", test_value, got)
		}
	})

	t.Run("KeyNotFoundError", func(t *testing.T) {
		t.Parallel()
		store := NewStore(1)

		old_key := "old_key"
		new_key := "new_key"

		value, err := store.Rename(old_key, new_key)

		if err != nil && !errors.Is(err, KeyNotFoundError) {
			t.Errorf("expected error Key Not Found: %v", err)
		}

		if value != "" {
			t.Errorf("expected empty string, got %s", value)
		}
	})
}

func TestClear(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := NewStore(1)

		store.data = map[string]TTLEntry{
			"a": {value: "value1", expiresAt: time.Now().Add(time.Minute)},
		}

		store.Clear()

		got := len(store.data)
		want := 0

		if got != 0 {
			t.Errorf("expected %d, got %d", want, got)
		}
	})
}

func TestIncr(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := NewStore(1)

		store.data = map[string]TTLEntry{
			"a": {value: "1", expiresAt: time.Now().Add(time.Minute)},
		}

		got, err := store.Incr("a")
		want := 2

		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}

		if got != want {
			t.Errorf("expected %d, got %d", want, got)
		}
	})
}

func TestDecr(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()
		store := NewStore(1)

		store.data = map[string]TTLEntry{
			"a": {value: "1", expiresAt: time.Now().Add(time.Minute)},
		}

		got, err := store.Decr("a")
		want := 0

		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}

		if got != want {
			t.Errorf("expected 0, got %d", got)
		}
	})
}

func TestSnapshotRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "storage.json")

	store := NewStore(10)
	t.Cleanup(func() { _ = store.Close() })
	store.config.FilePath = path

	if _, err := store.Set("a", "1", time.Hour); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := store.Snapshot(); err != nil {
		t.Fatalf("snapshot: %v", err)
	}

	restored := NewStore(10)
	t.Cleanup(func() { _ = restored.Close() })
	restored.config.FilePath = path
	if err := restored.load(); err != nil {
		t.Fatalf("load: %v", err)
	}

	got, err := restored.Get("a")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got != "1" {
		t.Fatalf("expected 1, got %s", got)
	}
	if !restored.data["a"].expiresAt.After(time.Now()) {
		t.Fatal("expected absolute expiresAt to be restored")
	}
}

func TestSnapshotSkipsExpired(t *testing.T) {
	path := filepath.Join(t.TempDir(), "storage.json")

	store := NewStore(10)
	t.Cleanup(func() { _ = store.Close() })
	store.config.FilePath = path

	store.mu.Lock()
	store.data["old"] = TTLEntry{value: "x", expiresAt: time.Now().Add(-time.Second)}
	store.data["new"] = TTLEntry{value: "y", expiresAt: time.Now().Add(time.Hour)}
	store.mu.Unlock()

	if err := store.Snapshot(); err != nil {
		t.Fatalf("snapshot: %v", err)
	}

	restored := NewStore(10)
	t.Cleanup(func() { _ = restored.Close() })
	restored.config.FilePath = path
	if err := restored.load(); err != nil {
		t.Fatalf("load: %v", err)
	}

	if _, ok := restored.data["old"]; ok {
		t.Fatal("expired key was restored")
	}
	if restored.data["new"].value != "y" {
		t.Fatal("live key was not restored")
	}
}

func TestEvictsLeastRecentlyUsed(t *testing.T) {
	store := NewStore(2)
	t.Cleanup(func() { _ = store.Close() })

	if _, err := store.Set("a", "1", time.Hour); err != nil {
		t.Fatalf("set a: %v", err)
	}
	if _, err := store.Set("b", "2", time.Hour); err != nil {
		t.Fatalf("set b: %v", err)
	}
	if _, err := store.Get("a"); err != nil {
		t.Fatalf("get a: %v", err)
	}
	if _, err := store.Set("c", "3", time.Hour); err != nil {
		t.Fatalf("set c: %v", err)
	}

	if _, ok := store.data["b"]; ok {
		t.Fatal("least recently used key was kept")
	}
	if store.data["a"].value != "1" || store.data["c"].value != "3" {
		t.Fatalf("a=%q c=%q", store.data["a"].value, store.data["c"].value)
	}
}

func TestEvictsDownToMaxSize(t *testing.T) {
	store := NewStore(2)
	t.Cleanup(func() { _ = store.Close() })

	now := time.Now()
	store.mu.Lock()
	for _, key := range []string{"cold", "warm", "hot"} {
		store.data[key] = TTLEntry{value: key, expiresAt: now.Add(time.Hour)}
		store.touch(key)
	}
	store.mu.Unlock()

	if _, err := store.Set("new", "4", time.Hour); err != nil {
		t.Fatalf("set: %v", err)
	}
	if len(store.data) != 2 {
		t.Fatalf("expected 2 keys, got %d", len(store.data))
	}
	if _, ok := store.data["hot"]; !ok {
		t.Fatal("most recently used key was evicted")
	}
	if _, ok := store.data["new"]; !ok {
		t.Fatal("new key was not stored")
	}
}
