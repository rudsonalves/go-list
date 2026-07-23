package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/rudsonalves/go-list/internal/users/domain"
)

type SQLUserRepository struct {
	db *sql.DB
}

func NewSQLUserRepository(db *sql.DB) *SQLUserRepository {
	return &SQLUserRepository{db: db}
}

var _ domain.UserRepository = (*SQLUserRepository)(nil)

func (s *SQLUserRepository) Create(
	ctx context.Context,
	input domain.CreateUserDTO,
) (domain.User, error) {
	user := domain.User{
		ID:           uuid.New(),
		Name:         input.Name,
		Email:        input.Email,
		PasswordHash: input.PasswordHash,
	}

	const query = `
		INSERT INTO users (id, name, email, password_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING created_at, updated_at
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		user.ID,
		user.Name,
		user.Email,
		user.PasswordHash,
	).Scan(
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		return domain.User{}, fmt.Errorf(
			"insert user: %w",
			translateUserError(err),
		)
	}

	return user, nil
}

func (s *SQLUserRepository) FindByID(
	ctx context.Context,
	id uuid.UUID,
) (domain.User, error) {
	const query = `
		SELECT 
			id, 
			name, 
			email, 
			COALESCE(password_hash, '') AS password_hash, 
			created_at, 
			updated_at
		FROM users
		WHERE id = $1
	`

	var user domain.User
	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, fmt.Errorf(
			"user %s not found: %w",
			id,
			translateUserError(err),
		)
	}
	if err != nil {
		return domain.User{}, fmt.Errorf(
			"query user by id %s: %w",
			id,
			translateUserError(err),
		)
	}

	return user, nil
}

func (s *SQLUserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (domain.User, error) {
	const query = `
		SELECT 
			id, 
			name, 
			email,
			COALESCE(password_hash, '') AS password_hash, 
			created_at, 
			updated_at
		FROM users
		WHERE email = $1
	`

	var user domain.User
	err := s.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, fmt.Errorf(
			"user %s not found: %w",
			email,
			translateUserError(err),
		)
	}
	if err != nil {
		return domain.User{}, fmt.Errorf(
			"query user by email %s: %w",
			email,
			translateUserError(err),
		)
	}

	return user, nil
}

func (s *SQLUserRepository) List(
	ctx context.Context,
) ([]domain.User, error) {
	const query = `
		SELECT id, name, email, created_at, updated_at
		FROM users
		ORDER BY created_at, id
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf(
			"query users: %w",
			translateUserError(err),
		)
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
			return nil, fmt.Errorf(
				"scan user: %w",
				translateUserError(err),
			)
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"iterate users: %w",
			translateUserError(err),
		)
	}

	return users, nil
}

func (s *SQLUserRepository) Update(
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
			translateUserError(err),
		)
	}
	if err != nil {
		return domain.User{}, fmt.Errorf(
			"update user %s: %w",
			id,
			translateUserError(err),
		)
	}

	return user, nil
}

func (s *SQLUserRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	const query = `
		DELETE FROM users
		WHERE id = $1
	`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf(
			"delete user %s: %w",
			id,
			translateUserError(err),
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"delete user %s: %w",
			id,
			translateUserError(err),
		)
	}
	if affected == 0 {
		return fmt.Errorf(
			"user %s not found: %w",
			id,
			domain.ErrUserNotFound,
		)
	}

	return nil
}

func translateUserError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrUserNotFound
	}

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "users_email_unique" {
		return domain.ErrEmailAlreadyExists
	}

	return fmt.Errorf("access users: %w", err)
}
