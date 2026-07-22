package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	authdomain "github.com/rudsonalves/go-list/internal/auth/domain"
)

func TestSQLSessionRepositoryCreate(t *testing.T) {
	repository, mock := newMockSessionRepository(t)
	now := time.Date(2026, time.July, 22, 12, 0, 0, 0, time.UTC)
	userID := uuid.New()
	input := authdomain.CreateSessionDTO{TokenHash: []byte("hash"), UserID: userID, ExpiresAt: now.Add(time.Hour)}
	createdAt := now.Add(-time.Minute)
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO sessions ( token_hash, user_id, expires_at ) VALUES ($1, $2, $3) RETURNING user_id, created_at, expires_at, revoked_at`)).
		WithArgs(input.TokenHash, userID, input.ExpiresAt).
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "created_at", "expires_at", "revoked_at"}).AddRow(userID, createdAt, input.ExpiresAt, nil))

	got, err := repository.Create(context.Background(), input)
	if err != nil {
		t.Fatalf("Create() unexpected error: %v", err)
	}
	if got.UserID != userID || !got.CreatedAt.Equal(createdAt) || !got.ExpiresAt.Equal(input.ExpiresAt) {
		t.Fatalf("Create() = %#v", got)
	}
}

func TestSQLSessionRepositoryCreateWrapsError(t *testing.T) {
	repository, mock := newMockSessionRepository(t)
	wantErr := errors.New("insert failed")
	mock.ExpectQuery("INSERT INTO sessions").WillReturnError(wantErr)
	_, err := repository.Create(context.Background(), authdomain.CreateSessionDTO{})
	assertSessionRepositoryError(t, err, wantErr, "create session")
}

func TestSQLSessionRepositoryFindActive(t *testing.T) {
	now := time.Date(2026, time.July, 22, 12, 0, 0, 0, time.UTC)
	hash := []byte("hash")
	userID := uuid.New()
	t.Run("returns active session", func(t *testing.T) {
		repository, mock := newMockSessionRepository(t)
		mock.ExpectQuery("SELECT user_id, created_at, expires_at, revoked_at FROM sessions").WithArgs(hash, now).
			WillReturnRows(sqlmock.NewRows([]string{"user_id", "created_at", "expires_at", "revoked_at"}).AddRow(userID, now.Add(-time.Hour), now.Add(time.Hour), nil))
		got, err := repository.FindActive(context.Background(), hash, now)
		if err != nil || got.UserID != userID {
			t.Fatalf("FindActive() = %#v, %v", got, err)
		}
	})
	t.Run("translates missing row", func(t *testing.T) {
		repository, mock := newMockSessionRepository(t)
		mock.ExpectQuery("SELECT user_id, created_at, expires_at, revoked_at FROM sessions").WithArgs(hash, now).WillReturnError(sql.ErrNoRows)
		_, err := repository.FindActive(context.Background(), hash, now)
		if !errors.Is(err, authdomain.ErrSessionNotFound) {
			t.Fatalf("FindActive() error = %v, want %v", err, authdomain.ErrSessionNotFound)
		}
	})
	t.Run("wraps database error", func(t *testing.T) {
		repository, mock := newMockSessionRepository(t)
		wantErr := errors.New("query failed")
		mock.ExpectQuery("SELECT user_id, created_at, expires_at, revoked_at FROM sessions").WithArgs(hash, now).WillReturnError(wantErr)
		_, err := repository.FindActive(context.Background(), hash, now)
		assertSessionRepositoryError(t, err, wantErr, "find session")
	})
}

func TestSQLSessionRepositoryRevoke(t *testing.T) {
	now := time.Date(2026, time.July, 22, 12, 0, 0, 0, time.UTC)
	hash := []byte("hash")
	t.Run("updates active session", func(t *testing.T) {
		repository, mock := newMockSessionRepository(t)
		mock.ExpectExec("UPDATE sessions SET revoked_at").WithArgs(hash, now).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := repository.Revoke(context.Background(), hash, now); err != nil {
			t.Fatalf("Revoke() unexpected error: %v", err)
		}
	})
	t.Run("wraps database error", func(t *testing.T) {
		repository, mock := newMockSessionRepository(t)
		wantErr := errors.New("update failed")
		mock.ExpectExec("UPDATE sessions SET revoked_at").WithArgs(hash, now).WillReturnError(wantErr)
		err := repository.Revoke(context.Background(), hash, now)
		assertSessionRepositoryError(t, err, wantErr, "revoke session")
	})
}

func newMockSessionRepository(t *testing.T) (*SQLSessionRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New() error: %v", err)
	}
	t.Cleanup(func() {
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("unmet database expectations: %v", err)
		}
		db.Close()
	})
	return NewSQLSessionRepository(db), mock
}

func assertSessionRepositoryError(t *testing.T, err, cause error, message string) {
	t.Helper()
	if err == nil || !errors.Is(err, cause) || !strings.Contains(err.Error(), message) {
		t.Fatalf("error = %v, want wrapped %v containing %q", err, cause, message)
	}
}
