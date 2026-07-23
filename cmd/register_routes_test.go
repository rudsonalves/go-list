package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	authapp "github.com/rudsonalves/go-list/internal/auth/application"
	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"
	"github.com/rudsonalves/go-list/internal/bootstrap"
	userapp "github.com/rudsonalves/go-list/internal/users/application"
	userdomain "github.com/rudsonalves/go-list/internal/users/domain"
	usertransport "github.com/rudsonalves/go-list/internal/users/transport"
)

func TestAuthLoginRouteIsPublicAndReturnsExpectedEnvelope(t *testing.T) {
	authenticator := &routeAuthAuthenticator{
		result: userdomain.User{ID: uuid.MustParse("b7a9c62d-eeef-4f87-bce0-3f4ea7458e8f")},
	}
	issuer := &routeTokenIssuer{
		token:     "route.jwt.token",
		expiresAt: time.Now().Add(15 * time.Minute),
	}
	authHandler := authtransport.NewHandler(authapp.NewAuthService(
		authenticator,
		issuer,
		&routeRefreshTokens{issueResult: authapp.RefreshTokenResult{Token: "route.refresh.token"}},
	),
	)

	userHandler := usertransport.NewHandler(userapp.NewService(
		&routeUserRepo{},
		&routePasswordHasher{},
	))

	handler := newMiddleware(
		bootstrap.Config{AllowedOrigin: "http://localhost:5173"},
		userHandler,
		authHandler,
		nil,
		nil,
		nil,
	)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/login",
		bytes.NewBufferString(`{"email":"ada@example.com","password":"secure123","client_id":"golist-swagger"}`),
	)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("WWW-Authenticate"); got != "" {
		t.Fatalf("WWW-Authenticate = %q, want empty for public route", got)
	}
	if authenticator.calls != 1 {
		t.Fatalf("Authenticate call count = %d, want 1", authenticator.calls)
	}
	if authenticator.email != "ada@example.com" {
		t.Fatalf("Authenticate email = %q, want %q", authenticator.email, "ada@example.com")
	}
	if authenticator.password != "secure123" {
		t.Fatalf("Authenticate password = %q, want %q", authenticator.password, "secure123")
	}
	if issuer.clientID != "golist-swagger" {
		t.Fatalf("Issue clientID = %q, want %q", issuer.clientID, "golist-swagger")
	}

	var body map[string]map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	data, ok := body["data"]
	if !ok {
		t.Fatal("response should contain data envelope")
	}
	if data["access_token"] != "route.jwt.token" {
		t.Fatalf("data.access_token = %v, want %q", data["access_token"], "route.jwt.token")
	}
	if data["refresh_token"] != "route.refresh.token" {
		t.Fatalf("data.refresh_token = %v, want %q", data["refresh_token"], "route.refresh.token")
	}
	if data["token_type"] != "Bearer" {
		t.Fatalf("data.token_type = %v, want %q", data["token_type"], "Bearer")
	}
}

func TestAuthRefreshRouteIsPublicAndReturnsExpectedEnvelope(t *testing.T) {
	issuer := &routeTokenIssuer{
		token:     "refreshed.jwt.token",
		expiresAt: time.Now().Add(15 * time.Minute),
	}
	refreshTokens := &routeRefreshTokens{
		authenticateResult: authapp.RefreshIdentity{
			UserID:   uuid.MustParse("137c1c13-d81e-4dc5-8118-a41b4a99d253"),
			ClientID: "golist-swagger",
		},
	}
	authHandler := authtransport.NewHandler(authapp.NewAuthService(
		&routeAuthAuthenticator{},
		issuer,
		refreshTokens,
	))
	userHandler := usertransport.NewHandler(userapp.NewService(
		&routeUserRepo{},
		&routePasswordHasher{},
	))
	handler := newMiddleware(
		bootstrap.Config{AllowedOrigin: "http://localhost:5173"},
		userHandler,
		authHandler,
		nil,
		nil,
		nil,
	)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/refresh",
		bytes.NewBufferString(`{"refresh_token":"route.refresh.token"}`),
	)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Header().Get("WWW-Authenticate"); got != "" {
		t.Fatalf("WWW-Authenticate = %q, want empty for public route", got)
	}
	if refreshTokens.authenticateCalls != 1 {
		t.Fatalf("Authenticate() call count = %d, want 1", refreshTokens.authenticateCalls)
	}
	if refreshTokens.authenticateToken != "route.refresh.token" {
		t.Fatalf("Authenticate() token = %q, want %q", refreshTokens.authenticateToken, "route.refresh.token")
	}
	if issuer.userID != refreshTokens.authenticateResult.UserID {
		t.Fatalf("Issue() userID = %s, want %s", issuer.userID, refreshTokens.authenticateResult.UserID)
	}
	if issuer.clientID != "golist-swagger" {
		t.Fatalf("Issue() clientID = %q, want %q", issuer.clientID, "golist-swagger")
	}

	var body map[string]map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	data := body["data"]
	if data["access_token"] != "refreshed.jwt.token" {
		t.Fatalf("data.access_token = %v, want %q", data["access_token"], "refreshed.jwt.token")
	}
	if data["token_type"] != "Bearer" {
		t.Fatalf("data.token_type = %v, want %q", data["token_type"], "Bearer")
	}
}

