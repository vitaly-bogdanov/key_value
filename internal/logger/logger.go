package logger

import (
	"log"
	"os"
	"time"
)

type Storer interface {
	Get(key string) (string, error)
	Set(key string, value string, ttl time.Duration) (string, error)
	Delete(key string) (string, error)
	Len() int
	Keys() []string
	Clear()
	Rename(oldKey string, newKey string) (string, error)
	Incr(key string) (int, error)
	Decr(key string) (int, error)
	Exists(key string) bool
}

type LoggerMiddleware struct {
	inner  Storer
	logger *log.Logger
}

// NewLoggerMiddleware оборачивает store и пишет вызовы операций в stdout.
func NewLoggerMiddleware(inner Storer) Storer {
	return &LoggerMiddleware{
		inner:  inner,
		logger: log.New(os.Stdout, "[log] ", log.Ltime|log.Lmicroseconds),
	}
}

// Get логирует запрос и результат чтения ключа.
func (l *LoggerMiddleware) Get(key string) (string, error) {
	l.logger.Printf("GET key: %s", key)
	got, err := l.inner.Get(key)
	if err != nil {
		l.logger.Printf("error getting key: %s, %v", key, err)
		return "", err
	}
	l.logger.Printf("got value: %s for key: %s", got, key)
	return got, nil
}

// Set логирует параметры записи и делегирует во внутренний store.
func (l *LoggerMiddleware) Set(
	key string,
	value string,
	ttl time.Duration,
) (string, error) {
	l.logger.Printf("SET key: %s, value: %s, ttl: %s", key, value, ttl)
	return l.inner.Set(key, value, ttl)
}

// Delete логирует удаление ключа.
func (l *LoggerMiddleware) Delete(key string) (string, error) {
	l.logger.Printf("DELETE key: %s", key)
	return l.inner.Delete(key)
}

// Len логирует текущее число ключей.
func (l *LoggerMiddleware) Len() int {
	got := l.inner.Len()
	l.logger.Printf("LEN: %d", got)
	return got
}

// Keys логирует список ключей.
func (l *LoggerMiddleware) Keys() []string {
	got := l.inner.Keys()
	l.logger.Printf("KEYS: %v", got)
	return got
}

// Clear логирует полную очистку хранилища.
func (l *LoggerMiddleware) Clear() {
	l.logger.Printf("CLEAR")
	l.inner.Clear()
}

// Rename логирует переименование ключа.
func (l *LoggerMiddleware) Rename(oldKey string, newKey string) (string, error) {
	l.logger.Printf("RENAME key: %s to %s", oldKey, newKey)
	return l.inner.Rename(oldKey, newKey)
}

// Incr логирует инкремент и ошибку, если значение не целое.
func (l *LoggerMiddleware) Incr(key string) (int, error) {
	got, err := l.inner.Incr(key)
	if err != nil {
		l.logger.Printf("error incrementing key: %s, %v", key, err)
		return 0, err
	}
	l.logger.Printf("incremented key: %s to %d", key, got)
	return got, nil

}

// Decr логирует декремент и ошибку, если значение не целое.
func (l *LoggerMiddleware) Decr(key string) (int, error) {
	got, err := l.inner.Decr(key)
	if err != nil {
		l.logger.Printf("error decrementing key: %s, %v", key, err)
		return 0, err
	}
	l.logger.Printf("decremented key: %s to %d", key, got)
	return got, nil
}

// Exists логирует проверку наличия ключа.
func (l *LoggerMiddleware) Exists(key string) bool {
	got := l.inner.Exists(key)
	l.logger.Printf("EXISTS key: %s, %t", key, got)
	return got
}
