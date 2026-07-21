package transport

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/rudsonalves/go-list/internal/auth/application"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	httpresponse "github.com/rudsonalves/go-list/internal/shared/http/response"
)

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	ClientID string `json:"client_id"`
}

type LoginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int64  `json:"expires_in"`
}

type Handler struct {
	service *application.AuthService
}

func NewHandler(service *application.AuthService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Login(
	w http.ResponseWriter,
	r *http.Request,
) error {
	var request LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return sharederrors.NewBadRequest(
			"invalid request body",
			err,
		)
	}

	result, err := h.service.Login(
		r.Context(),
		request.Email,
		request.Password,
		request.ClientID,
	)
	if err != nil {
		return err
	}

	expiresIn := max(
		int64(time.Until(result.ExpiresAt).Seconds()),
		0,
	)

	return httpresponse.WriteData(
		w,
		http.StatusOK,
		LoginResponse{
			AccessToken: result.AccessToken,
			TokenType:   "Bearer",
			ExpiresIn:   expiresIn,
		},
	)
}