func TestAuthLogoutRouteIsPublicAndReturnsNoContent(t *testing.T) {
	refreshTokens := &routeRefreshTokens{}
	authHandler := authtransport.NewHandler(authapp.NewAuthService(
		&routeAuthAuthenticator{},
		&routeTokenIssuer{},
		refreshTokens,
	))
	userHandler := usertransport.NewHandler(userapp.NewService(
		&routeUserRepo{},
		&routePasswordHasher{},
	))
	handler := newMiddleware(
		bootstrap.Config{AllowedOrigin: "http://localhost:5173"},
		userHandler,
		authHandler,
		nil,
		nil,
		nil,
	)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(
		http.MethodPost,
		"/auth/logout",
		bytes.NewBufferString(`{"refresh_token":"route.refresh.token"}`),
	)

	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if got := recorder.Header().Get("WWW-Authenticate"); got != "" {
		t.Fatalf("WWW-Authenticate = %q, want empty for public route", got)
	}
	if refreshTokens.revokeCalls != 1 {
		t.Fatalf("Revoke() call count = %d, want 1", refreshTokens.revokeCalls)
	}
	if refreshTokens.revokeToken != "route.refresh.token" {
		t.Fatalf("Revoke() token = %q, want %q", refreshTokens.revokeToken, "route.refresh.token")
	}
	if recorder.Body.Len() != 0 {
		t.Fatalf("response body length = %d, want 0", recorder.Body.Len())
	}
}

type routeAuthAuthenticator struct {
	result   userdomain.User
	err      error
	email    string
	password string
	calls    int
}

func (s *routeAuthAuthenticator) Authenticate(
	_ context.Context,
	email string,
	password string,
) (userdomain.User, error) {
	s.calls++
	s.email = email
	s.password = password
	if s.err != nil {
		return userdomain.User{}, s.err
	}
	return s.result, nil
}

type routeTokenIssuer struct {
	token     string
	expiresAt time.Time
	err       error
	userID    uuid.UUID
	clientID  string
}

func (s *routeTokenIssuer) Issue(
	userID uuid.UUID,
	clientID string,
) (string, time.Time, error) {
	s.userID = userID
	s.clientID = clientID
	if s.err != nil {
		return "", time.Time{}, s.err
	}
	return s.token, s.expiresAt, nil
}

type routeUserRepo struct{}

func (s *routeUserRepo) Create(
	_ context.Context,
	_ userdomain.CreateUserDTO,
) (userdomain.User, error) {
	return userdomain.User{}, nil
}

func (s *routeUserRepo) FindByID(
	_ context.Context,
	_ uuid.UUID,
) (userdomain.User, error) {
	return userdomain.User{}, userdomain.ErrUserNotFound
}

func (s *routeUserRepo) FindByEmail(
	_ context.Context,
	_ string,
) (userdomain.User, error) {
	return userdomain.User{}, userdomain.ErrUserNotFound
}

type routePasswordHasher struct{}

func (s *routePasswordHasher) Hash(password string) (string, error) {
	return password, nil
}

func (s *routePasswordHasher) Compare(_, _ string) error {
	return nil
}

type routeRefreshTokens struct {
	issueResult        authapp.RefreshTokenResult
	issueErr           error
	issueCalls         int
	authenticateResult authapp.RefreshIdentity
	authenticateErr    error
	authenticateToken  string
	authenticateCalls  int
	revokeErr          error
	revokeToken        string
	revokeCalls        int
}

func (s *routeRefreshTokens) Issue(
	_ context.Context,
	_ uuid.UUID,
	_ string,
) (authapp.RefreshTokenResult, error) {
	s.issueCalls++
	if s.issueErr != nil {
		return authapp.RefreshTokenResult{}, s.issueErr
	}
	if s.issueResult.Token == "" {
		return authapp.RefreshTokenResult{Token: "route.refresh.token"}, nil
	}
	return s.issueResult, nil
}

func (s *routeRefreshTokens) Authenticate(
	_ context.Context,
	token string,
) (authapp.RefreshIdentity, error) {
	s.authenticateCalls++
	s.authenticateToken = token
	if s.authenticateErr != nil {
		return authapp.RefreshIdentity{}, s.authenticateErr
	}
	return s.authenticateResult, nil
}

func (s *routeRefreshTokens) Revoke(
	_ context.Context,
	token string,
) error {
	s.revokeCalls++
	s.revokeToken = token
	return s.revokeErr
}
