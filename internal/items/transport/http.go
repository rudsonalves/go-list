package transport

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"

	"github.com/google/uuid"
	itemsapp "github.com/rudsonalves/go-list/internal/items/application"
	itemsdomain "github.com/rudsonalves/go-list/internal/items/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
	httpresponse "github.com/rudsonalves/go-list/internal/shared/http/response"
)

type ItemService interface {
	Create(
		ctx context.Context,
		userID uuid.UUID,
		listID uuid.UUID,
		description string,
		quantity int,
	) (itemsdomain.ShoppingItem, error)

	Update(
		ctx context.Context,
		userID uuid.UUID,
		itemID uuid.UUID,
		input itemsapp.UpdateItemInput,
	) (itemsdomain.ShoppingItem, error)
}

type Handler struct {
	service ItemService
}

func NewHandler(service ItemService) *Handler {
	return &Handler{service: service}
}

type CreateItemRequest struct {
	Description string `json:"description"`
	Quantity    int    `json:"quantity"`
}

type UpdateItemRequest struct {
	Description string                 `json:"description"`
	Quantity    int                    `json:"quantity"`
	Status      itemsdomain.ItemStatus `json:"status"`
}

type ItemResponse struct {
	ID          uuid.UUID              `json:"id"`
	ListID      uuid.UUID              `json:"list_id"`
	Description string                 `json:"description"`
	Quantity    int                    `json:"quantity"`
	Status      itemsdomain.ItemStatus `json:"status"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

func newItemResponse(item itemsdomain.ShoppingItem) ItemResponse {
	return ItemResponse{
		ID:          item.ID,
		ListID:      item.ListID,
		Description: item.Description,
		Quantity:    item.Quantity,
		Status:      item.Status,
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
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

	listID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return sharederrors.NewBadRequest(
			"invalid list ID",
			err,
		)
	}

	var request CreateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return sharederrors.NewBadRequest(
			"invalid request body",
			err,
		)
	}

	item, err := h.service.Create(
		r.Context(),
		user.ID,
		listID,
		request.Description,
		request.Quantity,
	)
	if err != nil {
		return err
	}

	return httpresponse.WriteData(
		w,
		http.StatusCreated,
		newItemResponse(item),
	)
}

func (h *Handler) Update(
	w http.ResponseWriter,
	r *http.Request,
) error {
	user, err := authtransport.RequireCurrentUser(r.Context())
	if err != nil {
		return err
	}

	itemID, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return sharederrors.NewBadRequest(
			"invalid item ID",
			err,
		)
	}

	var request UpdateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		return sharederrors.NewBadRequest(
			"invalid request body",
			err,
		)
	}

	item, err := h.service.Update(
		r.Context(),
		user.ID,
		itemID,
		itemsapp.UpdateItemInput{
			Description: request.Description,
			Quantity:    request.Quantity,
			Status:      request.Status,
		},
	)
	if err != nil {
		return err
	}

	return httpresponse.WriteData(
		w,
		http.StatusOK,
		newItemResponse(item),
	)
}
