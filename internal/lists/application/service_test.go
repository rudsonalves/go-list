package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/rudsonalves/go-list/internal/lists/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

func TestCheckAuthorization(t *testing.T) {
	userID, listID := uuid.New(), uuid.New()

	t.Run("allows authorized operation", func(t *testing.T) {
		authorizer := domain.NewAuthorizer(
			&membershipRepositoryStub{
				membership: domain.Membership{
					Role: domain.RoleViewer,
				},
			},
		)
		if err := CheckAuthorization(
			context.Background(),
			authorizer,
			userID,
			listID,
			domain.PermissionListRead,
		); err != nil {
			t.Fatalf("CheckAuthorization() error = %v", err)
		}
	})

	t.Run("translates refusal to forbidden", func(t *testing.T) {
		authorizer := domain.NewAuthorizer(
			&membershipRepositoryStub{
				membership: domain.Membership{
					Role: domain.RoleViewer,
				},
			},
		)
		err := CheckAuthorization(
			context.Background(),
			authorizer,
			userID,
			listID,
			domain.PermissionItemCreate,
		)
		assertAppError(
			t,
			err,
			sharederrors.ErrCodeForbidden,
			domain.ErrPermissionDenied,
		)
	})

	t.Run("preserves unexpected error", func(t *testing.T) {
		cause := errors.New("database unavailable")
		authorizer := domain.NewAuthorizer(
			&membershipRepositoryStub{
				err: cause,
			},
		)
		if err := CheckAuthorization(
			context.Background(),
			authorizer,
			userID,
			listID,
			domain.PermissionListRead,
		); !errors.Is(err, cause) {
			t.Fatalf(
				"CheckAuthorization() error = %v, want %v",
				err,
				cause,
			)
		}
	})
}

func TestListServiceCreate(t *testing.T) {
	userID := uuid.New()
	want := domain.ShoppingList{
		ID:   uuid.New(),
		Name: "Mercado",
	}
	repository := &listRepositoryStub{createResult: want}
	service := NewListService(repository, nil)

	got, err := service.Create(
		context.Background(),
		userID,
		"  Mercado  ",
	)
	if err != nil || got != want {
		t.Fatalf("Create() = (%#v, %v), want (%#v, nil)", got, err, want)
	}
	if repository.createOwnerID != userID ||
		repository.createName != "Mercado" {
		t.Fatalf(
			"Create() args = (%s, %q)",
			repository.createOwnerID,
			repository.createName,
		)
	}

	for _, invalidName := range []string{"", " \t\n "} {
		invalidRepository := &listRepositoryStub{}
		invalidService := NewListService(invalidRepository, nil)
		_, err := invalidService.Create(
			context.Background(),
			userID,
			invalidName,
		)
		var appErr *sharederrors.AppError
		if !errors.As(err, &appErr) ||
			appErr.Code != sharederrors.ErrCodeBadRequest ||
			len(appErr.Violations) != 1 ||
			appErr.Violations[0].Field != "name" {
			t.Fatalf(
				"Create(%q) error = %#v, want name validation error",
				invalidName,
				err,
			)
		}
		if invalidRepository.createCalls != 0 {
			t.Fatalf(
				"Create(%q) repository calls = %d, want 0",
				invalidName,
				invalidRepository.createCalls,
			)
		}
	}

	cause := errors.New("insert failed")
	repository.createErr = cause
	if _, err := service.Create(
		context.Background(),
		userID,
		"Mercado",
	); !errors.Is(err, cause) {
		t.Fatalf("Create() error = %v, want %v", err, cause)
	}
}

