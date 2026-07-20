package transport

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/rudsonalves/go-list/internal/auth/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	httpresponse "github.com/rudsonalves/go-list/internal/shared/http/response"
	"github.com/rudsonalves/go-list/internal/shared/middleware"
)

type SessionValidator interface {
	ValidateSession(
		ctx context.Context,
		token string,
	) (domain.Session, error)
}

func SessionAuth(
	sessions SessionValidator,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		cookie, err := r.Cookie("golist_session")
		if err != nil || cookie.Value == "" {
			writeUnauthorized(w, r)
			return
		}

		session, err := sessions.ValidateSession(
			r.Context(),
			cookie.Value,
		)
		if errors.Is(err, domain.ErrSessionNotFound) {
			writeUnauthorized(w, r)
			return
		}
		if err != nil {
			writeInternalError(w, r, err)
			return
		}

		user := AuthenticatedUser{ID: session.UserID}
		ctx := withAuthenticatedUser(r.Context(), user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func writeUnauthorized(
	w http.ResponseWriter,
	r *http.Request,
) {
	httpresponse.WriteError(
		w,
		http.StatusUnauthorized,
		sharederrors.ErrCodeUnauthorized,
		"Unauthorized",
		middleware.GetRequestID(r),
		nil,
	)
}

func writeInternalError(
	w http.ResponseWriter,
	r *http.Request,
	err error,
) {
	requestID := middleware.GetRequestID(r)
	log.Printf(
		"unexpected error: request_id=%s error=%v",
		requestID,
		err,
	)

	httpresponse.WriteError(
		w,
		http.StatusInternalServerError,
		sharederrors.ErrCodeInternalError,
		"Internal server error.",
		requestID,
		nil,
	)
}
