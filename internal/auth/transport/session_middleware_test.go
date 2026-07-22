package transport

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/auth/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	"github.com/rudsonalves/go-list/internal/shared/middleware"
)

func TestSessionAuth(t *testing.T) {
	userID := uuid.New()
	tests := []struct {
		name       string
		cookie     *http.Cookie
		validator  *stubSessionValidator
		wantStatus int
		wantCode   string
		wantNext   bool
	}{
		{name: "missing cookie", validator: &stubSessionValidator{}, wantStatus: http.StatusUnauthorized, wantCode: sharederrors.ErrCodeUnauthorized},
		{name: "empty cookie", cookie: &http.Cookie{Name: "golist_session", Value: ""}, validator: &stubSessionValidator{}, wantStatus: http.StatusUnauthorized, wantCode: sharederrors.ErrCodeUnauthorized},
		{name: "unknown session", cookie: &http.Cookie{Name: "golist_session", Value: "invalid"}, validator: &stubSessionValidator{err: domain.ErrSessionNotFound}, wantStatus: http.StatusUnauthorized, wantCode: sharederrors.ErrCodeUnauthorized},
		{name: "repository failure", cookie: &http.Cookie{Name: "golist_session", Value: "token"}, validator: &stubSessionValidator{err: errors.New("database unavailable")}, wantStatus: http.StatusInternalServerError, wantCode: sharederrors.ErrCodeInternalError},
		{name: "valid session", cookie: &http.Cookie{Name: "golist_session", Value: "token"}, validator: &stubSessionValidator{session: domain.Session{UserID: userID}}, wantStatus: http.StatusNoContent, wantNext: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nextCalled := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				nextCalled = true
				got, ok := r.Context().Value(authenticatedUserKey{}).(AuthenticatedUser)
				if !ok || got.ID != userID {
					t.Fatalf("authenticated user = %#v, %v", got, ok)
				}
				w.WriteHeader(http.StatusNoContent)
			})
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/private", nil)
			request.Header.Set("X-Request-ID", "request-123")
			if tt.cookie != nil {
				request.AddCookie(tt.cookie)
			}

			middleware.RequestID(SessionAuth(tt.validator, next)).ServeHTTP(recorder, request)

			if recorder.Code != tt.wantStatus || nextCalled != tt.wantNext {
				t.Fatalf("status/next = %d/%v, want %d/%v", recorder.Code, nextCalled, tt.wantStatus, tt.wantNext)
			}
			if tt.cookie != nil && tt.cookie.Value != "" && tt.validator.calls != 1 {
				t.Fatalf("ValidateSession() calls = %d, want 1", tt.validator.calls)
			}
			if tt.wantCode != "" {
				var body struct {
					Error struct {
						Code      string `json:"code"`
						RequestID string `json:"request_id"`
					} `json:"error"`
				}
				if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
					t.Fatalf("decode response: %v", err)
				}
				if body.Error.Code != tt.wantCode || body.Error.RequestID != "request-123" {
					t.Fatalf("error = %#v, want code %q and request ID", body.Error, tt.wantCode)
				}
			}
		})
	}
}

type stubSessionValidator struct {
	session domain.Session
	err     error
	calls   int
	token   string
}

func (s *stubSessionValidator) ValidateSession(_ context.Context, token string) (domain.Session, error) {
	s.calls++
	s.token = token
	return s.session, s.err
}

func TestAuthenticatedUserContext(t *testing.T) {
	want := AuthenticatedUser{ID: uuid.New()}
	ctx := withAuthenticatedUser(context.Background(), want)
	got, ok := ctx.Value(authenticatedUserKey{}).(AuthenticatedUser)
	if !ok || got != want {
		t.Fatalf("authenticated user = %#v, %v; want %#v, true", got, ok, want)
	}
	if _, ok := context.Background().Value(authenticatedUserKey{}).(AuthenticatedUser); ok {
		t.Fatal("empty context unexpectedly contains authenticated user")
	}
}

func TestSessionCookies(t *testing.T) {
	t.Run("sets secure session cookie", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		expiresAt := time.Now().Add(time.Hour)
		setSessionCookie(recorder, "token", expiresAt, true)
		cookies := recorder.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("cookies = %d, want 1", len(cookies))
		}
		got := cookies[0]
		if got.Name != "golist_session" || got.Value != "token" || got.Path != "/" || !got.HttpOnly || !got.Secure || got.SameSite != http.SameSiteStrictMode {
			t.Fatalf("cookie = %#v", got)
		}
		if got.MaxAge < 3598 || got.MaxAge > 3600 {
			t.Fatalf("MaxAge = %d, want approximately 3600", got.MaxAge)
		}
	})

	t.Run("clears session cookie", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		clearSessionCookie(recorder, false)
		got := recorder.Result().Cookies()[0]
		if got.Name != "golist_session" || got.Value != "" || got.MaxAge != -1 || got.HttpOnly != true || got.Secure || got.SameSite != http.SameSiteLaxMode {
			t.Fatalf("cookie = %#v", got)
		}
	})
}