func TestListServiceGet(t *testing.T) {
	userID, listID := uuid.New(), uuid.New()
	want := domain.ShoppingList{
		ID:   listID,
		Name: "Mercado",
	}

	t.Run("returns authorized list", func(t *testing.T) {
		repository := &listRepositoryStub{findResult: want}
		service := NewListService(
			repository, authorizedAs(
				domain.RoleViewer,
			),
		)
		got, err := service.Get(
			context.Background(),
			userID,
			listID,
		)
		if err != nil || got != want {
			t.Fatalf(
				"Get() = (%#v, %v), want (%#v, nil)",
				got,
				err,
				want,
			)
		}
	})

	t.Run("does not find list after refusal", func(t *testing.T) {
		repository := &listRepositoryStub{}
		service := NewListService(
			repository,
			domain.NewAuthorizer(
				&membershipRepositoryStub{
					err: domain.ErrMembershipNotFound,
				},
			),
		)
		_, err := service.Get(context.Background(), userID, listID)
		assertAppError(
			t,
			err,
			sharederrors.ErrCodeForbidden,
			domain.ErrPermissionDenied,
		)
		if repository.findCalls != 0 {
			t.Fatalf(
				"FindByID() calls = %d, want 0",
				repository.findCalls,
			)
		}
	})

	t.Run("translates missing list", func(t *testing.T) {
		service := NewListService(
			&listRepositoryStub{findErr: domain.ErrListNotFound},
			authorizedAs(domain.RoleViewer),
		)
		_, err := service.Get(context.Background(), userID, listID)
		assertAppError(
			t,
			err,
			sharederrors.ErrCodeNotFound,
			domain.ErrListNotFound,
		)
	})

	t.Run("preserves repository error", func(t *testing.T) {
		cause := errors.New("query failed")
		service := NewListService(
			&listRepositoryStub{findErr: cause},
			authorizedAs(domain.RoleViewer),
		)
		if _, err := service.Get(
			context.Background(),
			userID,
			listID,
		); !errors.Is(err, cause) {
			t.Fatalf("Get() error = %v, want %v", err, cause)
		}
	})
}

