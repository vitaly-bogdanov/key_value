package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
)

func TestRunSetGetKeys(t *testing.T) {
	var got request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/values" {
			t.Errorf("path %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		switch got.Op {
		case protocol.Set:
			io.WriteString(w, `{"key":"user","value":"1"}`)
		case protocol.Get:
			io.WriteString(w, `{"key":"user","value":"1"}`)
		case protocol.Incr:
			io.WriteString(w, `{"key":"user","value":2}`)
		case protocol.Keys:
			io.WriteString(w, `{"key":"-","value":["account","user"]}`)
		case protocol.Exists:
			io.WriteString(w, `{"key":"user","value":true}`)
		default:
			http.Error(w, "unexpected", http.StatusBadRequest)
		}
	}))
	t.Cleanup(server.Close)

	var out bytes.Buffer
	if err := run([]string{"-addr", server.URL, "set", "-ttl", "30", "user", "1"}, &out); err != nil {
		t.Fatalf("set: %v", err)
	}
	if got.Op != protocol.Set || got.Key != "user" || got.Value != "1" || got.TTL != 30 {
		t.Fatalf("set request: %+v", got)
	}
	if out.String() != "1\n" {
		t.Fatalf("set output %q", out.String())
	}

	out.Reset()
	if err := run([]string{"-addr", server.URL, "get", "user"}, &out); err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Op != protocol.Get || got.Key != "user" || got.TTL != 60 {
		t.Fatalf("get request: %+v", got)
	}
	if out.String() != "1\n" {
		t.Fatalf("get output %q", out.String())
	}

	out.Reset()
	if err := run([]string{"-addr", server.URL, "incr", "user"}, &out); err != nil {
		t.Fatalf("incr: %v", err)
	}
	if out.String() != "2\n" {
		t.Fatalf("incr output %q", out.String())
	}

	out.Reset()
	if err := run([]string{"-addr", server.URL, "exists", "user"}, &out); err != nil {
		t.Fatalf("exists: %v", err)
	}
	if out.String() != "true\n" {
		t.Fatalf("exists output %q", out.String())
	}

	out.Reset()
	if err := run([]string{"-addr", server.URL, "keys"}, &out); err != nil {
		t.Fatalf("keys: %v", err)
	}
	if got.Op != protocol.Keys {
		t.Fatalf("keys request: %+v", got)
	}
	if out.String() != "account\nuser\n" {
		t.Fatalf("keys output %q", out.String())
	}
}

func TestRunServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Key Not Found", http.StatusInternalServerError)
	}))
	t.Cleanup(server.Close)

	err := run([]string{"-addr", server.URL, "get", "missing"}, io.Discard)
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
