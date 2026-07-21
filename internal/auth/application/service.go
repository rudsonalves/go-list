package application

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	authdomain "github.com/rudsonalves/go-list/internal/auth/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	usersApp "github.com/rudsonalves/go-list/internal/users/application"
	userDomain "github.com/rudsonalves/go-list/internal/users/domain"
)

type LoginResult struct {
	AccessToken string
	ExpiresAt   time.Time
}

type CredentialAuthenticator interface {
	Authenticate(
		ctx context.Context,
		email string,
		password string,
	) (userDomain.User, error)
}

type TokenIssuer interface {
	Issue(
		userID uuid.UUID,
		clientID string,
	) (string, time.Time, error)
}

type AuthService struct {
	users  CredentialAuthenticator
	tokens TokenIssuer
}

func NewAuthService(
	users CredentialAuthenticator,
	tokens TokenIssuer,
) *AuthService {
	return &AuthService{
		users:  users,
		tokens: tokens,
	}
}

func (s *AuthService) Login(
	ctx context.Context,
	email string,
	password string,
	clientID string,
) (LoginResult, error) {
	user, err := s.users.Authenticate(
		ctx,
		email,
		password,
	)
	if errors.Is(err, usersApp.ErrInvalidCredentials) {
		return LoginResult{}, sharederrors.NewUnauthorized(
			"invalid email or password",
			err,
		)
	}
	if err != nil {
		return LoginResult{}, err
	}

	accessToken, expiresAt, err := s.tokens.Issue(
		user.ID,
		clientID,
	)
	if errors.Is(err, authdomain.ErrClientNotAllowed) {
		return LoginResult{}, sharederrors.NewUnauthorized(
			"client not allowed",
			err,
		)
	}
	if err != nil {
		return LoginResult{}, fmt.Errorf(
			"issue access token: %w",
			err,
		)
	}

	return LoginResult{
		AccessToken: accessToken,
		ExpiresAt:   expiresAt,
	}, nil
}
