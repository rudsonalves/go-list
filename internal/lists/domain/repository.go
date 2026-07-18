package domain

import (
	"context"

	"github.com/google/uuid"
)

type ListRepository interface {
	Create(
		ctx context.Context,
		ownerID uuid.UUID,
		name string,
	) (ShoppingList, error)

	FindByID(
		ctx context.Context,
		id uuid.UUID,
	) (ShoppingList, error)
}
