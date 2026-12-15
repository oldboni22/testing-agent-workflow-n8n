package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestApiRoot(t *testing.T) {
	mux := setupMux()

	req, err := http.NewRequest(http.MethodGet, "/api/", nil)
	if err != nil {
		t.Fatalf("could not create request: %v", err)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	expected := "hello world"
	if rec.Body.String() != expected {
		t.Errorf("expected body %q, got %q", expected, rec.Body.String())
	}
}

func TestApiNotFoundForSubpaths(t *testing.T) {
	mux := setupMux()

	req, err := http.NewRequest(http.MethodGet, "/api/other", nil)
	if err != nil {
		t.Fatalf("could not create request: %v", err)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rec.Code)
	}
}

func TestApiMethodNotAllowed(t *testing.T) {
	mux := setupMux()

	req, err := http.NewRequest(http.MethodPost, "/api/", nil)
	if err != nil {
		t.Fatalf("could not create request: %v", err)
	}

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected status 405 Method Not Allowed, got %d", rec.Code)
	}
}
