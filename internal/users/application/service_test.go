package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	"github.com/rudsonalves/go-list/internal/users/domain"
)

func TestServiceRegister(t *testing.T) {
	t.Run("registers user with normalized input", func(t *testing.T) {
		repo := &stubUserRepository{}
		hasher := &stubPasswordHasher{hash: "hashed-password"}
		svc := NewService(repo, hasher)

		created := domain.User{
			ID:           uuid.MustParse("9764ef1d-ae2e-4ba2-a92a-d81a7d4894aa"),
			Name:         "Ada Lovelace",
			Email:        "ada@example.com",
			PasswordHash: "hashed-password",
			CreatedAt:    time.Date(2026, time.July, 20, 10, 0, 0, 0, time.UTC),
			UpdatedAt:    time.Date(2026, time.July, 20, 10, 0, 0, 0, time.UTC),
		}
		repo.createResult = created

		user, err := svc.Register(context.Background(), RegisterInput{
			Name:     "  Ada Lovelace  ",
			Email:    "  ADA@EXAMPLE.COM ",
			Password: "secure123",
		})
		if err != nil {
			t.Fatalf("Register() error = %v", err)
		}
		if user != created {
			t.Fatalf("Register() user = %#v", user)
		}
		if hasher.hashInput != "secure123" {
			t.Fatalf("Hash() input = %q", hasher.hashInput)
		}
		if repo.createInput.Name != "Ada Lovelace" {
			t.Fatalf("Create() name = %q", repo.createInput.Name)
		}
		if repo.createInput.Email != "ada@example.com" {
			t.Fatalf("Create() email = %q", repo.createInput.Email)
		}
		if repo.createInput.PasswordHash != "hashed-password" {
			t.Fatalf("Create() password hash = %q", repo.createInput.PasswordHash)
		}
	})

	t.Run("returns validation error for invalid input", func(t *testing.T) {
		repo := &stubUserRepository{}
		hasher := &stubPasswordHasher{}
		svc := NewService(repo, hasher)

		_, err := svc.Register(context.Background(), RegisterInput{
			Name:     " ",
			Email:    "not-an-email",
			Password: "short",
		})
		if err == nil {
			t.Fatal("expected validation error, got nil")
		}

		var appErr *sharederrors.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("error type = %T, want *AppError", err)
		}
		if appErr.Code != sharederrors.ErrCodeBadRequest {
			t.Fatalf("validation code = %q", appErr.Code)
		}
		if len(appErr.Violations) != 3 {
			t.Fatalf("violations = %#v", appErr.Violations)
		}
		if hasher.hashInput != "" {
			t.Fatal("hash should not be called on invalid input")
		}
		if repo.createCalled {
			t.Fatal("repository create should not be called on invalid input")
		}
	})

	t.Run("returns hasher error", func(t *testing.T) {
		repo := &stubUserRepository{}
		hashErr := errors.New("hash failed")
		hasher := &stubPasswordHasher{err: hashErr}
		svc := NewService(repo, hasher)

		_, err := svc.Register(context.Background(), RegisterInput{
			Name:     "Ada Lovelace",
			Email:    "ada@example.com",
			Password: "secure123",
		})
		if !errors.Is(err, hashErr) {
			t.Fatalf("error %v does not wrap %v", err, hashErr)
		}
		if repo.createCalled {
			t.Fatal("repository create should not be called when hash fails")
		}
	})

	t.Run("maps duplicate email to conflict", func(t *testing.T) {
		repo := &stubUserRepository{createErr: domain.ErrEmailAlreadyExists}
		hasher := &stubPasswordHasher{hash: "hashed-password"}
		svc := NewService(repo, hasher)

		_, err := svc.Register(context.Background(), RegisterInput{
			Name:     "Ada Lovelace",
			Email:    "ada@example.com",
			Password: "secure123",
		})

		var appErr *sharederrors.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("error type = %T, want *AppError", err)
		}
		if appErr.Code != sharederrors.ErrCodeConflict {
			t.Fatalf("conflict code = %q", appErr.Code)
		}
		if !errors.Is(err, domain.ErrEmailAlreadyExists) {
			t.Fatalf("error %v does not wrap %v", err, domain.ErrEmailAlreadyExists)
		}
	})

	t.Run("returns repository error", func(t *testing.T) {
		repoErr := errors.New("database unavailable")
		repo := &stubUserRepository{createErr: repoErr}
		hasher := &stubPasswordHasher{hash: "hashed-password"}
		svc := NewService(repo, hasher)

		_, err := svc.Register(context.Background(), RegisterInput{
			Name:     "Ada Lovelace",
			Email:    "ada@example.com",
			Password: "secure123",
		})
		if !errors.Is(err, repoErr) {
			t.Fatalf("error %v does not wrap %v", err, repoErr)
		}
	})
}

func TestValidateRegistration(t *testing.T) {
	t.Run("accepts valid registration", func(t *testing.T) {
		violations := validateRegistration("Ada", "ada@example.com", "secure123")
		if len(violations) != 0 {
			t.Fatalf("violations = %#v", violations)
		}
	})

	t.Run("rejects password over 72 chars", func(t *testing.T) {
		password := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
		violations := validateRegistration("Ada", "ada@example.com", password)
		if len(violations) != 1 {
			t.Fatalf("violations = %#v", violations)
		}
		if violations[0].Field != "password" {
			t.Fatalf("field = %q", violations[0].Field)
		}
	})
}

type stubUserRepository struct {
	createInput  domain.CreateUseDTO
	createCalled bool
	createResult domain.User
	createErr    error
}

func (s *stubUserRepository) Create(_ context.Context, input domain.CreateUseDTO) (domain.User, error) {
	s.createCalled = true
	s.createInput = input
	if s.createErr != nil {
		return domain.User{}, s.createErr
	}
	return s.createResult, nil
}

func (s *stubUserRepository) FindByID(_ context.Context, _ uuid.UUID) (domain.User, error) {
	return domain.User{}, errors.New("not implemented")
}

func (s *stubUserRepository) FindByEmail(_ context.Context, _ string) (domain.User, error) {
	return domain.User{}, errors.New("not implemented")
}

type stubPasswordHasher struct {
	hashInput string
	hash      string
	err       error
}

func (s *stubPasswordHasher) Hash(password string) (string, error) {
	s.hashInput = password
	if s.err != nil {
		return "", s.err
	}
	return s.hash, nil
}

func (s *stubPasswordHasher) Compare(_, _ string) error {
	return nil
}
