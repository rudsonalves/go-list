package httphandler

import (
	"net/http"

	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

type AppHandler func(
	w http.ResponseWriter,
	r *http.Request,
) error

func Handle(fn AppHandler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := fn(w, r); err != nil {
			handleError(w, r, err)
			return
		}
	})
}

func statusFromCode(code string) int {
	switch code {
	case sharederrors.ErrCodeBadRequest:
		return http.StatusBadRequest
	case sharederrors.ErrCodeUnauthorized:
		return http.StatusUnauthorized
	case sharederrors.ErrCodeForbidden:
		return http.StatusForbidden
	case sharederrors.ErrCodeNotFound:
		return http.StatusNotFound
	case sharederrors.ErrCodeConflict:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
