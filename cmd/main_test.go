package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rudsonalves/go-list/internal/bootstrap"
)

func TestNewServer(t *testing.T) {
	t.Parallel()

	cfg := bootstrap.Config{
		Port:        "9090",
		ReadTimeout: 3 * time.Second,
	}
	handler := http.NewServeMux()

	server := newServer(cfg, handler)

	if server.Addr != ":9090" {
		t.Errorf("Addr = %q, want %q", server.Addr, ":9090")
	}

	if server.Handler != handler {
		t.Error("Handler does not match the provided handler")
	}

	if server.ReadTimeout != 3*time.Second {
		t.Errorf("ReadTimeout = %v, want %v", server.ReadTimeout, 3*time.Second)
	}
}

func TestNewMiddlewareAppliesCommonMiddleware(t *testing.T) {
	t.Parallel()

	const allowedOrigin = "http://localhost:5173"
	handler := newMiddleware(
		bootstrap.Config{AllowedOrigin: allowedOrigin},
		nil,
		nil,
	)
	req := httptest.NewRequest(http.MethodOptions, "/users", nil)
	req.Header.Set("Origin", allowedOrigin)
	req.Header.Set("X-Request-ID", "request-id-for-test")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusNoContent {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}

	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != allowedOrigin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, allowedOrigin)
	}

	if got := recorder.Header().Get("X-Request-ID"); got != "request-id-for-test" {
		t.Errorf("X-Request-ID = %q, want %q", got, "request-id-for-test")
	}
}

func TestNewMiddlewareProtectsAuthenticatedRoutes(t *testing.T) {
	t.Parallel()

	handler := newMiddleware(bootstrap.Config{
		AllowedOrigin: "http://localhost:5173",
	}, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}

	if got := recorder.Header().Get("WWW-Authenticate"); got != "Bearer" {
		t.Errorf("WWW-Authenticate = %q, want %q", got, "Bearer")
	}
}
