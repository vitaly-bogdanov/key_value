package tests

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	values_repository "github.com/vitaly-bogdanov/key_value/internal/features/values/repository/storage"
	values_service "github.com/vitaly-bogdanov/key_value/internal/features/values/service"
	values_tcp "github.com/vitaly-bogdanov/key_value/internal/features/values/transport/tcp"
	"github.com/vitaly-bogdanov/key_value/internal/journal"
	"github.com/vitaly-bogdanov/key_value/internal/logger"
	"github.com/vitaly-bogdanov/key_value/internal/metrics"
	"github.com/vitaly-bogdanov/key_value/internal/protocol"
	"github.com/vitaly-bogdanov/key_value/internal/pubsub"
	"github.com/vitaly-bogdanov/key_value/internal/server"
	"github.com/vitaly-bogdanov/key_value/internal/storage"
)

type app struct {
	addr    string
	dir     string
	store   *storage.Store
	journal *journal.Journal
	cancel  context.CancelFunc
	done    <-chan error
	stopped bool
}

// newApp поднимает TCP-сервер со store, journal и текстовым протоколом.
func newApp(t *testing.T, maxSize int, dir string) *app {
	t.Helper()

	if dir == "" {
		dir = t.TempDir()
	}
	t.Setenv("STORAGE_FILE_PATH", filepath.Join(dir, "storage.json"))
	t.Setenv("STORAGE_SNAPSHOT_INTERVAL", "1h")
	t.Setenv("JOURNAL_FILE_PATH", filepath.Join(dir, "journal.json"))

	kv := storage.NewStore(maxSize)
	hub := pubsub.New()
	kv.Observe(hub.Publish)
	commandLog := journal.NewJournal()
	store := metrics.NewMetricsMiddleware(logger.NewLoggerMiddleware(kv))
	proto := protocol.NewProtocol(store)
	if err := restoreFromJournal(proto, commandLog); err != nil {
		t.Fatalf("journal restore: %v", err)
	}

	valuesRepository := values_repository.NewValuesRepository(proto, commandLog, hub)
	session := values_tcp.NewSession(values_service.NewValuesService(valuesRepository), hub)
	tcpServer := server.NewServer(session.Reply, server.Config{
		Host:            "127.0.0.1",
		Port:            "0",
		ShutdownTimeout: time.Second,
	})

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- tcpServer.Run(ctx) }()

	addr := tcpServer.Addr()
	if addr == "" {
		t.Fatalf("listen: %v", <-errCh)
	}

	application := &app{
		addr:    addr,
		dir:     dir,
		store:   kv,
		journal: commandLog,
		cancel:  cancel,
		done:    errCh,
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

// stop закрывает TCP-сервер, store и journal; повторный вызов безопасен.
func (a *app) stop(t *testing.T) {
	t.Helper()
	if a.stopped {
		return
	}
	a.stopped = true

	a.cancel()
	select {
	case <-a.done:
	case <-time.After(3 * time.Second):
		t.Errorf("server did not stop")
	}

	if err := a.store.Close(); err != nil {
		t.Errorf("store close: %v", err)
	} else if err := a.journal.Truncate(); err != nil {
		t.Errorf("journal truncate: %v", err)
	}
	if err := a.journal.Close(); err != nil {
		t.Errorf("journal close: %v", err)
	}
}

// command открывает соединение, шлёт одну строку и возвращает строку ответа.
func (a *app) command(t *testing.T, line string) string {
	t.Helper()

	conn, err := net.DialTimeout("tcp", a.addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(2 * time.Second))

	if _, err := fmt.Fprintf(conn, "%s\n", line); err != nil {
		t.Fatalf("write %s: %v", line, err)
	}
	reply, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatalf("read %s: %v", line, err)
	}
	return strings.TrimRight(reply, "\r\n")
}

type lineClient struct {
	conn net.Conn
	r    *bufio.Reader
}

// dial держит соединение открытым, чтобы читать ответы и сообщения подписки.
func (a *app) dial(t *testing.T) *lineClient {
	t.Helper()

	conn, err := net.DialTimeout("tcp", a.addr, 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return &lineClient{conn: conn, r: bufio.NewReader(conn)}
}

func (c *lineClient) request(t *testing.T, line string) string {
	t.Helper()
	_ = c.conn.SetDeadline(time.Now().Add(2 * time.Second))
	if _, err := fmt.Fprintf(c.conn, "%s\n", line); err != nil {
		t.Fatalf("write %s: %v", line, err)
	}
	return c.read(t)
}

func (c *lineClient) read(t *testing.T) string {
	t.Helper()
	_ = c.conn.SetDeadline(time.Now().Add(2 * time.Second))
	reply, err := c.r.ReadString('\n')
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return strings.TrimRight(reply, "\r\n")
}
