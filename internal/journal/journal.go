package journal

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

type Command struct {
	Op    string        `json:"op"`
	Key   string        `json:"key"`
	Value string        `json:"value"`
	TTL   time.Duration `json:"ttl"`
}

type Journal struct {
	filename string
	fd       *os.File
	mu       sync.Mutex
	config   Config
}

// NewJournal открывает файл журнала для дописывания; при ошибке открытия паникует.
func NewJournal() *Journal {
	config := NewConfig()
	fd, err := os.OpenFile(config.FilePath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o644)
	if err != nil {
		err := fmt.Errorf("failed to open journal file: %w", err)
		panic(err)
	}
	return &Journal{filename: config.FilePath, fd: fd, config: config}
}

// Append дописывает команду в журнал как JSON-строку и синхронизирует файл на диск.
func (j *Journal) Append(
	op, key, value string,
	ttl time.Duration,
) error {
	j.mu.Lock()
	defer j.mu.Unlock()

	cmd := Command{Op: op, Key: key, Value: value, TTL: ttl}
	if err := json.NewEncoder(j.fd).Encode(cmd); err != nil {
		return err
	}
	return j.fd.Sync()
}

// Load читает журнал с начала файла и возвращает команды по порядку строк.
// Битая JSON-строка прерывает чтение с ошибкой.
func (j *Journal) Load() ([]Command, error) {
	j.mu.Lock()
	defer j.mu.Unlock()

	if _, err := j.fd.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(j.fd)
	cmds := make([]Command, 0)
	for scanner.Scan() {
		var cmd Command
		if err := json.Unmarshal(scanner.Bytes(), &cmd); err != nil {
			return nil, err
		}
		cmds = append(cmds, cmd)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return cmds, nil
}

// Truncate очищает файл журнала после успешного снимка или восстановления.
func (j *Journal) Truncate() error {
	j.mu.Lock()
	defer j.mu.Unlock()

	if err := j.fd.Truncate(0); err != nil {
		return err
	}
	_, err := j.fd.Seek(0, io.SeekStart)
	return err
}

// Close закрывает файловый дескриптор журнала.
func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.fd.Close()
}
