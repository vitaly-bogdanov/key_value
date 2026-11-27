package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	values_repository "github.com/vitaly-bogdanov/key_value/internal/features/values/repository/storage"
	values_service "github.com/vitaly-bogdanov/key_value/internal/features/values/service"
	values_transport "github.com/vitaly-bogdanov/key_value/internal/features/values/transport/http"
	"github.com/vitaly-bogdanov/key_value/internal/journal"
	"github.com/vitaly-bogdanov/key_value/internal/logger"
	"github.com/vitaly-bogdanov/key_value/internal/metrics"
	"github.com/vitaly-bogdanov/key_value/internal/protocol"
	"github.com/vitaly-bogdanov/key_value/internal/server"
	"github.com/vitaly-bogdanov/key_value/internal/storage"
)

type app struct {
	base    string
	dir     string
	store   *storage.Store
	journal *journal.Journal
	http    *httptest.Server
	stopped bool
}

// newApp поднимает httptest-сервер со store, journal и HTTP API для интеграционных тестов.
func newApp(t *testing.T, maxSize int, dir string) *app {
	t.Helper()

	if dir == "" {
		dir = t.TempDir()
	}
	t.Setenv("STORAGE_FILE_PATH", filepath.Join(dir, "storage.json"))
	t.Setenv("STORAGE_SNAPSHOT_INTERVAL", "1h")
	t.Setenv("JOURNAL_FILE_PATH", filepath.Join(dir, "journal.json"))

	kv := storage.NewStore(maxSize)
	commandLog := journal.NewJournal()
	store := metrics.NewMetricsMiddleware(logger.NewLoggerMiddleware(kv))
	proto := protocol.NewProtocol(store)
	if err := restoreFromJournal(proto, commandLog); err != nil {
		t.Fatalf("journal restore: %v", err)
	}

	valuesRepository := values_repository.NewValuesRepository(proto, commandLog)
	handler := values_transport.NewValuesHttpHandler(values_service.NewValuesService(valuesRepository))
	httpServer := server.NewServer()
	httpServer.RegisterRoutes(handler.Router())
	httpTest := httptest.NewServer(httpServer.Handler())

	application := &app{
		base:    httpTest.URL,
		dir:     dir,
		store:   kv,
		journal: commandLog,
		http:    httpTest,
	}
	t.Cleanup(func() { application.stop(t) })
	return application
}

// restoreFromJournal проигрывает WAL поверх снимка и очищает журнал.
func restoreFromJournal(proto *protocol.Protocol, commandLog *journal.Journal) error {
	cmds, err := commandLog.Load()
	if err != nil {
		return err
	}
	if len(cmds) == 0 {
		return nil
	}

	restored := make([]protocol.Command, 0, len(cmds))
	for _, cmd := range cmds {
		restored = append(restored, protocol.Command{
			Op:    protocol.Operation(cmd.Op),
			Key:   cmd.Key,
			Value: cmd.Value,
			TTL:   cmd.TTL,
		})
	}
	proto.RestoreOnBoot(restored)
	return commandLog.Truncate()
}

// stop закрывает HTTP-сервер, store и journal; повторный вызов безопасен.
func (a *app) stop(t *testing.T) {
	t.Helper()
	if a.stopped {
		return
	}
	a.stopped = true

	a.http.Close()
	if err := a.store.Close(); err != nil {
		t.Errorf("store close: %v", err)
	} else if err := a.journal.Truncate(); err != nil {
		t.Errorf("journal truncate: %v", err)
	}
	if err := a.journal.Close(); err != nil {
		t.Errorf("journal close: %v", err)
	}
}

type responseBody struct {
	Key   string `json:"key"`
	Value any    `json:"value"`
}

// post шлёт команду на /values и возвращает статус, разобранное тело и сырой ответ.
func (a *app) post(t *testing.T, op protocol.Operation, key, value string, ttl int) (int, responseBody, string) {
	t.Helper()

	payload, err := json.Marshal(map[string]any{
		"op":    op,
		"key":   key,
		"value": value,
		"ttl":   ttl,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.base+"/values", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s: %v", op, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read: %v", err)
	}

	var decoded responseBody
	if resp.StatusCode == http.StatusOK {
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("decode %s: %v body %s", op, err, raw)
		}
	}
	return resp.StatusCode, decoded, string(raw)
}

