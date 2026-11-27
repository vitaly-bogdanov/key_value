package metrics

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var errMiss = errors.New("miss")

type stubStore struct {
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

// Len возвращает настроенную длину хранилища.
func (s *stubStore) Len() int {
	return s.length
}

// Keys возвращает настроенный список ключей.
func (s *stubStore) Keys() []string {
	return s.keys
}

// Clear помечает, что очистка была вызвана.
func (s *stubStore) Clear() {
	s.cleared = true
}

// Rename запоминает старый и новый ключ.
func (s *stubStore) Rename(oldKey string, newKey string) (string, error) {
	s.gotOld = oldKey
	s.gotNew = newKey
	return s.value, s.err
}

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

// newMetrics возвращает *MetricsMiddleware для проверки счётчиков в тестах.
func newMetrics(inner Storer) *MetricsMiddleware {
	return NewMetricsMiddleware(inner).(*MetricsMiddleware)
}

func TestGet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value"}
		metrics := newMetrics(store)

		value, err := metrics.Get("test_key")

		if err != nil {
			t.Errorf("error: %v", err)
		}

		if value != "test_value" {
			t.Errorf("expected %s, got %s", "test_value", value)
		}

		if store.gotKey != "test_key" {
			t.Errorf("expected key %s, got %s", "test_key", store.gotKey)
		}

		if metrics.getCalls != 1 {
			t.Errorf("expected 1 call, got %d", metrics.getCalls)
		}

		if metrics.getMisses != 0 {
			t.Errorf("expected 0 misses, got %d", metrics.getMisses)
		}
	})

	t.Run("Miss", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{err: errMiss}
		metrics := newMetrics(store)

		value, err := metrics.Get("test_key")

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}

		if value != "" {
			t.Errorf("expected empty string, got %s", value)
		}

		if metrics.getCalls != 1 {
			t.Errorf("expected 1 call, got %d", metrics.getCalls)
		}

		if metrics.getMisses != 1 {
			t.Errorf("expected 1 miss, got %d", metrics.getMisses)
		}
	})
}

func TestSet(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value"}
		metrics := newMetrics(store)

		value, err := metrics.Set("test_key", "test_value", time.Minute)

		if err != nil {
			t.Errorf("error: %v", err)
		}

		if value != "test_value" {
			t.Errorf("expected %s, got %s", "test_value", value)
		}

		if store.gotKey != "test_key" || store.gotValue != "test_value" || store.gotTTL != time.Minute {
			t.Errorf("expected set test_key test_value %s, got %s %s %s", time.Minute, store.gotKey, store.gotValue, store.gotTTL)
		}

		if metrics.setCalls != 1 {
			t.Errorf("expected 1 call, got %d", metrics.setCalls)
		}

		if metrics.setMisses != 0 {
			t.Errorf("expected 0 misses, got %d", metrics.setMisses)
		}
	})

	t.Run("Miss", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{err: errMiss}
		metrics := newMetrics(store)

		_, err := metrics.Set("test_key", "test_value", time.Minute)

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}

		if metrics.setCalls != 1 {
			t.Errorf("expected 1 call, got %d", metrics.setCalls)
		}

		if metrics.setMisses != 1 {
			t.Errorf("expected 1 miss, got %d", metrics.setMisses)
		}
	})
}

func TestDelete(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value"}
		metrics := newMetrics(store)

		value, err := metrics.Delete("test_key")

		if err != nil {
			t.Errorf("error: %v", err)
		}

		if value != "test_value" {
			t.Errorf("expected %s, got %s", "test_value", value)
		}

		if metrics.deleteCalls != 1 || metrics.deleteMisses != 0 {
			t.Errorf("expected 1 call and 0 misses, got %d calls and %d misses", metrics.deleteCalls, metrics.deleteMisses)
		}
	})

	t.Run("Miss", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{err: errMiss}
		metrics := newMetrics(store)

		_, err := metrics.Delete("test_key")

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}

		if metrics.deleteCalls != 1 || metrics.deleteMisses != 1 {
			t.Errorf("expected 1 call and 1 miss, got %d calls and %d misses", metrics.deleteCalls, metrics.deleteMisses)
		}
	})
}

func TestLen(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{length: 3}
		metrics := newMetrics(store)

		got := metrics.Len()

		if got != 3 {
			t.Errorf("expected 3, got %d", got)
		}

		if metrics.lenCalls != 1 {
			t.Errorf("expected 1 call, got %d", metrics.lenCalls)
		}
	})
}

func TestKeys(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{keys: []string{"a", "b"}}
		metrics := newMetrics(store)

		got := metrics.Keys()

		if len(got) != 2 || got[0] != "a" || got[1] != "b" {
			t.Errorf("expected [a b], got %v", got)
		}

		if metrics.keysCalls != 1 {
			t.Errorf("expected 1 call, got %d", metrics.keysCalls)
		}
	})
}

func TestClear(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{}
		metrics := newMetrics(store)

		metrics.Clear()

		if !store.cleared {
			t.Errorf("expected clear to reach the inner store")
		}

		if metrics.clearCalls != 1 {
			t.Errorf("expected 1 call, got %d", metrics.clearCalls)
		}
	})
}

