package server

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestServerRepliesAndKeepsConnection(t *testing.T) {
	t.Parallel()

	srv := NewServer(func(ctx context.Context, line string) string {
		return "OK " + line
	}, Config{Host: "127.0.0.1", Port: "0", ShutdownTimeout: time.Second})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Run(ctx) }()

	addr := srv.Addr()
	if addr == "" {
		t.Fatalf("listen: %v", <-errCh)
	}

	conn, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for _, line := range []string{"SET user 1 60", "GET user"} {
		if _, err := fmt.Fprintf(conn, "%s\n", line); err != nil {
			t.Fatalf("write: %v", err)
		}
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		reply, err := reader.ReadString('\n')
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		if strings.TrimRight(reply, "\r\n") != "OK "+line {
			t.Fatalf("reply %q", reply)
		}
	}
}

func TestServerServesTwoClients(t *testing.T) {
	t.Parallel()

	srv := NewServer(func(ctx context.Context, line string) string {
		return "OK " + line
	}, Config{Host: "127.0.0.1", Port: "0", ShutdownTimeout: time.Second})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = srv.Run(ctx) }()

	addr := srv.Addr()
	if addr == "" {
		t.Fatal("listen failed")
	}

	reply := func(line string) (string, error) {
		conn, err := net.Dial("tcp", addr)
		if err != nil {
			return "", err
		}
		defer conn.Close()
		if _, err := fmt.Fprintf(conn, "%s\n", line); err != nil {
			return "", err
		}
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		got, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			return "", err
		}
		return strings.TrimRight(got, "\r\n"), nil
	}

	type result struct {
		line string
		err  error
	}
	done := make(chan result, 2)
	for _, line := range []string{"a", "b"} {
		go func() {
			got, err := reply(line)
			done <- result{line: got, err: err}
		}()
	}

	got := map[string]bool{}
	for range 2 {
		res := <-done
		if res.err != nil {
			t.Fatalf("client: %v", res.err)
		}
		got[res.line] = true
	}
	if !got["OK a"] || !got["OK b"] {
		t.Fatalf("replies %v", got)
	}
}
