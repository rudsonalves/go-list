package application

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	itemsdomain "github.com/rudsonalves/go-list/internal/items/domain"
	listsdomain "github.com/rudsonalves/go-list/internal/lists/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

func TestNewItemService(t *testing.T) {
	items := &itemRepositoryStub{}
	authorizer := listsdomain.NewAuthorizer(&membershipRepositoryStub{})
	service := NewItemService(items, authorizer)
	if service == nil || service.items != items || service.authorizer != authorizer {
		t.Fatalf("NewItemService() = %#v", service)
	}
}

func TestItemServiceCreate(t *testing.T) {
	userID, listID := uuid.New(), uuid.New()
	want := itemsdomain.ShoppingItem{ID: uuid.New(), ListID: listID, Description: "Café", Quantity: 2}

	t.Run("allows editor", func(t *testing.T) {
		repository := &itemRepositoryStub{createResult: want}
		service := NewItemService(repository, authorizedAs(listsdomain.RoleEditor))
		got, err := service.Create(context.Background(), userID, listID, "Café", 2)
		if err != nil || got != want {
			t.Fatalf("Create() = (%#v, %v), want (%#v, nil)", got, err, want)
		}
		if repository.createListID != listID || repository.createDescription != "Café" || repository.createQuantity != 2 {
			t.Fatalf("Create() args were not forwarded")
		}
	})

	t.Run("refuses viewer without creating", func(t *testing.T) {
		repository := &itemRepositoryStub{}
		service := NewItemService(repository, authorizedAs(listsdomain.RoleViewer))
		_, err := service.Create(context.Background(), userID, listID, "Café", 2)
		assertAppError(t, err, sharederrors.ErrCodeForbidden, listsdomain.ErrPermissionDenied)
		if repository.createCalls != 0 {
			t.Fatalf("Create() repository calls = %d, want 0", repository.createCalls)
		}
	})

	t.Run("preserves authorization repository error", func(t *testing.T) {
		cause := errors.New("membership query failed")
		repository := &itemRepositoryStub{}
		service := NewItemService(repository, listsdomain.NewAuthorizer(&membershipRepositoryStub{err: cause}))
		if _, err := service.Create(context.Background(), userID, listID, "Café", 2); !errors.Is(err, cause) {
			t.Fatalf("Create() error = %v, want %v", err, cause)
		}
		if repository.createCalls != 0 {
			t.Fatalf("Create() repository calls = %d, want 0", repository.createCalls)
		}
	})

	t.Run("preserves create error", func(t *testing.T) {
		cause := errors.New("insert failed")
		service := NewItemService(&itemRepositoryStub{createErr: cause}, authorizedAs(listsdomain.RoleEditor))
		if _, err := service.Create(context.Background(), userID, listID, "Café", 2); !errors.Is(err, cause) {
			t.Fatalf("Create() error = %v, want %v", err, cause)
		}
	})
}

