package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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
