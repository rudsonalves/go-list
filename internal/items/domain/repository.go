package domain

import (
	"context"

	"github.com/google/uuid"
)

type ItemRepository interface {
	Create(
		ctx context.Context,
		listID uuid.UUID,
		userID uuid.UUID,
		name string,
	) (ShoppingItem, error)

	ListByList(
		ctx context.Context,
		listID uuid.UUID,
	) ([]ShoppingItem, error)

	Update(
		ctx context.Context,
		id uuid.UUID,
		decription string,
		quantity int,
		status ItemStatus,
	) (ShoppingItem, error)

	Delete(
		ctx context.Context,
		id uuid.UUID,
	) error
}
