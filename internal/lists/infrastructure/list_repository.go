package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/lists/domain"
)

type SQLListRepository struct {
	db *sql.DB
}

var _ domain.ListRepository = (*SQLListRepository)(nil)

func NewSQLListRepository(db *sql.DB) *SQLListRepository {
	return &SQLListRepository{db: db}
}

func (s *SQLListRepository) Create(
	ctx context.Context,
	ownerID uuid.UUID,
	name string,
) (domain.ShoppingList, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.ShoppingList{}, fmt.Errorf(
			"start list creation: %w",
			err,
		)
	}
	defer tx.Rollback()

	list := domain.ShoppingList{
		ID:   uuid.New(),
		Name: name,
	}

	const insertList = `
		INSERT INTO shopping_lists (id, name)
		VALUES ($1, $2)
		RETURNING created_at, updated_at
	`

	err = tx.QueryRowContext(
		ctx,
		insertList,
		list.ID,
		list.Name,
	).Scan(
		&list.CreatedAt,
		&list.UpdatedAt,
	)
	if err != nil {
		return domain.ShoppingList{}, fmt.Errorf(
			"insert list: %w",
			err,
		)
	}

	const insertOwner = `
		INSERT INTO memberships (
			id,
			list_id,
			user_id,
			role
		)
		VALUES ($1, $2, $3, 'owner')
	`

	_, err = tx.ExecContext(
		ctx,
		insertOwner,
		uuid.New(),
		list.ID,
		ownerID,
	)
	if err != nil {
		return domain.ShoppingList{}, fmt.Errorf(
			"insert list owner: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return domain.ShoppingList{}, fmt.Errorf(
			"commit list creation: %w",
			err,
		)
	}

	return list, nil
}

func (s *SQLListRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.ShoppingList, error) {
	const query = `
		SELECT id, name, created_at, updated_at
		FROM shopping_lists
		WHERE id = $1
	`

	var list domain.ShoppingList
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&list.ID,
		&list.Name,
		&list.CreatedAt,
		&list.UpdatedAt,
	)
	if err != nil {
		return domain.ShoppingList{}, fmt.Errorf(
			"find list %s: %w",
			id,
			translateListError(err),
		)
	}

	return list, nil
}

func translateListError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrListNotFound
	}

	return fmt.Errorf("access lists: %w", err)
}
