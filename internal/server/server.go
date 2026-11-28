package server

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/vitaly-bogdanov/key_value/internal/pubsub"
)

// LineHandler обрабатывает одну строку команды и возвращает строку ответа без \n.
type LineHandler func(ctx context.Context, line string) string

type Server struct {
	handler LineHandler
	config  Config

	mu    sync.Mutex
	addr  string
	ready chan struct{}
}

// NewServer создаёт TCP-сервер.
// Без конфигурации она читается из окружения; иначе используется переданный Config.
func NewServer(handler LineHandler, configs ...Config) *Server {
	if handler == nil {
		panic("tcp server: nil handler")
	}

	var config Config
	if len(configs) > 0 {
		config = configs[0]
	} else {
		config = NewConfig()
	}
	if config.ShutdownTimeout <= 0 {
		config.ShutdownTimeout = 10 * time.Second
	}

	return &Server{
		handler: handler,
		config:  config,
		ready:   make(chan struct{}),
	}
}

// Addr блокируется, пока Run не забиндит порт, и возвращает адрес слушателя.
// Пустая строка означает, что Listen завершился ошибкой.
func (s *Server) Addr() string {
	<-s.ready
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.addr
}

// Run слушает Host:Port до отмены ctx. Каждое соединение читает своя горутина.
func (s *Server) Run(ctx context.Context) error {
	ln, err := net.Listen("tcp", net.JoinHostPort(s.config.Host, s.config.Port))
	if err != nil {
		close(s.ready)
		return fmt.Errorf("failed to start TCP server: %w", err)
	}

	s.mu.Lock()
	s.addr = ln.Addr().String()
	s.mu.Unlock()
	close(s.ready)

	return s.serve(ctx, ln)
}

func (s *Server) serve(ctx context.Context, ln net.Listener) error {
	connCtx, cancelConns := context.WithCancel(context.Background())
	defer cancelConns()

	var wg sync.WaitGroup
	acceptDone := make(chan struct{})
	go func() {
		defer close(acceptDone)
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				s.serveConn(connCtx, conn)
			}()
		}
	}()

	select {
	case <-ctx.Done():
	case <-acceptDone:
	}

	_ = ln.Close()
	cancelConns()

	stopped := make(chan struct{})
	go func() {
		wg.Wait()
		close(stopped)
	}()

	select {
	case <-stopped:
	case <-time.After(s.config.ShutdownTimeout):
	}

	if ctx.Err() != nil {
		return nil
	}
	return fmt.Errorf("tcp accept stopped")
}

func (s *Server) serveConn(parent context.Context, conn net.Conn) {
	defer conn.Close()

	box := newMailbox(32)
	defer box.Close()
	slot := pubsub.NewSlot(box.Send)
	defer slot.Close()
	ctx := pubsub.WithSlot(parent, slot)

	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = conn.Close()
		case <-done:
		}
	}()

	go func() {
		for {
			select {
			case <-box.Done():
				return
			case line := <-box.Lines():
				if _, err := fmt.Fprintf(conn, "%s\n", line); err != nil {
					_ = conn.Close()
					return
				}
			}
		}
	}()

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		box.Hold()
		reply := s.handler(ctx, strings.TrimRight(line, "\r\n"))
		box.Reply(reply)
		box.Release()
	}
}