func TestValuesCommands(t *testing.T) {
	application := newApp(t, 1000, "")

	status, body, raw := application.post(t, protocol.Set, "user", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("SET %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Get, "user", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("GET %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Exists, "user", "1", 60)
	if status != http.StatusOK || body.Value != true {
		t.Fatalf("EXISTS %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Incr, "user", "1", 60)
	if status != http.StatusOK || body.Value != float64(2) {
		t.Fatalf("INCR %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Decr, "user", "1", 60)
	if status != http.StatusOK || body.Value != float64(1) {
		t.Fatalf("DECR %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Keys, "user", "1", 60)
	keys, _ := body.Value.([]any)
	if status != http.StatusOK || len(keys) != 1 || keys[0] != "user" {
		t.Fatalf("KEYS %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Rename, "user", "account", 60)
	if status != http.StatusOK || body.Key != "user" || body.Value != "1" {
		t.Fatalf("RENAME %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Get, "account", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("GET renamed %d %s", status, raw)
	}

	status, _, raw = application.post(t, protocol.Get, "user", "1", 60)
	if status != http.StatusNotFound {
		t.Fatalf("GET old key %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Delete, "account", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("DELETE %d %s", status, raw)
	}

	status, body, raw = application.post(t, protocol.Exists, "account", "1", 60)
	if status != http.StatusOK || body.Value != false {
		t.Fatalf("EXISTS after delete %d %s", status, raw)
	}

	cmds, err := application.journal.Load()
	if err != nil {
		t.Fatalf("journal: %v", err)
	}
	got := make([]string, 0, len(cmds))
	for _, cmd := range cmds {
		got = append(got, cmd.Op)
		if cmd.TTL != 60*time.Second {
			t.Fatalf("journal ttl: %+v", cmd)
		}
	}
	want := []string{"SET", "INCR", "DECR", "RENAME", "DELETE"}
	if len(got) != len(want) {
		t.Fatalf("journal ops %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("journal ops %v", got)
		}
	}
}

func TestValuesRejectsBadRequest(t *testing.T) {
	application := newApp(t, 1000, "")

	status, _, raw := application.post(t, protocol.Clear, "user", "1", 60)
	if status != http.StatusBadRequest {
		t.Fatalf("CLEAR %d %s", status, raw)
	}

	status, _, raw = application.post(t, "NOPE", "user", "1", 60)
	if status != http.StatusBadRequest {
		t.Fatalf("unknown op %d %s", status, raw)
	}

	status, _, raw = application.post(t, protocol.Set, "user", "1", 0)
	if status != http.StatusBadRequest {
		t.Fatalf("ttl %d %s", status, raw)
	}
}

func TestValuesStoreErrorKeepsJournal(t *testing.T) {
	application := newApp(t, 1000, "")

	status, _, raw := application.post(t, protocol.Set, "n", "x", 60)
	if status != http.StatusOK {
		t.Fatalf("SET %d %s", status, raw)
	}

	status, _, raw = application.post(t, protocol.Incr, "n", "x", 60)
	if status != http.StatusBadRequest {
		t.Fatalf("INCR %d %s", status, raw)
	}

	cmds, err := application.journal.Load()
	if err != nil {
		t.Fatalf("journal: %v", err)
	}
	if len(cmds) != 2 || cmds[0].Op != "SET" || cmds[1].Op != "INCR" {
		t.Fatalf("journal ops %+v", cmds)
	}
}

func TestValuesSurvivesRestart(t *testing.T) {
	dir := t.TempDir()
	application := newApp(t, 1000, dir)

	status, _, raw := application.post(t, protocol.Set, "user", "1", 60)
	if status != http.StatusOK {
		t.Fatalf("SET %d %s", status, raw)
	}
	application.stop(t)

	again := newApp(t, 1000, dir)
	status, body, raw := again.post(t, protocol.Get, "user", "1", 60)
	if status != http.StatusOK || body.Value != "1" {
		t.Fatalf("GET after restart %d %s", status, raw)
	}
}

func TestValuesSurvivesJournalReplay(t *testing.T) {
	dir := t.TempDir()
	application := newApp(t, 1000, dir)

	status, _, raw := application.post(t, protocol.Set, "user", "42", 60)
	if status != http.StatusOK {
		t.Fatalf("SET %d %s", status, raw)
	}

	journalPath := filepath.Join(dir, "journal.json")
	journalBytes, err := os.ReadFile(journalPath)
	if err != nil {
		t.Fatalf("read journal: %v", err)
	}
	application.stop(t)

	// Краш без снимка: оставляем только WAL.
	if err := os.Remove(filepath.Join(dir, "storage.json")); err != nil && !os.IsNotExist(err) {
		t.Fatalf("remove snapshot: %v", err)
	}
	if err := os.WriteFile(journalPath, journalBytes, 0o644); err != nil {
		t.Fatalf("restore journal file: %v", err)
	}

	again := newApp(t, 1000, dir)
	status, body, raw := again.post(t, protocol.Get, "user", "42", 60)
	if status != http.StatusOK || body.Value != "42" {
		t.Fatalf("GET after journal replay %d %s", status, raw)
	}
}

func TestValuesEvictsLeastRecentlyUsed(t *testing.T) {
	application := newApp(t, 2, "")

	for _, key := range []string{"a", "b"} {
		status, _, raw := application.post(t, protocol.Set, key, key, 60)
		if status != http.StatusOK {
			t.Fatalf("SET %s %d %s", key, status, raw)
		}
	}
	status, _, raw := application.post(t, protocol.Get, "a", "a", 60)
	if status != http.StatusOK {
		t.Fatalf("GET a %d %s", status, raw)
	}
	status, _, raw = application.post(t, protocol.Set, "c", "c", 60)
	if status != http.StatusOK {
		t.Fatalf("SET c %d %s", status, raw)
	}

	status, _, raw = application.post(t, protocol.Get, "b", "b", 60)
	if status != http.StatusNotFound {
		t.Fatalf("GET b %d %s", status, raw)
	}
	status, body, raw := application.post(t, protocol.Get, "a", "a", 60)
	if status != http.StatusOK || body.Value != "a" {
		t.Fatalf("GET a %d %s", status, raw)
	}
	status, body, raw = application.post(t, protocol.Get, "c", "c", 60)
	if status != http.StatusOK || body.Value != "c" {
		t.Fatalf("GET c %d %s", status, raw)
	}
}
