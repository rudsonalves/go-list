package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Session struct {
	UserID    uuid.UUID
	CreatedAt time.Time
	ExpiresAt time.Time
	RevokedAt *time.Time
}

type CreateSessionDTO struct {
	TokenHash []byte
	UserID    uuid.UUID
	ExpiresAt time.Time
}

type SessionRepository interface {
	Create(
		ctx context.Context,
		input CreateSessionDTO,
	) (Session, error)

	FindActive(
		ctx context.Context,
		tokenHash []byte,
		now time.Time,
	) (Session, error)

	Revoke(
		ctx context.Context,
		tokenHash []byte,
		revokedAt time.Time,
	) error
}
