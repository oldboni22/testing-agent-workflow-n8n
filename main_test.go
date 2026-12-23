package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPIHelloWorld(t *testing.T) {
	mux := newMux()

	req := httptest.NewRequest(http.MethodGet, "/api/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if got := rec.Body.String(); got != "hello world" {
		t.Fatalf("expected body %q, got %q", "hello world", got)
	}
}

func TestAPINotFoundForSubpath(t *testing.T) {
	mux := newMux()

	req := httptest.NewRequest(http.MethodGet, "/api/extra", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func TestAPIEcho(t *testing.T) {
	mux := newMux()

	payload := "hello echo\nsecond line"
	req := httptest.NewRequest(http.MethodPost, "/api/echo", strings.NewReader(payload))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if got := rec.Body.String(); got != payload {
		t.Fatalf("expected body %q, got %q", payload, got)
	}
}

func TestAPIEchoEmptyBody(t *testing.T) {
	mux := newMux()

	req := httptest.NewRequest(http.MethodPost, "/api/echo", strings.NewReader(""))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if got := rec.Body.String(); got != "" {
		t.Fatalf("expected empty body, got %q", got)
	}
}

func TestAPIEchoMethodNotAllowed(t *testing.T) {
	mux := newMux()

	req := httptest.NewRequest(http.MethodGet, "/api/echo", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", rec.Code)
	}
}

func TestAPIEchoNotFoundForSubpath(t *testing.T) {
	mux := newMux()

	req := httptest.NewRequest(http.MethodPost, "/api/echo/extra", strings.NewReader("test"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}
