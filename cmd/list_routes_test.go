package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"
	listsapp "github.com/rudsonalves/go-list/internal/lists/application"
	listsdomain "github.com/rudsonalves/go-list/internal/lists/domain"
	liststransport "github.com/rudsonalves/go-list/internal/lists/transport"
)

func TestListMutationRoutesAreRegisteredAndProtected(t *testing.T) {
	userID := uuid.MustParse("4162a38b-5383-46a9-a62f-cbabdfaa7244")
	listID := uuid.MustParse("02727947-600d-42e3-b053-7be05a157c75")

	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		assertCall func(*testing.T, *routeListService)
	}{
		{
			name:       "PATCH list",
			method:     http.MethodPatch,
			body:       `{"name":"Mercado"}`,
			wantStatus: http.StatusOK,
			assertCall: func(t *testing.T, service *routeListService) {
				t.Helper()
				if service.updateCalls != 1 ||
					service.userID != userID ||
					service.listID != listID {
					t.Fatalf(
						"Update calls/user/list = %d/%s/%s",
						service.updateCalls,
						service.userID,
						service.listID,
					)
				}
			},
		},
		{
			name:       "DELETE list",
			method:     http.MethodDelete,
			wantStatus: http.StatusNoContent,
			assertCall: func(t *testing.T, service *routeListService) {
				t.Helper()
				if service.deleteCalls != 1 ||
					service.userID != userID ||
					service.listID != listID {
					t.Fatalf(
						"Delete calls/user/list = %d/%s/%s",
						service.deleteCalls,
						service.userID,
						service.listID,
					)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service := &routeListService{
				updateResult: listsdomain.ShoppingList{
					ID:   listID,
					Name: "Mercado",
				},
			}
			handler := registeredListHandler(
				userID,
				service,
			)
			path := "/lists/" + listID.String()

			unauthenticated := httptest.NewRequest(
				test.method,
				path,
				bytes.NewBufferString(test.body),
			)
			unauthenticatedRecorder := httptest.NewRecorder()
			handler.ServeHTTP(
				unauthenticatedRecorder,
				unauthenticated,
			)
			if unauthenticatedRecorder.Code !=
				http.StatusUnauthorized {
				t.Fatalf(
					"unauthenticated status = %d, want %d",
					unauthenticatedRecorder.Code,
					http.StatusUnauthorized,
				)
			}
			if got := unauthenticatedRecorder.Header().Get(
				"WWW-Authenticate",
			); got != "Bearer" {
				t.Fatalf(
					"WWW-Authenticate = %q, want Bearer",
					got,
				)
			}
			if service.updateCalls != 0 ||
				service.deleteCalls != 0 {
				t.Fatal("service called without authentication")
			}

			authenticated := httptest.NewRequest(
				test.method,
				path,
				bytes.NewBufferString(test.body),
			)
			authenticated.Header.Set(
				"Authorization",
				"Bearer valid-token",
			)
			authenticatedRecorder := httptest.NewRecorder()
			handler.ServeHTTP(
				authenticatedRecorder,
				authenticated,
			)
			if authenticatedRecorder.Code != test.wantStatus {
				t.Fatalf(
					"authenticated status = %d, want %d; body=%s",
					authenticatedRecorder.Code,
					test.wantStatus,
					authenticatedRecorder.Body.String(),
				)
			}
			test.assertCall(t, service)
		})
	}
}

func registeredListHandler(
	userID uuid.UUID,
	service *routeListService,
) http.Handler {
	mux := http.NewServeMux()
	authentication := authtransport.NewAuthentication(
		routeListTokenParser{userID: userID},
	)
	registerListRoutes(
		routeGroup{mux: mux},
		authentication,
		liststransport.NewHandler(service),
	)
	return mux
}

type routeListTokenParser struct {
	userID uuid.UUID
}

func (p routeListTokenParser) Parse(
	string,
) (uuid.UUID, error) {
	return p.userID, nil
}

type routeListService struct {
	updateResult listsdomain.ShoppingList
	updateCalls  int
	deleteCalls  int
	userID       uuid.UUID
	listID       uuid.UUID
}

func (s *routeListService) Create(
	context.Context,
	uuid.UUID,
	string,
) (listsdomain.ShoppingList, error) {
	return listsdomain.ShoppingList{}, nil
}

func (s *routeListService) Get(
	context.Context,
	uuid.UUID,
	uuid.UUID,
) (listsdomain.ShoppingList, error) {
	return listsdomain.ShoppingList{}, nil
}

func (s *routeListService) Update(
	_ context.Context,
	userID uuid.UUID,
	listID uuid.UUID,
	_ listsapp.UpdateListInput,
) (listsdomain.ShoppingList, error) {
	s.updateCalls++
	s.userID = userID
	s.listID = listID
	return s.updateResult, nil
}

func (s *routeListService) Delete(
	_ context.Context,
	userID uuid.UUID,
	listID uuid.UUID,
) error {
	s.deleteCalls++
	s.userID = userID
	s.listID = listID
	return nil
}

func (s *routeListService) List(
	context.Context,
	uuid.UUID,
) ([]listsdomain.ShoppingList, error) {
	return nil, nil
}
