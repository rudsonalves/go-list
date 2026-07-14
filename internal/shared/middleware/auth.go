package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	httpresponse "github.com/rudsonalves/go-list/internal/shared/http/response"
)

type authContextKey struct{}

var authenticatedUserKey = authContextKey{}

type AuthenticatedUser struct {
	ID    string
	Email string
}

func bearerToken(r *http.Request) (string, bool) {
	authorization := r.Header.Get("Authorization")
	if authorization == "" {
		return "", false
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(authorization, prefix) {
		return "", false
	}

	token := strings.TrimSpace(strings.TrimPrefix(authorization, prefix))
	if token == "" {
		return "", false
	}

	return token, true
}

func findUserByToken(token string) (*AuthenticatedUser, error) {
	if token != "abc123" {
		return nil, errors.New("token inválido")
	}

	return &AuthenticatedUser{
		ID:    "1234qwer",
		Email: "maria@mock.com",
	}, nil
}

func CurrentUser(r *http.Request) (*AuthenticatedUser, bool) {
	user, ok := r.Context().Value(authenticatedUserKey).(*AuthenticatedUser)
	return user, ok
}

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			w.Header().Set("WWW-Authenticate", "Bearer")
			httpresponse.WriteError(
				w, http.StatusUnauthorized,
				sharederrors.ErrCodeUnauthorized,
				"Não autorizado.",
				GetRequestID(r),
				nil,
			)
			return
		}

		user, err := findUserByToken(token)
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			httpresponse.WriteError(
				w, http.StatusUnauthorized,
				sharederrors.ErrCodeUnauthorized,
				"Não autorizado.",
				GetRequestID(r),
				nil,
			)
			return
		}

		ctx := context.WithValue(r.Context(), authenticatedUserKey, user)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}
