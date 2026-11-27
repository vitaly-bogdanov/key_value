package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestRegisterRoutes(t *testing.T) {
	t.Run("PostReachesHandler", func(t *testing.T) {
		t.Parallel()

		called := false
		s := NewServer()
		s.RegisterRoutes([]Route{
			{
				Method: http.MethodPost,
				Path:   "/values",
				Handler: func(w http.ResponseWriter, r *http.Request) {
					called = true
					w.WriteHeader(http.StatusCreated)
				},
			},
		})

		req := httptest.NewRequest(http.MethodPost, "/values", nil)
		rec := httptest.NewRecorder()
		s.mux.ServeHTTP(rec, req)

		if !called {
			t.Errorf("expected handler to be called")
		}
		if rec.Code != http.StatusCreated {
			t.Errorf("expected status %d, got %d", http.StatusCreated, rec.Code)
		}
	})

	t.Run("WrongMethod", func(t *testing.T) {
		t.Parallel()

		s := NewServer()
		s.RegisterRoutes([]Route{
			{
				Method:  http.MethodPost,
				Path:    "/values",
				Handler: func(w http.ResponseWriter, r *http.Request) {},
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/values", nil)
		rec := httptest.NewRecorder()
		s.mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
		}
	})

	t.Run("UnknownPath", func(t *testing.T) {
		t.Parallel()

		s := NewServer(Config{})
		s.RegisterRoutes([]Route{
			{
				Method:  http.MethodPost,
				Path:    "/values",
				Handler: func(w http.ResponseWriter, r *http.Request) {},
			},
		})

		req := httptest.NewRequest(http.MethodGet, "/missing", nil)
		rec := httptest.NewRecorder()
		s.mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
		}
	})
}

func TestRun(t *testing.T) {
	t.Run("StopsWhenContextCanceled", func(t *testing.T) {
		t.Parallel()

		port := freePort(t)
		s := NewServer(Config{
			Host:            "127.0.0.1",
			Port:            port,
			ShutdownTimeout: time.Second,
		})

		ctx, cancel := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() {
			errCh <- s.Run(ctx)
		}()

		waitReady(t, "127.0.0.1:"+port)
		cancel()

		select {
		case err := <-errCh:
			if err != nil {
				t.Errorf("expected nil, got %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Errorf("expected Run to return")
		}
	})

	t.Run("InvalidPort", func(t *testing.T) {
		t.Parallel()

		s := NewServer(Config{
			Host:            "127.0.0.1",
			Port:            "99999",
			ShutdownTimeout: time.Second,
		})

		err := s.Run(context.Background())
		if err == nil {
			t.Errorf("expected start error")
		}
	})

	t.Run("ShutdownTimeout", func(t *testing.T) {
		t.Parallel()

		port := freePort(t)
		release := make(chan struct{})
		started := make(chan struct{})
		t.Cleanup(func() {
			select {
			case <-release:
			default:
				close(release)
			}
		})

		s := NewServer(Config{
			Host:            "127.0.0.1",
			Port:            port,
			ShutdownTimeout: 20 * time.Millisecond,
		})
		s.RegisterRoutes([]Route{
			{
				Method: http.MethodGet,
				Path:   "/hold",
				Handler: func(w http.ResponseWriter, r *http.Request) {
					close(started)
					<-release
				},
			},
		})

		ctx, cancel := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() {
			errCh <- s.Run(ctx)
		}()

		waitReady(t, "127.0.0.1:"+port)
		go http.Get("http://127.0.0.1:" + port + "/hold")

		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatalf("handler did not start")
		}

		cancel()

		select {
		case err := <-errCh:
			if err == nil {
				t.Errorf("expected shutdown error")
			}
		case <-time.After(2 * time.Second):
			t.Errorf("expected Run to return")
		}
	})
}

// freePort занимает свободный TCP-порт на 127.0.0.1 и возвращает его номер.
func freePort(t *testing.T) string {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	ln.Close()
	return port
}

// waitReady ждёт, пока addr начнёт принимать TCP-соединения, иначе падает тест.
func waitReady(t *testing.T, addr string) {
	t.Helper()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.DialTimeout("tcp", addr, 50*time.Millisecond)
		if err == nil {
			conn.Close()
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("server did not start on %s", addr)
}
