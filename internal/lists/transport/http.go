package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"
	listsdomain "github.com/rudsonalves/go-list/internal/lists/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	httpresponse "github.com/rudsonalves/go-list/internal/shared/http/response"
)

type ListService interface {
	Create(
		ctx context.Context,
		userID uuid.UUID,
		name string,
	) (listsdomain.ShoppingList, error)

	Get(
		ctx context.Context,
		userID uuid.UUID,
		listID uuid.UUID,
	) (listsdomain.ShoppingList, error)

	List(
		ctx context.Context,
		userID uuid.UUID,
	) ([]listsdomain.ShoppingList, error)
}

type Handler struct {
	service ListService
}

func NewHandler(
	service ListService,
) *Handler {
	return &Handler{
		service: service,
	}
}

type CreateListRequest struct {
	Name string `json:"name"`
}

type ListResponse struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newListResponse(
	list listsdomain.ShoppingList,
) ListResponse {
	return ListResponse{
		ID:        list.ID,
		Name:      list.Name,
		CreatedAt: list.CreatedAt,
		UpdatedAt: list.UpdatedAt,
	}
}

func (h *Handler) Create(
	w http.ResponseWriter,
	r *http.Request,
) error {
	user, err := authtransport.RequireCurrentUser(r.Context())
	if err != nil {
		return err
	}

	var request CreateListRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return sharederrors.NewBadRequest(
			"invalid request body",
			err,
		)
	}

	list, err := h.service.Create(
		r.Context(),
		user.ID,
		request.Name,
	)
	if err != nil {
		return err
	}

	return httpresponse.WriteData(
		w,
		http.StatusCreated,
		newListResponse(list),
	)
}

func (h *Handler) Get(
	w http.ResponseWriter,
	r *http.Request,
) error {
	user, err := authtransport.RequireCurrentUser(r.Context())
	if err != nil {
		return err
	}

	listID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return sharederrors.NewBadRequest(
			"invalid list ID",
			err,
		)
	}

	list, err := h.service.Get(
		r.Context(),
		user.ID,
		listID,
	)
	if err != nil {
		return err
	}

	return httpresponse.WriteData(
		w,
		http.StatusOK,
		newListResponse(list),
	)
}

func (h *Handler) List(
	w http.ResponseWriter,
	r *http.Request,
) error {
	user, err := authtransport.RequireCurrentUser(r.Context())
	if err != nil {
		return err
	}

	lists, err := h.service.List(r.Context(), user.ID)
	if err != nil {
		return err
	}

	response := make([]ListResponse, 0, len(lists))
	for _, list := range lists {
		response = append(response, newListResponse(list))
	}

	return httpresponse.WriteData(
		w,
		http.StatusOK,
		response,
	)
}
