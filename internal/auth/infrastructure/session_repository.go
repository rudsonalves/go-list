package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/rudsonalves/go-list/internal/auth/domain"
)

type SQLSessionRepository struct {
	db *sql.DB
}

func NewSQLSessionRepository(db *sql.DB) *SQLSessionRepository {
	return &SQLSessionRepository{db: db}
}

var _ domain.SessionRepository = (*SQLSessionRepository)(nil)

func (r *SQLSessionRepository) Create(
	ctx context.Context,
	input domain.CreateSessionDTO,
) (domain.Session, error) {
	const query = `
		INSERT INTO sessions (
			token_hash,
			user_id,
			expires_at
		)
		VALUES ($1, $2, $3)
		RETURNING user_id, created_at, expires_at, revoked_at
	`

	var session domain.Session
	err := r.db.QueryRowContext(
		ctx,
		query,
		input.TokenHash,
		input.UserID,
		input.ExpiresAt,
	).Scan(
		&session.UserID,
		&session.CreatedAt,
		&session.ExpiresAt,
		&session.RevokedAt,
	)
	if err != nil {
		return domain.Session{}, fmt.Errorf(
			"create session: %w",
			err,
		)
	}

	return session, nil
}

func (r *SQLSessionRepository) FindActive(
	ctx context.Context,
	tokenHash []byte,
	now time.Time,
) (domain.Session, error) {
	const query = `
		SELECT user_id, created_at, expires_at, revoked_at
		FROM sessions
		WHERE token_hash = $1
			AND revoked_at IS NULL
			AND expires_at > $2
	`

	var session domain.Session
	err := r.db.QueryRowContext(
		ctx,
		query,
		tokenHash,
		now,
	).Scan(
		&session.UserID,
		&session.CreatedAt,
		&session.ExpiresAt,
		&session.RevokedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	if err != nil {
		return domain.Session{}, fmt.Errorf(
			"find session: %w",
			err,
		)
	}

	return session, nil
}

func (r *SQLSessionRepository) Revoke(
	ctx context.Context,
	tokenHash []byte,
	revokedAt time.Time,
) error {
	const query = `
		UPDATE sessions
		SET revoked_at = $2
		WHERE token_hash = $1
			AND revoked_at IS NULL
	`

	if _, err := r.db.ExecContext(
		ctx,
		query,
		tokenHash,
		revokedAt,
	); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	return nil
}