func TestRename(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{value: "test_value"}
		metrics := newMetrics(store)

		value, err := metrics.Rename("old_key", "new_key")

		if err != nil {
			t.Errorf("error: %v", err)
		}

		if value != "test_value" {
			t.Errorf("expected %s, got %s", "test_value", value)
		}

		if store.gotOld != "old_key" || store.gotNew != "new_key" {
			t.Errorf("expected rename old_key to new_key, got %s to %s", store.gotOld, store.gotNew)
		}

		if metrics.renameCalls != 1 || metrics.renameMisses != 0 {
			t.Errorf("expected 1 call and 0 misses, got %d calls and %d misses", metrics.renameCalls, metrics.renameMisses)
		}
	})

	t.Run("Miss", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{err: errMiss}
		metrics := newMetrics(store)

		_, err := metrics.Rename("old_key", "new_key")

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}

		if metrics.renameCalls != 1 || metrics.renameMisses != 1 {
			t.Errorf("expected 1 call and 1 miss, got %d calls and %d misses", metrics.renameCalls, metrics.renameMisses)
		}
	})
}

func TestIncr(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{n: 2}
		metrics := newMetrics(store)

		got, err := metrics.Incr("a")

		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}

		if got != 2 {
			t.Errorf("expected 2, got %d", got)
		}

		if metrics.incrCalls != 1 || metrics.incrMisses != 0 {
			t.Errorf("expected 1 call and 0 misses, got %d calls and %d misses", metrics.incrCalls, metrics.incrMisses)
		}
	})

	t.Run("Miss", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{err: errMiss}
		metrics := newMetrics(store)

		_, err := metrics.Incr("a")

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}

		if metrics.incrCalls != 1 || metrics.incrMisses != 1 {
			t.Errorf("expected 1 call and 1 miss, got %d calls and %d misses", metrics.incrCalls, metrics.incrMisses)
		}
	})
}

func TestDecr(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{n: 0}
		metrics := newMetrics(store)

		got, err := metrics.Decr("a")

		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}

		if got != 0 {
			t.Errorf("expected 0, got %d", got)
		}

		if metrics.decrCalls != 1 || metrics.decrMisses != 0 {
			t.Errorf("expected 1 call and 0 misses, got %d calls and %d misses", metrics.decrCalls, metrics.decrMisses)
		}
	})

	t.Run("Miss", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{err: errMiss}
		metrics := newMetrics(store)

		_, err := metrics.Decr("a")

		if !errors.Is(err, errMiss) {
			t.Errorf("expected miss error, got %v", err)
		}

		if metrics.decrCalls != 1 || metrics.decrMisses != 1 {
			t.Errorf("expected 1 call and 1 miss, got %d calls and %d misses", metrics.decrCalls, metrics.decrMisses)
		}
	})
}

func TestExists(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{exists: true}
		metrics := newMetrics(store)

		got := metrics.Exists("a")

		if !got {
			t.Errorf("expected true, got false")
		}

		if store.gotKey != "a" {
			t.Errorf("expected key a, got %s", store.gotKey)
		}

		if metrics.existsCalls != 1 || metrics.existsMisses != 0 {
			t.Errorf("expected 1 call and 0 misses, got %d calls and %d misses", metrics.existsCalls, metrics.existsMisses)
		}
	})

	t.Run("Miss", func(t *testing.T) {
		t.Parallel()

		store := &stubStore{exists: false}
		metrics := newMetrics(store)

		got := metrics.Exists("a")

		if got {
			t.Errorf("expected false, got true")
		}

		if store.gotKey != "a" {
			t.Errorf("expected key a, got %s", store.gotKey)
		}

		if metrics.existsCalls != 1 || metrics.existsMisses != 1 {
			t.Errorf("expected 1 call and 1 miss, got %d calls and %d misses", metrics.existsCalls, metrics.existsMisses)
		}
	})
}

func TestReports(t *testing.T) {
	t.Run("ZeroCalls", func(t *testing.T) {
		t.Parallel()

		metrics := newMetrics(&stubStore{})

		got := metrics.Reports()

		if !strings.Contains(got, "Get: 0, GetMisses: 0") {
			t.Errorf("expected zero get counters, got %s", got)
		}

		if !strings.Contains(got, "AvgGetLatency: 0s") {
			t.Errorf("expected zero average latency, got %s", got)
		}
	})

	t.Run("CountsCallsAndMisses", func(t *testing.T) {
		t.Parallel()

		metrics := newMetrics(&stubStore{err: errMiss})

		metrics.Get("test_key")
		metrics.Get("test_key")

		got := metrics.Reports()

		if !strings.Contains(got, "Get: 2, GetMisses: 2") {
			t.Errorf("expected two gets and two misses, got %s", got)
		}
	})

	t.Run("CountsExistsCalls", func(t *testing.T) {
		t.Parallel()

		metrics := newMetrics(&stubStore{exists: false})

		metrics.Exists("a")

		got := metrics.Reports()

		if !strings.Contains(got, "Exists: 1, ExistsMisses: 1") {
			t.Errorf("expected one exists call and one miss, got %s", got)
		}
	})
}
