package domain

import (
	"context"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, name string, email string) (User, error)

	FindByID(ctx context.Context, id uuid.UUID) (User, error)

	FindByEmail(ctx context.Context, email string) (User, error)
}
