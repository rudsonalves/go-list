package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/lists/domain"
)

type SQLMembershipRepository struct {
	db *sql.DB
}

var _ domain.MembershipRepository = (*SQLMembershipRepository)(nil)

func NewSQLMembershipRepository(
	db *sql.DB,
) *SQLMembershipRepository {
	return &SQLMembershipRepository{db: db}
}

func (r *SQLMembershipRepository) Find(
	ctx context.Context,
	listID uuid.UUID,
	userID uuid.UUID,
) (domain.Membership, error) {
	const query = `
		SELECT id, list_id, user_id, role, created_at
			FROM memberships
			WHERE list_id = $1 AND user_id = $2
	`
	var membership domain.Membership
	err := r.db.QueryRowContext(
		ctx,
		query,
		listID,
		userID,
	).Scan(
		&membership.ID,
		&membership.ListID,
		&membership.UserID,
		&membership.Role,
		&membership.CreatedAt,
	)
	if err != nil {
		return domain.Membership{}, fmt.Errorf(
			"find membership for list %s and user %s: %w",
			listID,
			userID,
			translateMembershipError(err),
		)
	}

	return membership, nil
}

func translateMembershipError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrMembershipNotFound
	}

	return err
}
