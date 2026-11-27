package metrics

import (
	"fmt"
	"sync"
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

type MetricsMiddleware struct {
	inner Storer
	mu    sync.Mutex

	setCalls        int
	setMisses       int
	totalSetLatency time.Duration

	getCalls        int
	getMisses       int
	totalGetLatency time.Duration

	deleteCalls        int
	deleteMisses       int
	totalDeleteLatency time.Duration

	lenCalls        int
	totalLenLatency time.Duration

	keysCalls        int
	totalKeysLatency time.Duration

	clearCalls        int
	totalClearLatency time.Duration

	renameCalls        int
	renameMisses       int
	totalRenameLatency time.Duration

	existsCalls        int
	existsMisses       int
	totalExistsLatency time.Duration

	incrCalls        int
	incrMisses       int
	totalIncrLatency time.Duration

	decrCalls        int
	decrMisses       int
	totalDecrLatency time.Duration
}

// NewMetricsMiddleware оборачивает store и считает вызовы, промахи и латентность.
func NewMetricsMiddleware(inner Storer) Storer {
	return &MetricsMiddleware{inner: inner}
}

// Get учитывает вызов, ошибку как miss и длительность чтения.
func (m *MetricsMiddleware) Get(key string) (string, error) {
	start := time.Now()

	value, err := m.inner.Get(key)

	m.mu.Lock()
	defer m.mu.Unlock()

	if err != nil {
		m.getMisses++
	}

	m.getCalls++
	m.totalGetLatency += time.Since(start)

	return value, err
}

// Set учитывает вызов, ошибку как miss и длительность записи.
func (m *MetricsMiddleware) Set(key string, value string, ttl time.Duration) (string, error) {
	start := time.Now()

	value, err := m.inner.Set(key, value, ttl)

	m.mu.Lock()
	defer m.mu.Unlock()

	if err != nil {
		m.setMisses++
	}

	m.setCalls++
	m.totalSetLatency += time.Since(start)

	return value, err
}

// Delete учитывает вызов, ошибку как miss и длительность удаления.
func (m *MetricsMiddleware) Delete(key string) (string, error) {
	start := time.Now()

	value, err := m.inner.Delete(key)

	m.mu.Lock()
	defer m.mu.Unlock()

	if err != nil {
		m.deleteMisses++
	}

	m.deleteCalls++
	m.totalDeleteLatency += time.Since(start)

	return value, err
}

// Len учитывает вызов и длительность подсчёта ключей.
func (m *MetricsMiddleware) Len() int {
	start := time.Now()

	length := m.inner.Len()

	m.mu.Lock()
	defer m.mu.Unlock()

	m.lenCalls++
	m.totalLenLatency += time.Since(start)

	return length
}

// Keys учитывает вызов и длительность получения списка ключей.
func (m *MetricsMiddleware) Keys() []string {
	start := time.Now()

	keys := m.inner.Keys()

	m.mu.Lock()
	defer m.mu.Unlock()

	m.keysCalls++
	m.totalKeysLatency += time.Since(start)

	return keys
}

// Clear учитывает вызов и длительность очистки.
func (m *MetricsMiddleware) Clear() {
	start := time.Now()

	m.inner.Clear()

	m.mu.Lock()
	defer m.mu.Unlock()

	m.clearCalls++
	m.totalClearLatency += time.Since(start)
}

// Rename учитывает вызов, ошибку как miss и длительность переименования.
func (m *MetricsMiddleware) Rename(oldKey string, newKey string) (string, error) {
	start := time.Now()

	value, err := m.inner.Rename(oldKey, newKey)

	m.mu.Lock()
	defer m.mu.Unlock()

	if err != nil {
		m.renameMisses++
	}

	m.renameCalls++
	m.totalRenameLatency += time.Since(start)

	return value, err
}

// Incr учитывает вызов, ошибку как miss и длительность инкремента.
func (m *MetricsMiddleware) Incr(key string) (int, error) {
	start := time.Now()

	value, err := m.inner.Incr(key)

	m.mu.Lock()
	defer m.mu.Unlock()

	if err != nil {
		m.incrMisses++
	}

	m.incrCalls++
	m.totalIncrLatency += time.Since(start)

	return value, err
}

// Decr учитывает вызов, ошибку как miss и длительность декремента.
func (m *MetricsMiddleware) Decr(key string) (int, error) {
	start := time.Now()

	value, err := m.inner.Decr(key)

	m.mu.Lock()
	defer m.mu.Unlock()

	if err != nil {
		m.decrMisses++
	}

	m.decrCalls++
	m.totalDecrLatency += time.Since(start)

	return value, err
}

// Exists учитывает вызов; отсутствие ключа считается miss.
func (m *MetricsMiddleware) Exists(key string) bool {
	start := time.Now()

	exists := m.inner.Exists(key)

	m.mu.Lock()
	defer m.mu.Unlock()

	if !exists {
		m.existsMisses++
	}

	m.existsCalls++
	m.totalExistsLatency += time.Since(start)

	return exists
}

// Reports возвращает сводку счётчиков и средних латентностей по операциям.
func (m *MetricsMiddleware) Reports() string {
	m.mu.Lock()
	defer m.mu.Unlock()

	var avgGetLatency time.Duration
	if m.getCalls > 0 {
		avgGetLatency = m.totalGetLatency / time.Duration(m.getCalls)
	}

	var avgSetLatency time.Duration
	if m.setCalls > 0 {
		avgSetLatency = m.totalSetLatency / time.Duration(m.setCalls)
	}

	var avgDeleteLatency time.Duration
	if m.deleteCalls > 0 {
		avgDeleteLatency = m.totalDeleteLatency / time.Duration(m.deleteCalls)
	}

	var avgLenLatency time.Duration
	if m.lenCalls > 0 {
		avgLenLatency = m.totalLenLatency / time.Duration(m.lenCalls)
	}

	var avgKeysLatency time.Duration
	if m.keysCalls > 0 {
		avgKeysLatency = m.totalKeysLatency / time.Duration(m.keysCalls)
	}

	var avgClearLatency time.Duration
	if m.clearCalls > 0 {
		avgClearLatency = m.totalClearLatency / time.Duration(m.clearCalls)
	}

	var avgRenameLatency time.Duration
	if m.renameCalls > 0 {
		avgRenameLatency = m.totalRenameLatency / time.Duration(m.renameCalls)
	}

	var avgIncrLatency time.Duration
	if m.incrCalls > 0 {
		avgIncrLatency = m.totalIncrLatency / time.Duration(m.incrCalls)
	}

	var avgDecrLatency time.Duration
	if m.decrCalls > 0 {
		avgDecrLatency = m.totalDecrLatency / time.Duration(m.decrCalls)
	}

	var avgExistsLatency time.Duration
	if m.existsCalls > 0 {
		avgExistsLatency = m.totalExistsLatency / time.Duration(m.existsCalls)
	}

	return fmt.Sprintf("Get: %d, GetMisses: %d, TotalGetLatency: %s, AvgGetLatency: %s, Set: %d, SetMisses: %d, TotalSetLatency: %s, AvgSetLatency: %s, Delete: %d, DeleteMisses: %d, TotalDeleteLatency: %s, AvgDeleteLatency: %s, Len: %d, TotalLenLatency: %s, AvgLenLatency: %s, Keys: %d, TotalKeysLatency: %s, AvgKeysLatency: %s, Clear: %d, TotalClearLatency: %s, AvgClearLatency: %s, Rename: %d, RenameMisses: %d, TotalRenameLatency: %s, AvgRenameLatency: %s, Incr: %d, IncrMisses: %d, TotalIncrLatency: %s, AvgIncrLatency: %s, Decr: %d, DecrMisses: %d, TotalDecrLatency: %s, AvgDecrLatency: %s, Exists: %d, ExistsMisses: %d, TotalExistsLatency: %s, AvgExistsLatency: %s",
		m.getCalls, m.getMisses, m.totalGetLatency, avgGetLatency,
		m.setCalls, m.setMisses, m.totalSetLatency, avgSetLatency,
		m.deleteCalls, m.deleteMisses, m.totalDeleteLatency, avgDeleteLatency,
		m.lenCalls, m.totalLenLatency, avgLenLatency,
		m.keysCalls, m.totalKeysLatency, avgKeysLatency,
		m.clearCalls, m.totalClearLatency, avgClearLatency,
		m.renameCalls, m.renameMisses, m.totalRenameLatency, avgRenameLatency,
		m.incrCalls, m.incrMisses, m.totalIncrLatency, avgIncrLatency,
		m.decrCalls, m.decrMisses, m.totalDecrLatency, avgDecrLatency,
		m.existsCalls, m.existsMisses, m.totalExistsLatency, avgExistsLatency)
}