func TestListServiceUpdate(t *testing.T) {
	userID, listID := uuid.New(), uuid.New()
	nameWithSpaces := "  Compras do mês  "
	normalizedName := "Compras do mês"
	input := UpdateListInput{Name: &nameWithSpaces}
	want := domain.ShoppingList{
		ID:   listID,
		Name: normalizedName,
	}

	t.Run("allows owner and normalizes name", func(t *testing.T) {
		repository := &listRepositoryStub{updateResult: want}
		service := NewListService(
			repository,
			authorizedAs(domain.RoleOwner),
		)

		got, err := service.Update(
			context.Background(),
			userID,
			listID,
			input,
		)
		if err != nil || got != want {
			t.Fatalf(
				"Update() = (%#v, %v), want (%#v, nil)",
				got,
				err,
				want,
			)
		}
		if repository.updateCalls != 1 ||
			repository.updateID != listID ||
			repository.updateName != normalizedName {
			t.Fatalf(
				"Update() repository args = (%s, %q), calls = %d",
				repository.updateID,
				repository.updateName,
				repository.updateCalls,
			)
		}
	})

	t.Run("returns unchanged list when name is absent", func(t *testing.T) {
		stored := domain.ShoppingList{
			ID:        listID,
			Name:      "Mercado",
			UpdatedAt: time.Unix(20, 0).UTC(),
		}
		repository := &listRepositoryStub{findResult: stored}
		service := NewListService(
			repository,
			authorizedAs(domain.RoleOwner),
		)

		got, err := service.Update(
			context.Background(),
			userID,
			listID,
			UpdateListInput{},
		)
		if err != nil || got != stored {
			t.Fatalf(
				"Update() = (%#v, %v), want unchanged (%#v, nil)",
				got,
				err,
				stored,
			)
		}
		if repository.findCalls != 1 {
			t.Fatalf(
				"FindByID() calls = %d, want 1",
				repository.findCalls,
			)
		}
		if repository.updateCalls != 0 {
			t.Fatalf(
				"Update() repository calls = %d, want 0",
				repository.updateCalls,
			)
		}
	})

	for _, role := range []domain.MembershipRole{
		domain.RoleEditor,
		domain.RoleViewer,
	} {
		t.Run("refuses "+string(role), func(t *testing.T) {
			repository := &listRepositoryStub{}
			service := NewListService(
				repository,
				authorizedAs(role),
			)

			_, err := service.Update(
				context.Background(),
				userID,
				listID,
				input,
			)
			assertAppError(
				t,
				err,
				sharederrors.ErrCodeForbidden,
				domain.ErrPermissionDenied,
			)
			if repository.findCalls != 0 ||
				repository.updateCalls != 0 {
				t.Fatalf(
					"repository calls after refusal: find=%d update=%d",
					repository.findCalls,
					repository.updateCalls,
				)
			}
		})
	}

	t.Run("refuses non member", func(t *testing.T) {
		repository := &listRepositoryStub{}
		service := NewListService(
			repository,
			domain.NewAuthorizer(
				&membershipRepositoryStub{
					err: domain.ErrMembershipNotFound,
				},
			),
		)

		_, err := service.Update(
			context.Background(),
			userID,
			listID,
			input,
		)
		assertAppError(
			t,
			err,
			sharederrors.ErrCodeForbidden,
			domain.ErrPermissionDenied,
		)
		if repository.findCalls != 0 ||
			repository.updateCalls != 0 {
			t.Fatalf(
				"repository calls after refusal: find=%d update=%d",
				repository.findCalls,
				repository.updateCalls,
			)
		}
	})

	t.Run("preserves authorization repository error", func(t *testing.T) {
		cause := errors.New("membership query failed")
		repository := &listRepositoryStub{}
		service := NewListService(
			repository,
			domain.NewAuthorizer(
				&membershipRepositoryStub{err: cause},
			),
		)

		if _, err := service.Update(
			context.Background(),
			userID,
			listID,
			input,
		); !errors.Is(err, cause) {
			t.Fatalf("Update() error = %v, want %v", err, cause)
		}
		if repository.findCalls != 0 ||
			repository.updateCalls != 0 {
			t.Fatalf(
				"repository calls after authorization error: find=%d update=%d",
				repository.findCalls,
				repository.updateCalls,
			)
		}
	})

	for _, invalidName := range []string{"", " \t\n "} {
		t.Run("rejects blank name", func(t *testing.T) {
			repository := &listRepositoryStub{}
			service := NewListService(
				repository,
				authorizedAs(domain.RoleOwner),
			)

			_, err := service.Update(
				context.Background(),
				userID,
				listID,
				UpdateListInput{Name: &invalidName},
			)
			var appErr *sharederrors.AppError
			if !errors.As(err, &appErr) ||
				appErr.Code != sharederrors.ErrCodeBadRequest ||
				len(appErr.Violations) != 1 ||
				appErr.Violations[0].Field != "name" {
				t.Fatalf(
					"Update() error = %#v, want name validation error",
					err,
				)
			}
			if repository.updateCalls != 0 {
				t.Fatalf(
					"Update() repository calls = %d, want 0",
					repository.updateCalls,
				)
			}
		})
	}

	t.Run("translates missing list during update", func(t *testing.T) {
		repository := &listRepositoryStub{
			updateErr: domain.ErrListNotFound,
		}
		service := NewListService(
			repository,
			authorizedAs(domain.RoleOwner),
		)

		_, err := service.Update(
			context.Background(),
			userID,
			listID,
			input,
		)
		assertAppError(
			t,
			err,
			sharederrors.ErrCodeNotFound,
			domain.ErrListNotFound,
		)
	})

	t.Run("translates missing list for absent name", func(t *testing.T) {
		repository := &listRepositoryStub{
			findErr: domain.ErrListNotFound,
		}
		service := NewListService(
			repository,
			authorizedAs(domain.RoleOwner),
		)

		_, err := service.Update(
			context.Background(),
			userID,
			listID,
			UpdateListInput{},
		)
		assertAppError(
			t,
			err,
			sharederrors.ErrCodeNotFound,
			domain.ErrListNotFound,
		)
		if repository.updateCalls != 0 {
			t.Fatalf(
				"Update() repository calls = %d, want 0",
				repository.updateCalls,
			)
		}
	})

	t.Run("preserves update error", func(t *testing.T) {
		cause := errors.New("update failed")
		service := NewListService(
			&listRepositoryStub{updateErr: cause},
			authorizedAs(domain.RoleOwner),
		)

		if _, err := service.Update(
			context.Background(),
			userID,
			listID,
			input,
		); !errors.Is(err, cause) {
			t.Fatalf("Update() error = %v, want %v", err, cause)
		}
	})

	t.Run("preserves find error for absent name", func(t *testing.T) {
		cause := errors.New("query failed")
		service := NewListService(
			&listRepositoryStub{findErr: cause},
			authorizedAs(domain.RoleOwner),
		)

		if _, err := service.Update(
			context.Background(),
			userID,
			listID,
			UpdateListInput{},
		); !errors.Is(err, cause) {
			t.Fatalf("Update() error = %v, want %v", err, cause)
		}
	})
}

