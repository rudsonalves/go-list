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

func (s *SQLListRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	name string,
) (domain.ShoppingList, error) {
	const query = `
		UPDATE shopping_lists
			SET name = $2, updated_at = NOW()
			WHERE id = $1
			RETURNING id, name, created_at, updated_at
	`

	var list domain.ShoppingList
	err := s.db.QueryRowContext(ctx, query, id, name).Scan(
		&list.ID,
		&list.Name,
		&list.CreatedAt,
		&list.UpdatedAt,
	)
	if err != nil {
		return domain.ShoppingList{}, fmt.Errorf(
			"update list %s: %w",
			id,
			translateListError(err),
		)
	}

	return list, nil
}

func (s *SQLListRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	const query = `
		DELETE FROM shopping_lists
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf(
			"delete list %s: %w",
			id,
			translateListError(err),
		)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"check rows affected for list %s: %w",
			id,
			translateListError(err),
		)
	}

	if rowsAffected == 0 {
		return domain.ErrListNotFound
	}

	return nil
}

func (s *SQLListRepository) ListByMember(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.ShoppingList, error) {
	const query = `
		SELECT l.id, l.name, l.created_at, l.updated_at
			FROM shopping_lists AS l
			JOIN memberships AS m ON m.list_id = l.id
			WHERE m.user_id = $1
			ORDER BY l.created_at, l.id
	`

	rows, err := s.db.QueryContext(
		ctx,
		query,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"list lists for member %s: %w",
			userID,
			err,
		)
	}
	defer rows.Close()

	var lists []domain.ShoppingList
	for rows.Next() {
		var list domain.ShoppingList
		if err := rows.Scan(
			&list.ID,
			&list.Name,
			&list.CreatedAt,
			&list.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf(
				"scan list for member %s: %w",
				userID,
				err,
			)
		}

		lists = append(lists, list)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate lists for member %s: %w",
			userID,
			err,
		)
	}

	return lists, nil
}

func translateListError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrListNotFound
	}

	return fmt.Errorf("access lists: %w", err)
}
