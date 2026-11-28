package storage

import (
	"container/list"
	"fmt"
	"log"
	"sort"
	"strconv"
	"sync"
	"time"
)

type TTLEntry struct {
	value     string
	expiresAt time.Time
	elem      *list.Element
}

// newTTLEntry собирает запись значения с моментом истечения ttl.
func newTTLEntry(value string, ttl time.Time) TTLEntry {
	return TTLEntry{
		value:     value,
		expiresAt: ttl,
	}
}

// expiredAt сообщает, что expiresAt уже прошёл относительно now.
// Нулевой expiresAt считается «без срока» и не просрочен.
func expiredAt(expiresAt, now time.Time) bool {
	return !expiresAt.IsZero() && expiresAt.Before(now)
}

type Store struct {
	config   Config
	maxSize  int
	mu       sync.RWMutex
	data     map[string]TTLEntry
	lru      *list.List
	stop     chan struct{}
	stopOnce sync.Once
	snapMu   sync.Mutex
	onChange func(key, op, value string)
}

// NewStore создаёт хранилище с LRU-лимитом maxSize, грузит снимок и
// запускает фоновую очистку TTL и периодические снимки.
// При ошибке конфигурации или загрузки снимка завершает процесс.
func NewStore(maxSize int) *Store {
	config, err := NewConfig()
	if err != nil {
		log.Fatalf("failed to create storage config: %v", err)
	}

	store := &Store{
		config:  config,
		maxSize: maxSize,
		data:    make(map[string]TTLEntry),
		lru:     list.New(),
		stop:    make(chan struct{}),
	}

	if err := store.load(); err != nil {
		log.Fatalf("failed to load storage snapshot: %v", err)
	}

	// очистка просроченных записей
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-store.stop:
				return
			case <-ticker.C:
				store.mu.Lock()
				now := time.Now()
				for key, entry := range store.data {
					if expiredAt(entry.expiresAt, now) {
						store.detach(key)
						delete(store.data, key)
						store.emit(key, "EXPIRE", entry.value)
					}
				}
				store.mu.Unlock()
			}
		}
	}()

	store.startSnapshots()

	return store
}

// Observe регистрирует получателя событий удаления ключа мимо команд клиента:
// истечение TTL и вытеснение LRU. fn не должен вызывать методы Store.
func (s *Store) Observe(fn func(key, op, value string)) {
	s.mu.Lock()
	s.onChange = fn
	s.mu.Unlock()
}

func (s *Store) emit(key, op, value string) {
	if s.onChange != nil {
		s.onChange(key, op, value)
	}
}

// Close останавливает фоновые горутины и пишет финальный снимок на диск.
func (s *Store) Close() error {
	s.stopOnce.Do(func() { close(s.stop) })
	return s.Snapshot()
}

// Set записывает value по key с TTL; пустой ключ — ошибка.
// Обновление живого ключа не занимает новый слот LRU; новый ключ может вытеснить LRU.
func (s *Store) Set(key string, value string, ttl time.Duration) (string, error) {
	if key == "" {
		return "", KeyEmptyError
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	entry, ok := s.data[key]
	live := ok && !expiredAt(entry.expiresAt, now)
	if !ok {
		s.makeRoom()
	}
	if live {
		entry.value = value
		entry.expiresAt = now.Add(ttl)
		s.data[key] = entry
		s.touch(key)
		return value, nil
	}
	if ok {
		s.detach(key)
	}
	s.data[key] = newTTLEntry(value, now.Add(ttl))
	s.touch(key)

	return value, nil
}

// Get возвращает значение по key и обновляет LRU; просроченный или отсутствующий ключ — ошибка.
// Просроченная запись удаляется лениво.
func (s *Store) Get(key string) (string, error) {
	if key == "" {
		return "", KeyEmptyError
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	entry, ok := s.data[key]

	if !ok {
		return "", KeyNotFoundError
	}

	if expiredAt(entry.expiresAt, now) {
		s.detach(key)
		delete(s.data, key)
		s.emit(key, "EXPIRE", entry.value)
		return "", KeyNotFoundError
	}

	s.touch(key)
	return entry.value, nil
}

// Delete удаляет key из мапы и LRU и возвращает прежнее значение.
// Просроченный ключ считается отсутствующим и вычищается.
func (s *Store) Delete(key string) (string, error) {
	if key == "" {
		return "", KeyEmptyError
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]

	if !ok {
		return "", KeyNotFoundError
	}

	if expiredAt(entry.expiresAt, time.Now()) {
		s.detach(key)
		delete(s.data, key)
		s.emit(key, "EXPIRE", entry.value)
		return "", KeyNotFoundError
	}

	s.detach(key)
	delete(s.data, key)
	return entry.value, nil
}

// Exists сообщает, есть ли живой (не просроченный) key; без touch LRU.
// Просроченная запись удаляется лениво.
func (s *Store) Exists(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[key]
	if !ok {
		return false
	}
	if expiredAt(entry.expiresAt, time.Now()) {
		s.detach(key)
		delete(s.data, key)
		s.emit(key, "EXPIRE", entry.value)
		return false
	}
	return true
}

// Keys возвращает отсортированный список живых (не просроченных) ключей.
func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	now := time.Now()
	keys := make([]string, 0, len(s.data))
	for key, entry := range s.data {
		if expiredAt(entry.expiresAt, now) {
			continue
		}
		keys = append(keys, key)
	}

	sort.Strings(keys)

	return keys
}

// Len возвращает число записей в мапе, включая просроченные до фоновой очистки.
func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return len(s.data)
}

