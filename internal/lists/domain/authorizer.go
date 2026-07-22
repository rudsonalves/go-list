package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

type Authorizer struct {
	memberships MembershipRepository
}

func NewAuthorizer(
	memberships MembershipRepository,
) *Authorizer {
	return &Authorizer{memberships: memberships}
}

func (a *Authorizer) Authorize(
	ctx context.Context,
	userID uuid.UUID,
	listID uuid.UUID,
	permission Permission,
) (Membership, error) {
	membership, err := a.memberships.Find(
		ctx,
		listID,
		userID,
	)
	if errors.Is(err, ErrMembershipNotFound) {
		return Membership{}, ErrPermissionDenied
	}
	if err != nil {
		return Membership{}, err
	}

	if !Allow(membership.Role, permission) {
		return Membership{}, ErrPermissionDenied
	}

	return membership, nil
}
