package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	srv := NewServer(nil)
	req := httptest.NewRequest("GET", "/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestWebhookEndpoint(t *testing.T) {
	srv := NewServer(nil)
	req := httptest.NewRequest("POST", "/webhook/whatsapp", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK && rec.Code != http.StatusBadRequest {
		t.Errorf("Expected status 200 or 400 for webhook, got %d", rec.Code)
	}
}

func TestMetricsEndpoint(t *testing.T) {
	srv := NewServer(nil)
	req := httptest.NewRequest("GET", "/metrics", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestOutboxEndpoint(t *testing.T) {
	srv := NewServer(nil)
	req := httptest.NewRequest("POST", "/api/v1/outbox", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK && rec.Code != http.StatusBadRequest && rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected valid outbox response status, got %d", rec.Code)
	}
}

func TestNotFoundEndpoint(t *testing.T) {
	srv := NewServer(nil)
	req := httptest.NewRequest("GET", "/not-found", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", rec.Code)
	}
}

func TestRootEndpoint(t *testing.T) {
	srv := NewServer(nil)
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK && rec.Code != http.StatusNotFound {
		t.Errorf("Expected status 200 or 404 for root, got %d", rec.Code)
	}
}
