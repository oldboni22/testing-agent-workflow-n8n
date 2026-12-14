package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetAPI(t *testing.T) {
	srv := httptest.NewServer(newMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/")
	if err != nil {
		t.Fatalf("GET /api/: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	body := make([]byte, 64)
	n, _ := resp.Body.Read(body)
	got := string(body[:n])
	if got != "hello world" {
		t.Fatalf("body = %q, want %q", got, "hello world")
	}
}

func TestGetAPINotFound(t *testing.T) {
	srv := httptest.NewServer(newMux())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/other")
	if err != nil {
		t.Fatalf("GET /api/other: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}
