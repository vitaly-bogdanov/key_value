package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
)

func TestRunSetGetKeys(t *testing.T) {
	addr, got := fakeServer(t, func(line string) string {
		switch line {
		case "SET user 1 30":
			return "OK 1"
		case "GET user":
			return "OK 1"
		case "INCR user":
			return "OK 2"
		case "EXISTS user":
			return "OK true"
		case "KEYS":
			return "OK account user"
		default:
			return "ERR unexpected " + line
		}
	})

	var out bytes.Buffer
	if err := run([]string{"-addr", addr, "set", "-ttl", "30", "user", "1"}, &out); err != nil {
		t.Fatalf("set: %v", err)
	}
	if last := <-got; last != "SET user 1 30" {
		t.Fatalf("set line %s", last)
	}
	if out.String() != "1\n" {
		t.Fatalf("set output %q", out.String())
	}

	out.Reset()
	if err := run([]string{"-addr", addr, "get", "user"}, &out); err != nil {
		t.Fatalf("get: %v", err)
	}
	if last := <-got; last != "GET user" {
		t.Fatalf("get line %s", last)
	}
	if out.String() != "1\n" {
		t.Fatalf("get output %q", out.String())
	}

	out.Reset()
	if err := run([]string{"-addr", addr, "incr", "user"}, &out); err != nil {
		t.Fatalf("incr: %v", err)
	}
	<-got
	if out.String() != "2\n" {
		t.Fatalf("incr output %q", out.String())
	}

	out.Reset()
	if err := run([]string{"-addr", addr, "exists", "user"}, &out); err != nil {
		t.Fatalf("exists: %v", err)
	}
	<-got
	if out.String() != "true\n" {
		t.Fatalf("exists output %q", out.String())
	}

	out.Reset()
	if err := run([]string{"-addr", addr, "keys"}, &out); err != nil {
		t.Fatalf("keys: %v", err)
	}
	if last := <-got; last != "KEYS" {
		t.Fatalf("keys line %s", last)
	}
	if out.String() != "account\nuser\n" {
		t.Fatalf("keys output %q", out.String())
	}
}

func TestRunServerError(t *testing.T) {
	addr, got := fakeServer(t, func(line string) string {
		return "ERR Key Not Found"
	})

	err := run([]string{"-addr", addr, "get", "missing"}, io.Discard)
	<-got
	if err == nil || !strings.Contains(err.Error(), "Key Not Found") {
		t.Fatalf("error %v", err)
	}
}

func TestRunUsage(t *testing.T) {
	err := run(nil, io.Discard)
	var usage usageError
	if !errors.As(err, &usage) {
		t.Fatalf("expected usage error, got %v", err)
	}

	err = run([]string{"set", "only-key"}, io.Discard)
	if !errors.As(err, &usage) {
		t.Fatalf("expected usage error, got %v", err)
	}
}

func TestRunSubscribePrintsFollowingLines(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		line, _ := bufio.NewReader(conn).ReadString('\n')
		if strings.TrimRight(line, "\r\n") != "SUBSCRIBE user" {
			fmt.Fprintf(conn, "ERR bad\n")
			return
		}
		fmt.Fprintf(conn, "OK\nMSG user SET 1\n")
	}()

	var out bytes.Buffer
	if err := run([]string{"-addr", ln.Addr().String(), "subscribe", "user"}, &out); err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	if out.String() != "OK\nMSG user SET 1\n" {
		t.Fatalf("output %q", out.String())
	}
}

func fakeServer(t *testing.T, reply func(line string) string) (string, <-chan string) {
	t.Helper()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	got := make(chan string, 8)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				line, err := bufio.NewReader(conn).ReadString('\n')
				if err != nil {
					return
				}
				line = strings.TrimRight(line, "\r\n")
				got <- line
				fmt.Fprintf(conn, "%s\n", reply(line))
			}()
		}
	}()
	return ln.Addr().String(), got
}
