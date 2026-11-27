package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type HTTPServer struct {
	mux    *chi.Mux
	config *Config
}

// NewServer создаёт HTTP-сервер с роутером chi.
// Без аргументов конфиг читается из окружения; иначе используется переданный Config.
func NewServer(configs ...Config) *HTTPServer {
	var config Config
	if len(configs) > 0 {
		config = configs[0]
	} else {
		config = NewConfig()
	}

	return &HTTPServer{
		mux:    chi.NewRouter(),
		config: &config,
	}
}

// RegisterRoutes регистрирует маршруты вида "METHOD path" в mux.
func (s *HTTPServer) RegisterRoutes(routes []Route) {
	for _, route := range routes {
		pattern := fmt.Sprintf("%s %s", route.Method, route.Path)
		s.mux.Handle(pattern, route.Handler)
	}
}

// Handler возвращает корневой HTTP-обработчик сервера.
func (s *HTTPServer) Handler() http.Handler {
	return s.mux
}

// Run слушает Host:Port до отмены ctx, затем корректно завершает ListenAndServe.
func (s *HTTPServer) Run(ctx context.Context) error {
	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", s.config.Host, s.config.Port),
		Handler: s.mux,
	}

	ch := make(chan error, 1)

	go func() {
		defer close(ch)

		err := server.ListenAndServe()

		if !errors.Is(err, http.ErrServerClosed) {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("failed to start HTTP server: %w", err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), s.config.ShutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("failed to shutdown HTTP server: %w", err)
		}
	}

	return nil
}
