package domain

import (
	"time"

	"github.com/google/uuid"
)

type ItemStatus string

const (
	ItemPending   ItemStatus = "pending"
	ItemPurchased ItemStatus = "purchased"
)

type ShoppingItem struct {
	ID          uuid.UUID
	ListID      uuid.UUID
	Description string
	Quantity    int
	Status      ItemStatus

	CreatedAt time.Time
	UpdatedAt time.Time
}
