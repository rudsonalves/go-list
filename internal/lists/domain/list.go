package domain

import (
	"time"

	"github.com/google/uuid"
)

type ShoppingList struct {
	ID        uuid.UUID
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
