package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/lists/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

type ListService struct {
	lists      domain.ListRepository
	authorizer *domain.Authorizer
}

func NewListService(
	lists domain.ListRepository,
	authorizer *domain.Authorizer,
) *ListService {
	return &ListService{
		lists:      lists,
		authorizer: authorizer,
	}
}

func (s *ListService) Create(
	ctx context.Context,
	userID uuid.UUID,
	name string,
) (domain.ShoppingList, error) {
	return s.lists.Create(
		ctx,
		userID,
		name,
	)
}

func (s *ListService) Get(
	ctx context.Context,
	userID uuid.UUID,
	listID uuid.UUID,
) (domain.ShoppingList, error) {
	if err := CheckAuthorization(
		ctx,
		s.authorizer,
		userID,
		listID,
		domain.PermissionListRead,
	); err != nil {
		return domain.ShoppingList{}, err
	}

	list, err := s.lists.FindByID(ctx, listID)
	if errors.Is(err, domain.ErrListNotFound) {
		return domain.ShoppingList{},
			sharederrors.NewNotFound(
				"Lista não encontrada.",
				err,
			)
	}
	if err != nil {
		return domain.ShoppingList{}, err
	}

	return list, nil
}

func (s *ListService) List(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.ShoppingList, error) {
	return s.lists.ListByMember(ctx, userID)
}
