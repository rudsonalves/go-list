package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/items/domain"
)

type SQLItemRepository struct {
	db *sql.DB
}

func NewSQLItemRepository(db *sql.DB) *SQLItemRepository {
	return &SQLItemRepository{db: db}
}

var _ domain.ItemRepository = (*SQLItemRepository)(nil)

func (r *SQLItemRepository) Create(
	ctx context.Context,
	listID uuid.UUID,
	description string,
	quantity int,
) (domain.ShoppingItem, error) {
	item := domain.ShoppingItem{
		ID:          uuid.New(),
		ListID:      listID,
		Description: description,
		Quantity:    quantity,
		Status:      domain.ItemPending,
	}

	const query = `
	    INSERT INTO shopping_items (
			id, list_id, description, quantity
		)
			VALUES ($1, $2, $3, $4)
			RETURNING status, created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		item.ID,
		item.ListID,
		item.Description,
		item.Quantity,
	).Scan(
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return domain.ShoppingItem{}, fmt.Errorf(
			"insert item: %w",
			err,
		)
	}

	return item, nil
}

func (r *SQLItemRepository) ListByList(
	ctx context.Context,
	listID uuid.UUID,
) ([]domain.ShoppingItem, error) {
	const query = `
		SELECT 
			id, list_id, description, quantity, status, 
			created_at, updated_at
		FROM shopping_items
		WHERE list_id = $1
		ORDER BY created_at, id
	`

	rows, err := r.db.QueryContext(ctx, query, listID)
	if err != nil {
		return nil, fmt.Errorf(
			"list items by list: %w",
			translateItemError(err),
		)
	}
	defer rows.Close()

	var items []domain.ShoppingItem
	for rows.Next() {
		var item domain.ShoppingItem
		if err := rows.Scan(
			&item.ID,
			&item.ListID,
			&item.Description,
			&item.Quantity,
			&item.Status,
			&item.CreatedAt,
			&item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf(
				"scan item: %w",
				translateItemError(err),
			)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate items: %w",
			translateItemError(err),
		)
	}

	return items, nil
}

func (r *SQLItemRepository) Update(
	ctx context.Context,
	id uuid.UUID,
	description string,
	quantity int,
	status domain.ItemStatus,
) (domain.ShoppingItem, error) {
	item := domain.ShoppingItem{ID: id}

	const query = `
		UPDATE shopping_items
		SET description = $2, 
			quantity = $3,
			status = $4,
			updated_at = NOW()
		WHERE id = $1
		RETURNING
			list_id, description, quantity, status,
			created_at, updated_at
	`

	err := r.db.QueryRowContext(
		ctx,
		query,
		item.ID,
		description,
		quantity,
		status,
	).Scan(
		&item.ListID,
		&item.Description,
		&item.Quantity,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if err != nil {
		return domain.ShoppingItem{}, fmt.Errorf(
			"update item %s: %w",
			id,
			translateItemError(err),
		)
	}

	return item, nil
}

func (r *SQLItemRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	const query = `
		DELETE FROM shopping_items
		WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf(
			"delete item %s: %w",
			id,
			translateItemError(err),
		)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"check rows affected for item %s: %w",
			id,
			translateItemError(err),
		)
	}

	if rowsAffected == 0 {
		return domain.ErrItemNotFound
	}

	return nil
}

func (r *SQLItemRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.ShoppingItem, error) {
	const query = `
		SELECT
			id, list_id, description, quantity, status,
			created_at, updated_at
		FROM shopping_items
		WHERE id = $1
	`

	var item domain.ShoppingItem
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&item.ID,
		&item.ListID,
		&item.Description,
		&item.Quantity,
		&item.Status,
		&item.CreatedAt,
		&item.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ShoppingItem{}, domain.ErrItemNotFound
	}
	if err != nil {
		return domain.ShoppingItem{}, fmt.Errorf(
			"consultar item %s: %w",
			id,
			err,
		)
	}

	return item, nil
}

func translateItemError(err error) error {
	if err == sql.ErrNoRows {
		return domain.ErrItemNotFound
	}
	return err
}
