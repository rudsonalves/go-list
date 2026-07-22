package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/auth/domain"
	userdomain "github.com/rudsonalves/go-list/internal/users/domain"
)

func TestSessionServiceLogin(t *testing.T) {
	now := time.Date(2026, time.July, 22, 12, 0, 0, 0, time.UTC)
	userID := uuid.MustParse("30d1034a-0cb4-43db-9458-f6a34161c400")

	t.Run("authenticates and persists a hashed expiring session", func(t *testing.T) {
		auth := &sessionAuthenticator{user: userdomain.User{ID: userID}}
		repository := &sessionRepository{}
		service := &SessionService{auth: auth, session: repository, lifetime: 2 * time.Hour, now: func() time.Time { return now }}

		token, err := service.Login(context.Background(), "ada@example.com", "secret")
		if err != nil {
			t.Fatalf("Login() unexpected error: %v", err)
		}
		if token == "" {
			t.Fatal("Login() token is empty")
		}
		if auth.email != "ada@example.com" || auth.password != "secret" {
			t.Fatalf("Authenticate() credentials = %q/%q", auth.email, auth.password)
		}
		wantHash := sessionTokenHash(token)
		if string(repository.created.TokenHash) != string(wantHash[:]) {
			t.Fatal("Create() token hash does not match the returned token")
		}
		if repository.created.UserID != userID || !repository.created.ExpiresAt.Equal(now.Add(2*time.Hour)) {
			t.Fatalf("Create() input = %#v", repository.created)
		}
	})

	t.Run("does not create session when authentication fails", func(t *testing.T) {
		wantErr := errors.New("invalid credentials")
		repository := &sessionRepository{}
		service := &SessionService{auth: &sessionAuthenticator{err: wantErr}, session: repository, now: func() time.Time { return now }}

		_, err := service.Login(context.Background(), "ada@example.com", "wrong")
		if !errors.Is(err, wantErr) {
			t.Fatalf("Login() error = %v, want %v", err, wantErr)
		}
		if repository.createCalls != 0 {
			t.Fatalf("Create() calls = %d, want 0", repository.createCalls)
		}
	})

	t.Run("returns repository error", func(t *testing.T) {
		wantErr := errors.New("database unavailable")
		service := &SessionService{
			auth:    &sessionAuthenticator{user: userdomain.User{ID: userID}},
			session: &sessionRepository{createErr: wantErr},
			now:     func() time.Time { return now },
		}

		_, err := service.Login(context.Background(), "ada@example.com", "secret")
		if !errors.Is(err, wantErr) {
			t.Fatalf("Login() error = %v, want %v", err, wantErr)
		}
	})

}

func TestSessionServiceValidateAndRevoke(t *testing.T) {
	now := time.Date(2026, time.July, 22, 14, 0, 0, 0, time.UTC)
	wantSession := domain.Session{UserID: uuid.New(), ExpiresAt: now.Add(time.Hour)}
	repository := &sessionRepository{found: wantSession}
	service := &SessionService{session: repository, now: func() time.Time { return now }}

	got, err := service.ValidateSession(context.Background(), "session-token")
	if err != nil || got != wantSession {
		t.Fatalf("ValidateSession() = %#v, %v; want %#v, nil", got, err, wantSession)
	}
	wantHash := sessionTokenHash("session-token")
	if string(repository.findHash) != string(wantHash[:]) || !repository.findNow.Equal(now) {
		t.Fatal("FindActive() received unexpected hash or timestamp")
	}

	if err := service.RevokeSession(context.Background(), "session-token"); err != nil {
		t.Fatalf("RevokeSession() unexpected error: %v", err)
	}
	if string(repository.revokeHash) != string(wantHash[:]) || !repository.revokeNow.Equal(now) {
		t.Fatal("Revoke() received unexpected hash or timestamp")
	}

	wantErr := errors.New("repository error")
	repository.findErr = wantErr
	if _, err := service.ValidateSession(context.Background(), "token"); !errors.Is(err, wantErr) {
		t.Fatalf("ValidateSession() error = %v, want %v", err, wantErr)
	}
	repository.revokeErr = wantErr
	if err := service.RevokeSession(context.Background(), "token"); !errors.Is(err, wantErr) {
		t.Fatalf("RevokeSession() error = %v, want %v", err, wantErr)
	}
}

type sessionAuthenticator struct {
	user     userdomain.User
	err      error
	email    string
	password string
}

func (s *sessionAuthenticator) Authenticate(_ context.Context, email, password string) (userdomain.User, error) {
	s.email, s.password = email, password
	return s.user, s.err
}

type sessionRepository struct {
	created     domain.CreateSessionDTO
	createCalls int
	createErr   error
	found       domain.Session
	findHash    []byte
	findNow     time.Time
	findErr     error
	revokeHash  []byte
	revokeNow   time.Time
	revokeErr   error
}

func (s *sessionRepository) Create(_ context.Context, input domain.CreateSessionDTO) (domain.Session, error) {
	s.createCalls++
	s.created = input
	return domain.Session{}, s.createErr
}

func (s *sessionRepository) FindActive(_ context.Context, hash []byte, now time.Time) (domain.Session, error) {
	s.findHash, s.findNow = append([]byte(nil), hash...), now
	return s.found, s.findErr
}

func (s *sessionRepository) Revoke(_ context.Context, hash []byte, now time.Time) error {
	s.revokeHash, s.revokeNow = append([]byte(nil), hash...), now
	return s.revokeErr
}
