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

	Update(
		ctx context.Context,
		id uuid.UUID,
		name string,
	) (ShoppingList, error)

	Delete(
		ctx context.Context,
		id uuid.UUID,
	) error

	ListByMember(
		ctx context.Context,
		userID uuid.UUID,
	) ([]ShoppingList, error)
}

type MembershipRepository interface {
	Find(
		ctx context.Context,
		listID uuid.UUID,
		userID uuid.UUID,
	) (Membership, error)
}
