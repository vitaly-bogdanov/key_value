package storage

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

type snapshotEntry struct {
	Value     string    `json:"value"`
	ExpiresAt time.Time `json:"expires_at"`
}

// startSnapshots запускает фоновый цикл: раз в SnapshotInterval вызывается Snapshot.
// Пустой путь к файлу или нулевой интервал цикл не запускают.
// Close закрывает s.stop, и цикл заканчивается.
func (s *Store) startSnapshots() {
	if s.config.FilePath == "" || s.config.SnapshotInterval <= 0 {
		return
	}

	go func() {
		ticker := time.NewTicker(s.config.SnapshotInterval)
		defer ticker.Stop()

		for {
			select {
			case <-s.stop:
				return
			case <-ticker.C:
				if err := s.Snapshot(); err != nil {
					log.Printf("storage snapshot: %v", err)
				}
			}
		}
	}()
}

// Snapshot копирует живые ключи из мапы и записывает их в storage.json.
// Просроченные ключи в файл не попадают. Ошибка записи возвращается вызывающему коду.
func (s *Store) Snapshot() error {
	if s.config.FilePath == "" {
		return nil
	}

	s.snapMu.Lock()
	defer s.snapMu.Unlock()

	s.mu.RLock()
	copied := make(map[string]snapshotEntry, len(s.data))
	now := time.Now()
	for key, entry := range s.data {
		if expiredAt(entry.expiresAt, now) {
			continue
		}
		copied[key] = snapshotEntry{Value: entry.value, ExpiresAt: entry.expiresAt}
	}
	s.mu.RUnlock()

	return writeSnapshot(s.config.FilePath, copied)
}

// load читает storage.json в мапу при старте NewStore.
// Отсутствующий или пустой файл оставляет мапу пустой. Просроченные ключи пропускаются.
func (s *Store) load() error {
	if s.config.FilePath == "" {
		return nil
	}

	file, err := os.Open(s.config.FilePath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()

	var raw map[string]snapshotEntry
	if err := json.NewDecoder(file).Decode(&raw); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}

	now := time.Now()
	data := make(map[string]TTLEntry, len(raw))
	for key, entry := range raw {
		if expiredAt(entry.ExpiresAt, now) {
			continue
		}
		data[key] = TTLEntry{value: entry.Value, expiresAt: entry.ExpiresAt}
	}

	s.data = data
	s.lru.Init()
	for key := range s.data {
		s.touch(key)
	}
	return nil
}

// writeSnapshot пишет data во временный файл рядом с path и переименовывает его поверх path.
// Если запись оборвётся, прежний файл останется целым.
func writeSnapshot(path string, data map[string]snapshotEntry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	file, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	name := file.Name()

	err = json.NewEncoder(file).Encode(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		os.Remove(name)
		return err
	}

	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}
