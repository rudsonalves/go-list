package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"
	"github.com/rudsonalves/go-list/internal/bootstrap"
)

func TestMainRejectsInvalidFlags(t *testing.T) {
	if os.Getenv("GOLIST_TEST_INVOKE_MAIN") == "1" {
		os.Args = []string{"golist", "-definitely-invalid"}
		main()
		return
	}

	command := exec.Command(os.Args[0], "-test.run=^TestMainRejectsInvalidFlags$")
	command.Env = append(os.Environ(), "GOLIST_TEST_INVOKE_MAIN=1")
	output, err := command.CombinedOutput()
	if err == nil {
		t.Fatal("main() with invalid flags unexpectedly succeeded")
	}
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		t.Fatalf("main() error = %v, want exit code 1", err)
	}
	if !strings.Contains(string(output), "invalid flags") {
		t.Fatalf("main() output = %q, want invalid flags", output)
	}
}

func TestSimulatePanic(t *testing.T) {
	defer func() {
		if got := recover(); got != "falha simulada" {
			t.Fatalf("panic = %#v, want %q", got, "falha simulada")
		}
	}()
	simulatePanic(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/debug/panic", nil))
}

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

func TestServe(t *testing.T) {
	t.Run("returns nil after normal server close", func(t *testing.T) {
		server := stubHTTPServer{err: http.ErrServerClosed}
		if err := serve(server); err != nil {
			t.Fatalf("serve() error = %v, want nil", err)
		}
	})

	t.Run("returns nil when server stops without error", func(t *testing.T) {
		if err := serve(stubHTTPServer{}); err != nil {
			t.Fatalf("serve() error = %v, want nil", err)
		}
	})

	t.Run("wraps unexpected server error", func(t *testing.T) {
		cause := errors.New("listener failed")
		err := serve(stubHTTPServer{err: cause})
		if !errors.Is(err, cause) {
			t.Fatalf("serve() error = %v, want wrapped %v", err, cause)
		}
		if !strings.Contains(err.Error(), "serve HTTP") {
			t.Fatalf(
				"serve() error = %q, want server context",
				err,
			)
		}
	})
}

type stubHTTPServer struct {
	err error
}

func (s stubHTTPServer) ListenAndServe() error {
	return s.err
}

func TestNewMiddlewareAppliesCommonMiddleware(t *testing.T) {
	t.Parallel()

	const allowedOrigin = "http://localhost:5173"
	handler := newMiddleware(
		bootstrap.Config{AllowedOrigin: allowedOrigin},
		nil,
		nil,
		nil,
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
	}, nil, nil, authtransport.NewAuthentication(nil), nil, nil)

	tests := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/lists"},
		{http.MethodPost, "/lists"},
		{http.MethodGet, "/lists/8b150353-ea10-4513-a559-32071a190310"},
		{http.MethodPost, "/lists/8b150353-ea10-4513-a559-32071a190310/items"},
		{http.MethodPatch, "/items/9a34e683-e1bc-4b03-af0e-a437c252fd06"},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
			}
			if got := recorder.Header().Get("WWW-Authenticate"); got != "Bearer" {
				t.Errorf("WWW-Authenticate = %q, want %q", got, "Bearer")
			}
		})
	}
}

func TestNewMiddlewareDoesNotProtectUsersIndex(t *testing.T) {
	t.Parallel()

	handler := newMiddleware(
		bootstrap.Config{AllowedOrigin: "http://localhost:5173"},
		nil,
		nil,
		authtransport.NewAuthentication(nil),
		nil,
		nil,
	)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(
		recorder,
		httptest.NewRequest(http.MethodGet, "/users", nil),
	)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
	if got := recorder.Header().Get("WWW-Authenticate"); got != "" {
		t.Errorf("WWW-Authenticate = %q, want empty", got)
	}
}
