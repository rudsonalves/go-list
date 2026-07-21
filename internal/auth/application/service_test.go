package application

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	authdomain "github.com/rudsonalves/go-list/internal/auth/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	usersapp "github.com/rudsonalves/go-list/internal/users/application"
	userdomain "github.com/rudsonalves/go-list/internal/users/domain"
)

func TestAuthServiceLogin(t *testing.T) {
	t.Run("successful authentication issues token and returns issuer output", func(t *testing.T) {
		userID := uuid.MustParse("fd6ea0d1-4d34-4f4f-a9cb-2f137f775e7d")
		expiresAt := time.Date(2026, time.July, 20, 13, 0, 0, 0, time.UTC)
		authenticator := &stubCredentialAuthenticator{
			result: userdomain.User{ID: userID},
		}
		issuer := &stubTokenIssuer{
			token:     "jwt-token",
			expiresAt: expiresAt,
		}
		svc := NewAuthService(authenticator, issuer)

		result, err := svc.Login(
			context.Background(),
			"ada@example.com",
			"secure123",
			"golist-mobile",
		)
		if err != nil {
			t.Fatalf("Login() unexpected error: %v", err)
		}

		if authenticator.email != "ada@example.com" {
			t.Fatalf("Authenticate email = %q, want %q", authenticator.email, "ada@example.com")
		}
		if authenticator.password != "secure123" {
			t.Fatalf("Authenticate password = %q, want %q", authenticator.password, "secure123")
		}
		if issuer.issueCalls != 1 {
			t.Fatalf("Issue call count = %d, want 1", issuer.issueCalls)
		}
		if issuer.userID != userID {
			t.Fatalf("Issue userID = %s, want %s", issuer.userID, userID)
		}
		if issuer.clientID != "golist-mobile" {
			t.Fatalf("Issue clientID = %q, want %q", issuer.clientID, "golist-mobile")
		}
		if result.AccessToken != "jwt-token" {
			t.Fatalf("AccessToken = %q, want %q", result.AccessToken, "jwt-token")
		}
		if !result.ExpiresAt.Equal(expiresAt) {
			t.Fatalf("ExpiresAt = %v, want %v", result.ExpiresAt, expiresAt)
		}
	})

	t.Run("invalid credentials become unauthorized app error and keep wrapping original error", func(t *testing.T) {
		authenticator := &stubCredentialAuthenticator{err: usersapp.ErrInvalidCredentials}
		issuer := &stubTokenIssuer{}
		svc := NewAuthService(authenticator, issuer)

		_, err := svc.Login(
			context.Background(),
			"ada@example.com",
			"wrong-password",
			"golist-mobile",
		)
		if err == nil {
			t.Fatal("Login() expected error, got nil")
		}

		appErr, ok := err.(*sharederrors.AppError)
		if !ok {
			t.Fatalf("error type = %T, want *AppError", err)
		}
		if appErr.Code != sharederrors.ErrCodeUnauthorized {
			t.Fatalf("AppError.Code = %q, want %q", appErr.Code, sharederrors.ErrCodeUnauthorized)
		}
		if appErr.Message != "invalid email or password" {
			t.Fatalf(
				"AppError.Message = %q, want %q",
				appErr.Message,
				"invalid email or password",
			)
		}
		if !errors.Is(err, usersapp.ErrInvalidCredentials) {
			t.Fatal("error should wrap usersapp.ErrInvalidCredentials")
		}
		if issuer.issueCalls != 0 {
			t.Fatalf("Issue call count = %d, want 0", issuer.issueCalls)
		}
	})

	t.Run("unexpected authenticator error is preserved and issuer is not called", func(t *testing.T) {
		authErr := errors.New("database unavailable")
		authenticator := &stubCredentialAuthenticator{err: authErr}
		issuer := &stubTokenIssuer{}
		svc := NewAuthService(authenticator, issuer)

		_, err := svc.Login(
			context.Background(),
			"ada@example.com",
			"secure123",
			"golist-mobile",
		)
		if !errors.Is(err, authErr) {
			t.Fatalf("Login() error = %v, want wrapped %v", err, authErr)
		}
		if issuer.issueCalls != 0 {
			t.Fatalf("Issue call count = %d, want 0", issuer.issueCalls)
		}
	})

	t.Run("issuer error is wrapped and remains discoverable with errors.Is", func(t *testing.T) {
		issueErr := errors.New("sign failed")
		authenticator := &stubCredentialAuthenticator{
			result: userdomain.User{ID: uuid.MustParse("8f8da709-275f-4e30-a2bf-c0132db45b90")},
		}
		issuer := &stubTokenIssuer{err: issueErr}
		svc := NewAuthService(authenticator, issuer)

		_, err := svc.Login(
			context.Background(),
			"ada@example.com",
			"secure123",
			"golist-mobile",
		)
		if err == nil {
			t.Fatal("Login() expected error, got nil")
		}
		if !strings.Contains(err.Error(), "issue access token") {
			t.Fatalf("error = %q, want to contain %q", err.Error(), "issue access token")
		}
		if !errors.Is(err, issueErr) {
			t.Fatal("error should wrap issuer error")
		}
	})

	t.Run("client not allowed becomes unauthorized app error", func(t *testing.T) {
		authenticator := &stubCredentialAuthenticator{
			result: userdomain.User{ID: uuid.New()},
		}
		issuer := &stubTokenIssuer{err: authdomain.ErrClientNotAllowed}
		svc := NewAuthService(authenticator, issuer)

		_, err := svc.Login(
			context.Background(),
			"ada@example.com",
			"secure123",
			"unknown-client",
		)
		if err == nil {
			t.Fatal("Login() expected error, got nil")
		}

		appErr, ok := err.(*sharederrors.AppError)
		if !ok {
			t.Fatalf("error type = %T, want *AppError", err)
		}
		if appErr.Code != sharederrors.ErrCodeUnauthorized {
			t.Fatalf("AppError.Code = %q, want %q", appErr.Code, sharederrors.ErrCodeUnauthorized)
		}
		if appErr.Message != "client not allowed" {
			t.Fatalf("AppError.Message = %q, want %q", appErr.Message, "client not allowed")
		}
		if !errors.Is(err, authdomain.ErrClientNotAllowed) {
			t.Fatal("error should wrap authdomain.ErrClientNotAllowed")
		}
	})
}

type stubCredentialAuthenticator struct {
	result   userdomain.User
	err      error
	email    string
	password string
}

func (s *stubCredentialAuthenticator) Authenticate(
	_ context.Context,
	email string,
	password string,
) (userdomain.User, error) {
	s.email = email
	s.password = password
	if s.err != nil {
		return userdomain.User{}, s.err
	}
	return s.result, nil
}

type stubTokenIssuer struct {
	token      string
	expiresAt  time.Time
	err        error
	userID     uuid.UUID
	clientID   string
	issueCalls int
}

func (s *stubTokenIssuer) Issue(
	userID uuid.UUID,
	clientID string,
) (string, time.Time, error) {
	s.userID = userID
	s.clientID = clientID
	s.issueCalls++
	if s.err != nil {
		return "", time.Time{}, s.err
	}
	return s.token, s.expiresAt, nil
}
