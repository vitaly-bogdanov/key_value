package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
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

// main собирает хранилище, middleware, журнал и TCP-сервер, затем слушает до SIGINT/SIGTERM.
func main() {
	// Отсутствующий .env не ошибка — переменные могут быть заданы в окружении.
	_ = godotenv.Load()

	kv := storage.NewStore(1000)
	hub := pubsub.New()
	kv.Observe(hub.Publish)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store := metrics.NewMetricsMiddleware(
		logger.NewLoggerMiddleware(kv),
	)

	proto := protocol.NewProtocol(store)
	commandLog := journal.NewJournal()
	defer func() {
		if err := commandLog.Close(); err != nil {
			log.Printf("journal close: %v", err)
		}
	}()

	if err := restoreFromJournal(proto, commandLog); err != nil {
		log.Fatalf("journal restore: %v", err)
	}

	valuesRepository := values_repository.NewValuesRepository(proto, commandLog, hub)
	valuesService := values_service.NewValuesService(valuesRepository)
	session := values_tcp.NewSession(valuesService, hub)

	srv := server.NewServer(session.Reply)

	runErr := srv.Run(ctx)
	if err := kv.Close(); err != nil {
		log.Printf("storage snapshot: %v", err)
	} else if err := commandLog.Truncate(); err != nil {
		log.Printf("journal truncate: %v", err)
	}
	if runErr != nil {
		log.Fatal(runErr)
	}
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
