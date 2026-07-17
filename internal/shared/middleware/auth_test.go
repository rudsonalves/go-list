package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	httpresponse "github.com/rudsonalves/go-list/internal/shared/http/response"
)

func TestBearerToken(t *testing.T) {
	tests := []struct {
		name      string
		header    string
		wantToken string
		wantOK    bool
	}{
		{name: "missing header"},
		{name: "different scheme", header: "Basic abc123"},
		{name: "bearer without separator", header: "Bearer"},
		{name: "empty bearer token", header: "Bearer   "},
		{name: "lowercase scheme", header: "bearer abc123"},
		{name: "valid token", header: "Bearer abc123", wantToken: "abc123", wantOK: true},
		{name: "trims token whitespace", header: "Bearer   abc123  ", wantToken: "abc123", wantOK: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				request.Header.Set("Authorization", tt.header)
			}

			token, ok := bearerToken(request)
			if ok != tt.wantOK {
				t.Errorf("bearerToken() ok = %v, want %v", ok, tt.wantOK)
			}
			if token != tt.wantToken {
				t.Errorf("bearerToken() token = %q, want %q", token, tt.wantToken)
			}
		})
	}
}

func TestFindUserByToken(t *testing.T) {
	t.Run("returns authenticated user for valid token", func(t *testing.T) {
		user, err := findUserByToken("abc123")
		if err != nil {
			t.Fatalf("findUserByToken() unexpected error: %v", err)
		}

		if user.ID != "1234qwer" {
			t.Errorf("user.ID = %q, want %q", user.ID, "1234qwer")
		}
		if user.Email != "maria@mock.com" {
			t.Errorf("user.Email = %q, want %q", user.Email, "maria@mock.com")
		}
	})

	t.Run("rejects invalid token", func(t *testing.T) {
		user, err := findUserByToken("invalid")
		if err == nil {
			t.Fatal("findUserByToken() expected error, got nil")
		}
		if user != nil {
			t.Errorf("findUserByToken() user = %#v, want nil", user)
		}
	})
}

func TestCurrentUserWithoutAuthentication(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/", nil)

	user, ok := CurrentUser(request)

	if ok {
		t.Errorf("CurrentUser() ok = true, want false; user = %#v", user)
	}
	if user != nil {
		t.Errorf("CurrentUser() user = %#v, want nil", user)
	}
}

func TestAuthRejectsUnauthorizedRequests(t *testing.T) {
	tests := []struct {
		name   string
		header string
	}{
		{name: "missing authorization"},
		{name: "different scheme", header: "Basic abc123"},
		{name: "missing token", header: "Bearer "},
		{name: "invalid token", header: "Bearer invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				nextCalled = true
			})
			handler := RequestID(Auth(next))
			request := httptest.NewRequest(http.MethodGet, "/protected", nil)
			request.Header.Set("X-Request-ID", "request-123")
			if tt.header != "" {
				request.Header.Set("Authorization", tt.header)
			}
			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, request)

			if nextCalled {
				t.Error("next handler was called for unauthorized request")
			}
			if recorder.Code != http.StatusUnauthorized {
				t.Errorf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
			}
			if got := recorder.Header().Get("WWW-Authenticate"); got != "Bearer" {
				t.Errorf("WWW-Authenticate = %q, want %q", got, "Bearer")
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want %q", got, "application/json")
			}

			body := decodeAuthError(t, recorder)
			if body.Code != sharederrors.ErrCodeUnauthorized {
				t.Errorf("error.code = %q, want %q", body.Code, sharederrors.ErrCodeUnauthorized)
			}
			if body.Message != "Não autorizado." {
				t.Errorf("error.message = %q, want %q", body.Message, "Não autorizado.")
			}
			if body.RequestID != "request-123" {
				t.Errorf("error.request_id = %q, want %q", body.RequestID, "request-123")
			}
		})
	}
}

func TestAuthAddsAuthenticatedUserToContext(t *testing.T) {
	nextCalled := false
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true

		user, ok := CurrentUser(r)
		if !ok {
			t.Fatal("CurrentUser() ok = false, want true")
		}
		if user.ID != "1234qwer" {
			t.Errorf("user.ID = %q, want %q", user.ID, "1234qwer")
		}
		if user.Email != "maria@mock.com" {
			t.Errorf("user.Email = %q, want %q", user.Email, "maria@mock.com")
		}

		w.WriteHeader(http.StatusNoContent)
	})
	handler := Auth(next)
	request := httptest.NewRequest(http.MethodGet, "/protected", nil)
	request.Header.Set("Authorization", "Bearer abc123")
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if !nextCalled {
		t.Error("next handler was not called for authenticated request")
	}
	if recorder.Code != http.StatusNoContent {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}

func decodeAuthError(t *testing.T, recorder *httptest.ResponseRecorder) httpresponse.ErrorBody {
	t.Helper()

	var response httpresponse.ErrorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	return response.Error
}
