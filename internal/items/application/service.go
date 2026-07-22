package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	itemsdomain "github.com/rudsonalves/go-list/internal/items/domain"
	listsapp "github.com/rudsonalves/go-list/internal/lists/application"
	listsdomain "github.com/rudsonalves/go-list/internal/lists/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

type ItemService struct {
	items      itemsdomain.ItemRepository
	authorizer *listsdomain.Authorizer
}

func NewItemService(
	items itemsdomain.ItemRepository,
	authorizer *listsdomain.Authorizer,
) *ItemService {
	return &ItemService{
		items:      items,
		authorizer: authorizer,
	}
}

type UpdateItemInput struct {
	Description string
	Quantity    int
	Status      itemsdomain.ItemStatus
}

func (s *ItemService) Create(
	ctx context.Context,
	userID uuid.UUID,
	listID uuid.UUID,
	description string,
	quantity int,
) (itemsdomain.ShoppingItem, error) {
	if err := listsapp.CheckAuthorization(
		ctx,
		s.authorizer,
		userID,
		listID,
		listsdomain.PermissionItemCreate,
	); err != nil {
		return itemsdomain.ShoppingItem{}, err
	}

	return s.items.Create(
		ctx,
		listID,
		description,
		quantity,
	)
}

func (s *ItemService) Update(
	ctx context.Context,
	userID uuid.UUID,
	itemID uuid.UUID,
	input UpdateItemInput,
) (itemsdomain.ShoppingItem, error) {
	item, err := s.items.FindByID(ctx, itemID)
	if errors.Is(err, itemsdomain.ErrItemNotFound) {
		return itemsdomain.ShoppingItem{},
			sharederrors.NewNotFound(
				"Item não encontrado.",
				err,
			)
	}
	if err != nil {
		return itemsdomain.ShoppingItem{}, err
	}

	if err := listsapp.CheckAuthorization(
		ctx,
		s.authorizer,
		userID,
		item.ListID,
		listsdomain.PermissionItemUpdate,
	); err != nil {
		return itemsdomain.ShoppingItem{}, err
	}

	return s.items.Update(
		ctx,
		itemID,
		input.Description,
		input.Quantity,
		input.Status,
	)
}