func TestListServiceDelete(t *testing.T) {
	userID, listID := uuid.New(), uuid.New()

	t.Run("allows owner", func(t *testing.T) {
		repository := &listRepositoryStub{}
		service := NewListService(
			repository,
			authorizedAs(domain.RoleOwner),
		)

		if err := service.Delete(
			context.Background(),
			userID,
			listID,
		); err != nil {
			t.Fatalf("Delete() unexpected error: %v", err)
		}
		if repository.deleteCalls != 1 ||
			repository.deleteID != listID {
			t.Fatalf(
				"Delete() repository args = id:%s calls:%d",
				repository.deleteID,
				repository.deleteCalls,
			)
		}
	})

	for _, role := range []domain.MembershipRole{
		domain.RoleEditor,
		domain.RoleViewer,
	} {
		t.Run("refuses "+string(role), func(t *testing.T) {
			repository := &listRepositoryStub{}
			service := NewListService(
				repository,
				authorizedAs(role),
			)

			err := service.Delete(
				context.Background(),
				userID,
				listID,
			)
			assertAppError(
				t,
				err,
				sharederrors.ErrCodeForbidden,
				domain.ErrPermissionDenied,
			)
			if repository.deleteCalls != 0 {
				t.Fatalf(
					"Delete() repository calls = %d, want 0",
					repository.deleteCalls,
				)
			}
		})
	}

	t.Run("refuses non member", func(t *testing.T) {
		repository := &listRepositoryStub{}
		service := NewListService(
			repository,
			domain.NewAuthorizer(
				&membershipRepositoryStub{
					err: domain.ErrMembershipNotFound,
				},
			),
		)

		err := service.Delete(
			context.Background(),
			userID,
			listID,
		)
		assertAppError(
			t,
			err,
			sharederrors.ErrCodeForbidden,
			domain.ErrPermissionDenied,
		)
		if repository.deleteCalls != 0 {
			t.Fatalf(
				"Delete() repository calls = %d, want 0",
				repository.deleteCalls,
			)
		}
	})

	t.Run("preserves authorization repository error", func(t *testing.T) {
		cause := errors.New("membership query failed")
		repository := &listRepositoryStub{}
		service := NewListService(
			repository,
			domain.NewAuthorizer(
				&membershipRepositoryStub{err: cause},
			),
		)

		err := service.Delete(
			context.Background(),
			userID,
			listID,
		)
		if !errors.Is(err, cause) {
			t.Fatalf("Delete() error = %v, want %v", err, cause)
		}
		if repository.deleteCalls != 0 {
			t.Fatalf(
				"Delete() repository calls = %d, want 0",
				repository.deleteCalls,
			)
		}
	})

	t.Run("translates missing list", func(t *testing.T) {
		repository := &listRepositoryStub{
			deleteErr: domain.ErrListNotFound,
		}
		service := NewListService(
			repository,
			authorizedAs(domain.RoleOwner),
		)

		err := service.Delete(
			context.Background(),
			userID,
			listID,
		)
		assertAppError(
			t,
			err,
			sharederrors.ErrCodeNotFound,
			domain.ErrListNotFound,
		)
	})

	t.Run("preserves delete error", func(t *testing.T) {
		cause := errors.New("delete failed")
		service := NewListService(
			&listRepositoryStub{deleteErr: cause},
			authorizedAs(domain.RoleOwner),
		)

		err := service.Delete(
			context.Background(),
			userID,
			listID,
		)
		if !errors.Is(err, cause) {
			t.Fatalf("Delete() error = %v, want %v", err, cause)
		}
	})
}

