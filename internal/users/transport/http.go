package transport

import (
	"encoding/json"
	"net/http"

	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	httpresponse "github.com/rudsonalves/go-list/internal/shared/http/response"
	"github.com/rudsonalves/go-list/internal/users/application"
)

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(
	w http.ResponseWriter,
	r *http.Request,
) error {
	var request RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return sharederrors.NewBadRequest("invalid request body", err)
	}

	user, err := h.service.Register(
		r.Context(),
		application.RegisterInput{
			Name:     request.Name,
			Email:    request.Email,
			Password: request.Password,
		},
	)
	if err != nil {
		return err
	}

	return httpresponse.WriteData(
		w,
		http.StatusCreated,
		UserResponse{
			ID:    user.ID.String(),
			Name:  user.Name,
			Email: user.Email,
		},
	)
}
