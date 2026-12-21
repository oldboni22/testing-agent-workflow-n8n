package main

import (
	"net/http"
	"net/http/httptest"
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

func TestAPIVersion(t *testing.T) {
	mux := newMux()

	req := httptest.NewRequest(http.MethodGet, "/api/version", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if got := rec.Body.String(); got != version {
		t.Fatalf("expected body %q, got %q", version, got)
	}
}
