package values_transport

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vitaly-bogdanov/key_value/internal/protocol"
	"github.com/vitaly-bogdanov/key_value/internal/storage"
)

type stubValuesService struct {
	value any
	err   error

	called bool
	ctx    context.Context
	op     protocol.Operation
	key    string
	val    string
	ttl    int
}

// CreateValue запоминает аргументы вызова и возвращает настроенные value/err.
func (s *stubValuesService) CreateValue(
	ctx context.Context,
	op protocol.Operation,
	key string,
	value string,
	ttl int,
) (any, error) {
	s.called = true
	s.ctx = ctx
	s.op = op
	s.key = key
	s.val = value
	s.ttl = ttl
	return s.value, s.err
}

// postValue собирает POST /values с JSON-телом для хендлера CreateValue.
func postValue(body string) (*httptest.ResponseRecorder, *http.Request) {
	req := httptest.NewRequest(http.MethodPost, "/values", strings.NewReader(body))
	return httptest.NewRecorder(), req
}

func TestCreateValue(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{value: "1"}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{"op":"SET","key":"a","value":"1","ttl":60}`)
		ctx := context.WithValue(req.Context(), struct{}{}, "req")
		req = req.WithContext(ctx)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if !bytes.Contains(rec.Body.Bytes(), []byte(`"key":"a"`)) || !bytes.Contains(rec.Body.Bytes(), []byte(`"value":"1"`)) {
			t.Fatalf("expected key and value in body, got %s", rec.Body.String())
		}
		if !svc.called || svc.op != protocol.Set || svc.key != "a" || svc.val != "1" || svc.ttl != 60 {
			t.Fatalf("service got op=%s key=%s value=%s ttl=%d called=%v", svc.op, svc.key, svc.val, svc.ttl, svc.called)
		}
		if svc.ctx != ctx {
			t.Fatal("expected request context to reach the service")
		}
	})

	t.Run("NumberStaysNumber", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{value: 3}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{"op":"INCR","key":"a","value":"1","ttl":60}`)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if !bytes.Contains(rec.Body.Bytes(), []byte(`"value":3`)) {
			t.Fatalf("expected numeric value, got %s", rec.Body.String())
		}
	})

	t.Run("InvalidJSON", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{`)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), "invalid request") {
			t.Fatalf("expected invalid request, got %s", rec.Body.String())
		}
		if svc.called {
			t.Fatal("service was called")
		}
	})

	t.Run("UnknownOperation", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{"op":"FOO","key":"a","value":"1","ttl":60}`)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}
		if svc.called {
			t.Fatal("service was called")
		}
	})

	t.Run("MissingKey", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{"op":"SET","value":"1","ttl":60}`)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}
		if svc.called {
			t.Fatal("service was called")
		}
	})

	t.Run("TTLTooSmall", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{"op":"SET","key":"a","value":"1","ttl":-1}`)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}
		if svc.called {
			t.Fatal("service was called")
		}
	})

	t.Run("TTLTooLarge", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{"op":"SET","key":"a","value":"1","ttl":604801}`)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}
		if svc.called {
			t.Fatal("service was called")
		}
	})

	t.Run("ServiceError", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{err: errors.New("store full")}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{"op":"SET","key":"a","value":"1","ttl":60}`)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
		}
		if rec.Body.String() != "store full" {
			t.Fatalf("expected store full, got %s", rec.Body.String())
		}
		if !svc.called {
			t.Fatal("service was not called")
		}
	})

	t.Run("NotFound", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{err: storage.KeyNotFoundError}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{"op":"GET","key":"missing","value":"-","ttl":60}`)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
		}
	})

	t.Run("InvalidValue", func(t *testing.T) {
		t.Parallel()

		svc := &stubValuesService{err: storage.InvalidValueError}
		handler := NewValuesHttpHandler(svc)
		rec, req := postValue(`{"op":"INCR","key":"a","value":"1","ttl":60}`)

		handler.CreateValue(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}
	})
}
