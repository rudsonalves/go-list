package application

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/lists/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

func TestCheckAuthorization(t *testing.T) {
	userID, listID := uuid.New(), uuid.New()

	t.Run("allows authorized operation", func(t *testing.T) {
		authorizer := domain.NewAuthorizer(&membershipRepositoryStub{membership: domain.Membership{Role: domain.RoleViewer}})
		if err := CheckAuthorization(context.Background(), authorizer, userID, listID, domain.PermissionListRead); err != nil {
			t.Fatalf("CheckAuthorization() error = %v", err)
		}
	})

	t.Run("translates refusal to forbidden", func(t *testing.T) {
		authorizer := domain.NewAuthorizer(&membershipRepositoryStub{membership: domain.Membership{Role: domain.RoleViewer}})
		err := CheckAuthorization(context.Background(), authorizer, userID, listID, domain.PermissionItemCreate)
		assertAppError(t, err, sharederrors.ErrCodeForbidden, domain.ErrPermissionDenied)
	})

	t.Run("preserves unexpected error", func(t *testing.T) {
		cause := errors.New("database unavailable")
		authorizer := domain.NewAuthorizer(&membershipRepositoryStub{err: cause})
		if err := CheckAuthorization(context.Background(), authorizer, userID, listID, domain.PermissionListRead); !errors.Is(err, cause) {
			t.Fatalf("CheckAuthorization() error = %v, want %v", err, cause)
		}
	})
}

func TestListServiceCreate(t *testing.T) {
	userID := uuid.New()
	want := domain.ShoppingList{ID: uuid.New(), Name: "Mercado"}
	repository := &listRepositoryStub{createResult: want}
	service := NewListService(repository, nil)

	got, err := service.Create(context.Background(), userID, "Mercado")
	if err != nil || got != want {
		t.Fatalf("Create() = (%#v, %v), want (%#v, nil)", got, err, want)
	}
	if repository.createOwnerID != userID || repository.createName != "Mercado" {
		t.Fatalf("Create() args = (%s, %q)", repository.createOwnerID, repository.createName)
	}

	cause := errors.New("insert failed")
	repository.createErr = cause
	if _, err := service.Create(context.Background(), userID, "Mercado"); !errors.Is(err, cause) {
		t.Fatalf("Create() error = %v, want %v", err, cause)
	}
}

func TestListServiceGet(t *testing.T) {
	userID, listID := uuid.New(), uuid.New()
	want := domain.ShoppingList{ID: listID, Name: "Mercado"}

	t.Run("returns authorized list", func(t *testing.T) {
		repository := &listRepositoryStub{findResult: want}
		service := NewListService(repository, authorizedAs(domain.RoleViewer))
		got, err := service.Get(context.Background(), userID, listID)
		if err != nil || got != want {
			t.Fatalf("Get() = (%#v, %v), want (%#v, nil)", got, err, want)
		}
	})

	t.Run("does not find list after refusal", func(t *testing.T) {
		repository := &listRepositoryStub{}
		service := NewListService(repository, domain.NewAuthorizer(&membershipRepositoryStub{err: domain.ErrMembershipNotFound}))
		_, err := service.Get(context.Background(), userID, listID)
		assertAppError(t, err, sharederrors.ErrCodeForbidden, domain.ErrPermissionDenied)
		if repository.findCalls != 0 {
			t.Fatalf("FindByID() calls = %d, want 0", repository.findCalls)
		}
	})

	t.Run("translates missing list", func(t *testing.T) {
		service := NewListService(&listRepositoryStub{findErr: domain.ErrListNotFound}, authorizedAs(domain.RoleViewer))
		_, err := service.Get(context.Background(), userID, listID)
		assertAppError(t, err, sharederrors.ErrCodeNotFound, domain.ErrListNotFound)
	})

	t.Run("preserves repository error", func(t *testing.T) {
		cause := errors.New("query failed")
		service := NewListService(&listRepositoryStub{findErr: cause}, authorizedAs(domain.RoleViewer))
		if _, err := service.Get(context.Background(), userID, listID); !errors.Is(err, cause) {
			t.Fatalf("Get() error = %v, want %v", err, cause)
		}
	})
}

func TestListServiceList(t *testing.T) {
	userID := uuid.New()
	want := []domain.ShoppingList{{ID: uuid.New(), Name: "Mercado"}}
	repository := &listRepositoryStub{listResult: want}
	service := NewListService(repository, nil)
	got, err := service.List(context.Background(), userID)
	if err != nil || len(got) != 1 || got[0] != want[0] || repository.listUserID != userID {
		t.Fatalf("List() = (%#v, %v)", got, err)
	}

	cause := errors.New("query failed")
	repository.listErr = cause
	if _, err := service.List(context.Background(), userID); !errors.Is(err, cause) {
		t.Fatalf("List() error = %v, want %v", err, cause)
	}
}

func authorizedAs(role domain.MembershipRole) *domain.Authorizer {
	return domain.NewAuthorizer(&membershipRepositoryStub{membership: domain.Membership{Role: role}})
}

type membershipRepositoryStub struct {
	membership domain.Membership
	err        error
}

func (s *membershipRepositoryStub) Find(context.Context, uuid.UUID, uuid.UUID) (domain.Membership, error) {
	return s.membership, s.err
}

type listRepositoryStub struct {
	createResult  domain.ShoppingList
	createErr     error
	createOwnerID uuid.UUID
	createName    string
	findResult    domain.ShoppingList
	findErr       error
	findCalls     int
	listResult    []domain.ShoppingList
	listErr       error
	listUserID    uuid.UUID
}

func (s *listRepositoryStub) Create(_ context.Context, ownerID uuid.UUID, name string) (domain.ShoppingList, error) {
	s.createOwnerID, s.createName = ownerID, name
	return s.createResult, s.createErr
}
func (s *listRepositoryStub) FindByID(context.Context, uuid.UUID) (domain.ShoppingList, error) {
	s.findCalls++
	return s.findResult, s.findErr
}
func (s *listRepositoryStub) ListByMember(_ context.Context, userID uuid.UUID) ([]domain.ShoppingList, error) {
	s.listUserID = userID
	return s.listResult, s.listErr
}

func assertAppError(t *testing.T, err error, code string, cause error) {
	t.Helper()
	var appErr *sharederrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != code || !errors.Is(err, cause) {
		t.Fatalf("error = %v, want AppError code %q wrapping %v", err, code, cause)
	}
}
