package application

import (
	"context"
	"time"

	"github.com/rudsonalves/go-list/internal/auth/domain"
	userDomain "github.com/rudsonalves/go-list/internal/users/domain"
)

type CredentialAuthenticator interface {
	Authenticate(
		ctx context.Context,
		email string,
		password string,
	) (userDomain.User, error)
}

type SessionService struct {
	auth     CredentialAuthenticator
	session  domain.SessionRepository
	lifetime time.Duration
	now      func() time.Time
}

func (s *SessionService) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {
	user, err := s.auth.Authenticate(ctx, email, password)
	if err != nil {
		return "", err
	}

	token, err := newSessionToken()
	if err != nil {
		return "", err
	}

	hash := sessionTokenHash(token)
	expiresAt := s.now().Add(s.lifetime)
	_, err = s.session.Create(
		ctx,
		domain.CreateSessionDTO{
			TokenHash: hash[:],
			UserID:    user.ID,
			ExpiresAt: expiresAt,
		},
	)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (s *SessionService) ValidateSession(
	ctx context.Context,
	token string,
) (domain.Session, error) {
	hash := sessionTokenHash(token)

	return s.session.FindActive(
		ctx,
		hash[:],
		s.now(),
	)
}

func (s *SessionService) RevokeSession(
	ctx context.Context,
	token string,
) error {
	hash := sessionTokenHash(token)

	return s.session.Revoke(
		ctx,
		hash[:],
		s.now(),
	)
}
