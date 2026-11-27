package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	values_repository "github.com/vitaly-bogdanov/key_value/internal/features/values/repository/storage"
	values_service "github.com/vitaly-bogdanov/key_value/internal/features/values/service"
	values_transport_http "github.com/vitaly-bogdanov/key_value/internal/features/values/transport/http"
	"github.com/vitaly-bogdanov/key_value/internal/journal"
	"github.com/vitaly-bogdanov/key_value/internal/logger"
	"github.com/vitaly-bogdanov/key_value/internal/metrics"
	"github.com/vitaly-bogdanov/key_value/internal/protocol"
	"github.com/vitaly-bogdanov/key_value/internal/server"
	"github.com/vitaly-bogdanov/key_value/internal/storage"
)

// main собирает хранилище, middleware, журнал и HTTP API, затем слушает до SIGINT/SIGTERM.
func main() {
	kv := storage.NewStore(1000)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	store := metrics.NewMetricsMiddleware(
		logger.NewLoggerMiddleware(kv),
	)

	protocol := protocol.NewProtocol(store)
	journal := journal.NewJournal()

	valuesRepository := values_repository.NewValuesRepository(protocol, journal)

	valuesService := values_service.NewValuesService(valuesRepository)

	valuesHttpHandler := values_transport_http.NewValuesHttpHandler(valuesService)

	server := server.NewServer()

	server.RegisterRoutes(valuesHttpHandler.Router())

	runErr := server.Run(ctx)
	if err := kv.Close(); err != nil {
		log.Printf("storage snapshot: %v", err)
	}
	if runErr != nil {
		log.Fatal(runErr)
	}
}