func TestItemServiceUpdate(t *testing.T) {
	userID, itemID, listID := uuid.New(), uuid.New(), uuid.New()
	stored := itemsdomain.ShoppingItem{ID: itemID, ListID: listID, Description: "Café", Quantity: 1}
	input := UpdateItemInput{Description: "Café moído", Quantity: 2, Status: itemsdomain.ItemPurchased}
	want := itemsdomain.ShoppingItem{ID: itemID, ListID: listID, Description: input.Description, Quantity: input.Quantity, Status: input.Status}

	t.Run("allows editor", func(t *testing.T) {
		repository := &itemRepositoryStub{findResult: stored, updateResult: want}
		service := NewItemService(repository, authorizedAs(listsdomain.RoleEditor))
		got, err := service.Update(context.Background(), userID, itemID, input)
		if err != nil || got != want {
			t.Fatalf("Update() = (%#v, %v), want (%#v, nil)", got, err, want)
		}
		if repository.updateID != itemID || repository.updateDescription != input.Description || repository.updateQuantity != input.Quantity || repository.updateStatus != input.Status {
			t.Fatalf("Update() args were not forwarded")
		}
	})

	t.Run("translates missing item without authorization or update", func(t *testing.T) {
		memberships := &membershipRepositoryStub{}
		repository := &itemRepositoryStub{findErr: itemsdomain.ErrItemNotFound}
		service := NewItemService(repository, listsdomain.NewAuthorizer(memberships))
		_, err := service.Update(context.Background(), userID, itemID, input)
		assertAppError(t, err, sharederrors.ErrCodeNotFound, itemsdomain.ErrItemNotFound)
		if memberships.calls != 0 || repository.updateCalls != 0 {
			t.Fatalf("calls after missing item: membership=%d update=%d", memberships.calls, repository.updateCalls)
		}
	})

	t.Run("preserves find error", func(t *testing.T) {
		cause := errors.New("item query failed")
		repository := &itemRepositoryStub{findErr: cause}
		service := NewItemService(repository, authorizedAs(listsdomain.RoleEditor))
		if _, err := service.Update(context.Background(), userID, itemID, input); !errors.Is(err, cause) {
			t.Fatalf("Update() error = %v, want %v", err, cause)
		}
		if repository.updateCalls != 0 {
			t.Fatalf("Update() repository calls = %d, want 0", repository.updateCalls)
		}
	})

	t.Run("refuses viewer without updating", func(t *testing.T) {
		repository := &itemRepositoryStub{findResult: stored}
		service := NewItemService(repository, authorizedAs(listsdomain.RoleViewer))
		_, err := service.Update(context.Background(), userID, itemID, input)
		assertAppError(t, err, sharederrors.ErrCodeForbidden, listsdomain.ErrPermissionDenied)
		if repository.updateCalls != 0 {
			t.Fatalf("Update() repository calls = %d, want 0", repository.updateCalls)
		}
	})

	t.Run("authorizes against item list and refuses item from another list", func(t *testing.T) {
		otherListID := uuid.New()
		repository := &itemRepositoryStub{findResult: itemsdomain.ShoppingItem{ID: itemID, ListID: otherListID}}
		memberships := &membershipRepositoryStub{err: listsdomain.ErrMembershipNotFound}
		service := NewItemService(repository, listsdomain.NewAuthorizer(memberships))
		_, err := service.Update(context.Background(), userID, itemID, input)
		assertAppError(t, err, sharederrors.ErrCodeForbidden, listsdomain.ErrPermissionDenied)
		if memberships.listID != otherListID {
			t.Fatalf("authorization list = %s, want item's list %s", memberships.listID, otherListID)
		}
		if repository.updateCalls != 0 {
			t.Fatalf("Update() repository calls = %d, want 0", repository.updateCalls)
		}
	})

	t.Run("preserves update error", func(t *testing.T) {
		cause := errors.New("update failed")
		service := NewItemService(&itemRepositoryStub{findResult: stored, updateErr: cause}, authorizedAs(listsdomain.RoleEditor))
		if _, err := service.Update(context.Background(), userID, itemID, input); !errors.Is(err, cause) {
			t.Fatalf("Update() error = %v, want %v", err, cause)
		}
	})
}

func authorizedAs(role listsdomain.MembershipRole) *listsdomain.Authorizer {
	return listsdomain.NewAuthorizer(&membershipRepositoryStub{membership: listsdomain.Membership{Role: role}})
}

type membershipRepositoryStub struct {
	membership listsdomain.Membership
	err        error
	calls      int
	listID     uuid.UUID
}

func (s *membershipRepositoryStub) Find(_ context.Context, listID, _ uuid.UUID) (listsdomain.Membership, error) {
	s.calls++
	s.listID = listID
	return s.membership, s.err
}

type itemRepositoryStub struct {
	createResult      itemsdomain.ShoppingItem
	createErr         error
	createCalls       int
	createListID      uuid.UUID
	createDescription string
	createQuantity    int
	findResult        itemsdomain.ShoppingItem
	findErr           error
	updateResult      itemsdomain.ShoppingItem
	updateErr         error
	updateCalls       int
	updateID          uuid.UUID
	updateDescription string
	updateQuantity    int
	updateStatus      itemsdomain.ItemStatus
}

func (s *itemRepositoryStub) Create(_ context.Context, listID uuid.UUID, description string, quantity int) (itemsdomain.ShoppingItem, error) {
	s.createCalls++
	s.createListID, s.createDescription, s.createQuantity = listID, description, quantity
	return s.createResult, s.createErr
}
func (s *itemRepositoryStub) ListByList(context.Context, uuid.UUID) ([]itemsdomain.ShoppingItem, error) {
	return nil, nil
}
func (s *itemRepositoryStub) Update(_ context.Context, id uuid.UUID, description string, quantity int, status itemsdomain.ItemStatus) (itemsdomain.ShoppingItem, error) {
	s.updateCalls++
	s.updateID, s.updateDescription, s.updateQuantity, s.updateStatus = id, description, quantity, status
	return s.updateResult, s.updateErr
}
func (s *itemRepositoryStub) Delete(context.Context, uuid.UUID) error { return nil }
func (s *itemRepositoryStub) FindByID(context.Context, uuid.UUID) (itemsdomain.ShoppingItem, error) {
	return s.findResult, s.findErr
}

func assertAppError(t *testing.T, err error, code string, cause error) {
	t.Helper()
	var appErr *sharederrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != code || !errors.Is(err, cause) {
		t.Fatalf("error = %v, want AppError code %q wrapping %v", err, code, cause)
	}
}
