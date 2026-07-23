package application

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	"github.com/rudsonalves/go-list/internal/users/domain"
)

type Service struct {
	users     domain.UserRepository
	passwords domain.PasswordHasher
}

func NewService(
	users domain.UserRepository,
	passwords domain.PasswordHasher,
) *Service {
	return &Service{
		users:     users,
		passwords: passwords,
	}
}

var ErrInvalidCredentials = errors.New(
	"invalid credentials",
)

func (s *Service) Authenticate(
	ctx context.Context,
	email string,
	password string,
) (domain.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.users.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, ErrInvalidCredentials
	}
	if err != nil {
		return domain.User{}, err
	}

	err = s.passwords.Compare(user.PasswordHash, password)
	if err != nil {
		return domain.User{}, ErrInvalidCredentials
	}

	return user, nil
}

type RegisterInput struct {
	Name     string
	Email    string
	Password string
}

func (s *Service) Register(
	ctx context.Context,
	input RegisterInput,
) (domain.User, error) {
	name := strings.TrimSpace(input.Name)
	email := strings.ToLower(strings.TrimSpace(input.Email))

	violations := validateRegistration(
		name,
		email,
		input.Password,
	)
	if len(violations) > 0 {
		return domain.User{}, sharederrors.NewValidation(
			"invalid input",
			violations,
		)
	}

	passwordHash, err := s.passwords.Hash(input.Password)
	if err != nil {
		return domain.User{}, err
	}

	user, err := s.users.Create(ctx, domain.CreateUserDTO{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
	})
	if errors.Is(err, domain.ErrEmailAlreadyExists) {
		return domain.User{}, sharederrors.NewConflict(
			"email already exists",
			err,
		)
	}
	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}

func validateRegistration(
	name string,
	email string,
	password string,
) []sharederrors.FieldViolation {
	violations := []sharederrors.FieldViolation{}

	if name == "" {
		violations = append(
			violations,
			sharederrors.FieldViolation{
				Field:   "name",
				Message: "name is required",
			},
		)
	}

	if email == "" {
		violations = append(
			violations,
			sharederrors.FieldViolation{
				Field:   "email",
				Message: "email is required",
			},
		)
	} else if address, err := mail.ParseAddress(email); err != nil || address.Address != email {
		violations = append(
			violations,
			sharederrors.FieldViolation{
				Field:   "email",
				Message: "invalid email format",
			},
		)
	}

	if len(password) < 8 {
		violations = append(
			violations,
			sharederrors.FieldViolation{
				Field:   "password",
				Message: "password must be at least 8 characters",
			},
		)
	} else if len(password) > 72 {
		violations = append(
			violations,
			sharederrors.FieldViolation{
				Field:   "password",
				Message: "password must be at most 72 characters",
			},
		)
	}

	return violations
}