// Rename переименовывает oldKey в newKey; при конфликте newKey прежняя запись удаляется.
func (s *Store) Rename(oldKey string, newKey string) (string, error) {
	if oldKey == "" {
		return "", fmt.Errorf("old key is empty: %w", KeyEmptyError)
	}

	if newKey == "" {
		return "", fmt.Errorf("new key is empty: %w", KeyEmptyError)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.data[oldKey]
	if !ok {
		return "", KeyNotFoundError
	}
	if expiredAt(entry.expiresAt, time.Now()) {
		s.detach(oldKey)
		delete(s.data, oldKey)
		s.emit(oldKey, "EXPIRE", entry.value)
		return "", KeyNotFoundError
	}

	if newKey != oldKey {
		if _, exists := s.data[newKey]; exists {
			s.detach(newKey)
			delete(s.data, newKey)
		}
	}

	delete(s.data, oldKey)
	if entry.elem != nil {
		entry.elem.Value = newKey
	}
	s.data[newKey] = entry
	s.touch(newKey)

	return entry.value, nil
}

// Clear удаляет все ключи и сбрасывает LRU-список.
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data = make(map[string]TTLEntry)
	s.lru.Init()
}

// Incr увеличивает целочисленное значение key на 1; отсутствующий или просроченный ключ начинается с 0.
func (s *Store) Incr(key string) (int, error) {
	if key == "" {
		return 0, KeyEmptyError
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	current := 0
	entry, ok := s.data[key]
	live := ok && !expiredAt(entry.expiresAt, now)
	if live {
		value, err := strconv.Atoi(entry.value)
		if err != nil {
			return 0, fmt.Errorf("failed to convert value to int: %v, %w", err, InvalidValueError)
		}
		current = value
	} else {
		if !ok {
			s.makeRoom()
		} else {
			old := entry.value
			s.detach(key)
			s.emit(key, "EXPIRE", old)
		}
		entry = newTTLEntry("", time.Time{})
	}

	current++
	entry.value = strconv.Itoa(current)
	s.data[key] = entry
	s.touch(key)

	return current, nil
}

// Decr уменьшает целочисленное значение key на 1; отсутствующий или просроченный ключ начинается с 0.
func (s *Store) Decr(key string) (int, error) {
	if key == "" {
		return 0, KeyEmptyError
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	current := 0
	entry, ok := s.data[key]
	live := ok && !expiredAt(entry.expiresAt, now)
	if live {
		value, err := strconv.Atoi(entry.value)
		if err != nil {
			return 0, fmt.Errorf("failed to convert value to int: %v, %w", err, InvalidValueError)
		}
		current = value
	} else {
		if !ok {
			s.makeRoom()
		} else {
			old := entry.value
			s.detach(key)
			s.emit(key, "EXPIRE", old)
		}
		entry = newTTLEntry("", time.Time{})
	}

	current--
	entry.value = strconv.Itoa(current)
	s.data[key] = entry
	s.touch(key)

	return current, nil
}
