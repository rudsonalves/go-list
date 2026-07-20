package transport

import (
	"context"

	"github.com/google/uuid"
)

type AuthenticatedUser struct {
	ID uuid.UUID
}

type authenticatedUserKey struct{}

func withAuthenticatedUser(
	ctx context.Context,
	user AuthenticatedUser,
) context.Context {
	return context.WithValue(
		ctx,
		authenticatedUserKey{},
		user,
	)
}