func TestListServiceList(t *testing.T) {
	userID := uuid.New()
	want := []domain.ShoppingList{{ID: uuid.New(), Name: "Mercado"}}
	repository := &listRepositoryStub{listResult: want}
	service := NewListService(repository, nil)
	got, err := service.List(context.Background(), userID)
	if err != nil ||
		len(got) != 1 ||
		got[0] != want[0] ||
		repository.listUserID != userID {
		t.Fatalf("List() = (%#v, %v)", got, err)
	}

	cause := errors.New("query failed")
	repository.listErr = cause
	if _, err := service.List(
		context.Background(),
		userID,
	); !errors.Is(err, cause) {
		t.Fatalf("List() error = %v, want %v", err, cause)
	}
}

func authorizedAs(role domain.MembershipRole) *domain.Authorizer {
	return domain.NewAuthorizer(
		&membershipRepositoryStub{
			membership: domain.Membership{Role: role},
		},
	)
}

type membershipRepositoryStub struct {
	membership domain.Membership
	err        error
	calls      int
}

func (s *membershipRepositoryStub) Find(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (domain.Membership, error) {
	s.calls++
	return s.membership, s.err
}

type listRepositoryStub struct {
	createResult  domain.ShoppingList
	createErr     error
	createCalls   int
	createOwnerID uuid.UUID
	createName    string
	findResult    domain.ShoppingList
	findErr       error
	findCalls     int
	updateResult  domain.ShoppingList
	updateErr     error
	updateCalls   int
	updateID      uuid.UUID
	updateName    string
	deleteErr     error
	deleteCalls   int
	deleteID      uuid.UUID
	listResult    []domain.ShoppingList
	listErr       error
	listUserID    uuid.UUID
}

func (s *listRepositoryStub) Create(
	_ context.Context,
	ownerID uuid.UUID,
	name string,
) (domain.ShoppingList, error) {
	s.createCalls++
	s.createOwnerID, s.createName = ownerID, name
	return s.createResult, s.createErr
}
func (s *listRepositoryStub) FindByID(
	context.Context,
	uuid.UUID,
) (domain.ShoppingList, error) {
	s.findCalls++
	return s.findResult, s.findErr
}
func (s *listRepositoryStub) Update(
	_ context.Context,
	id uuid.UUID,
	name string,
) (domain.ShoppingList, error) {
	s.updateCalls++
	s.updateID = id
	s.updateName = name
	return s.updateResult, s.updateErr
}
func (s *listRepositoryStub) Delete(
	_ context.Context,
	id uuid.UUID,
) error {
	s.deleteCalls++
	s.deleteID = id
	return s.deleteErr
}
func (s *listRepositoryStub) ListByMember(
	_ context.Context,
	userID uuid.UUID,
) ([]domain.ShoppingList, error) {
	s.listUserID = userID
	return s.listResult, s.listErr
}

func assertAppError(
	t *testing.T,
	err error,
	code string,
	cause error,
) {
	t.Helper()
	var appErr *sharederrors.AppError
	if !errors.As(err, &appErr) ||
		appErr.Code != code ||
		!errors.Is(err, cause) {
		t.Fatalf(
			"error = %v, want AppError code %q wrapping %v",
			err,
			code,
			cause,
		)
	}
}
