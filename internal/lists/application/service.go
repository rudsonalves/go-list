package application

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/lists/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

type ListService struct {
	lists      domain.ListRepository
	authorizer *domain.Authorizer
}

type UpdateListInput struct {
	Name *string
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
	name, err := normalizeListName(name)
	if err != nil {
		return domain.ShoppingList{}, err
	}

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

	return s.findByID(ctx, listID)
}

func (s *ListService) Update(
	ctx context.Context,
	userID uuid.UUID,
	listID uuid.UUID,
	input UpdateListInput,
) (domain.ShoppingList, error) {
	if err := CheckAuthorization(
		ctx,
		s.authorizer,
		userID,
		listID,
		domain.PermissionListUpdate,
	); err != nil {
		return domain.ShoppingList{}, err
	}

	if input.Name == nil {
		return s.findByID(ctx, listID)
	}

	name, err := normalizeListName(*input.Name)
	if err != nil {
		return domain.ShoppingList{}, err
	}

	list, err := s.lists.Update(ctx, listID, name)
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

func (s *ListService) Delete(
	ctx context.Context,
	userID uuid.UUID,
	listID uuid.UUID,
) error {
	if err := CheckAuthorization(
		ctx,
		s.authorizer,
		userID,
		listID,
		domain.PermissionListDelete,
	); err != nil {
		return err
	}

	err := s.lists.Delete(ctx, listID)
	if errors.Is(err, domain.ErrListNotFound) {
		return sharederrors.NewNotFound(
			"Lista não encontrada.",
			err,
		)
	}

	return err
}

func (s *ListService) List(
	ctx context.Context,
	userID uuid.UUID,
) ([]domain.ShoppingList, error) {
	return s.lists.ListByMember(ctx, userID)
}

func (s *ListService) findByID(
	ctx context.Context,
	listID uuid.UUID,
) (domain.ShoppingList, error) {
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

// normalizeListName trims whitespace from the list name and checks if
// it's empty.
func normalizeListName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", sharederrors.NewValidation(
			"invalid input",
			[]sharederrors.FieldViolation{
				{
					Field:   "name",
					Message: "name is required",
				},
			},
		)
	}

	return name, nil
}
