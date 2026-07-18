package domain

import (
	"time"

	"github.com/google/uuid"
)

type MembershipRole string

const (
	RoleOwner  MembershipRole = "owner"
	RoleEditor MembershipRole = "editor"
	RoleViewer MembershipRole = "viewer"
)

type Membership struct {
	ID     uuid.UUID
	ListID uuid.UUID
	UserID uuid.UUID

	Role MembershipRole

	CreatedAt time.Time
}
