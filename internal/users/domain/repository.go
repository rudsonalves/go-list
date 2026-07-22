package domain

import (
	"context"

	"github.com/google/uuid"
)

type CreateUseDTO struct {
	Name         string
	Email        string
	PasswordHash string
}

type UserRepository interface {
	Create(
		ctx context.Context,
		input CreateUseDTO,
	) (User, error)

	FindByID(
		ctx context.Context,
		id uuid.UUID,
	) (User, error)

	FindByEmail(
		ctx context.Context,
		email string,
	) (User, error)
}
