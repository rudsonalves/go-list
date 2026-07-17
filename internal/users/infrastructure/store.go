package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/users/domain"
)

type UserStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

func (s *UserStore) Create(
	ctx context.Context,
	name string,
	email string,
) (domain.User, error) {
	user := domain.User{
		ID:    uuid.New(),
		Name:  name,
		Email: email,
	}

	const query = `
		INSERT INTO users (id, name, email)
		VALUES ($1, $2, $3)
		RETURNING created_at, updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		user.ID,
		user.Name,
		user.Email,
	).Scan(
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, fmt.Errorf("insert user: %w", err)
	}

	return user, nil
}

func (s *UserStore) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.User, error) {
	const query = `
		SELECT id, name, email, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user domain.User
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, fmt.Errorf(
			"user %s not found: %w",
			id,
			err,
		)
	}
	if err != nil {
		return domain.User{}, fmt.Errorf(
			"query user by id %s: %w",
			id,
			err,
		)
	}

	return user, nil
}

func (s *UserStore) List(ctx context.Context) ([]domain.User, error) {
	const query = `
		SELECT id, name, email, created_at, updated_at
		FROM users
		ORDER BY created_at, id
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query users: %w", err)
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var user domain.User
		if err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate users: %w", err)
	}

	return users, nil
}

func (s *UserStore) Update(
	ctx context.Context,
	id uuid.UUID,
	name string,
	email string,
) (domain.User, error) {
	const query = `
		UPDATE users
		SET name = $2,
			email = $3,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, email, created_at, updated_at
	`

	var user domain.User
	err := s.db.QueryRowContext(
		ctx,
		query,
		id,
		name,
		email,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, fmt.Errorf(
			"user %s not found: %w",
			id,
			err,
		)
	}
	if err != nil {
		return domain.User{}, fmt.Errorf(
			"update user %s: %w",
			id,
			err,
		)
	}

	return user, nil
}

func (s *UserStore) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	const query = `
		DELETE FROM users
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete user %s: %w", id, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete user %s: %w", id, err)
	}
	if affected == 0 {
		return fmt.Errorf("user %s not found", id)
	}

	return nil
}
