package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	authtransport "github.com/rudsonalves/go-list/internal/auth/transport"
	itemsapp "github.com/rudsonalves/go-list/internal/items/application"
	itemsdomain "github.com/rudsonalves/go-list/internal/items/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

type fakeItemService struct {
	createResult itemsdomain.ShoppingItem
	createErr    error
	updateResult itemsdomain.ShoppingItem
	updateErr    error
	createCalls  int
	updateCalls  int
	userID       uuid.UUID
	listID       uuid.UUID
	itemID       uuid.UUID
	description  string
	quantity     int
	updateInput  itemsapp.UpdateItemInput
}

func (s *fakeItemService) Create(_ context.Context, userID, listID uuid.UUID, description string, quantity int) (itemsdomain.ShoppingItem, error) {
	s.createCalls++
	s.userID, s.listID, s.description, s.quantity = userID, listID, description, quantity
	return s.createResult, s.createErr
}

func (s *fakeItemService) Update(_ context.Context, userID, itemID uuid.UUID, input itemsapp.UpdateItemInput) (itemsdomain.ShoppingItem, error) {
	s.updateCalls++
	s.userID, s.itemID, s.updateInput = userID, itemID, input
	return s.updateResult, s.updateErr
}

type fixedItemTokenParser struct{ userID uuid.UUID }

func (p fixedItemTokenParser) Parse(string) (uuid.UUID, error) { return p.userID, nil }

func callItemAsUser(userID uuid.UUID, fn func(http.ResponseWriter, *http.Request) error, recorder *httptest.ResponseRecorder, request *http.Request) error {
	request.Header.Set("Authorization", "Bearer test-token")
	return authtransport.NewAuthentication(fixedItemTokenParser{userID: userID}).RequireUser(fn)(recorder, request)
}

func requireItemBadRequest(t *testing.T, err error) {
	t.Helper()
	var appErr *sharederrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != sharederrors.ErrCodeBadRequest {
		t.Fatalf("error = %v, want bad request AppError", err)
	}
}

func TestHandlerCreate(t *testing.T) {
	userID, listID := uuid.New(), uuid.New()
	now := time.Date(2026, 7, 22, 14, 0, 0, 0, time.UTC)
	want := itemsdomain.ShoppingItem{ID: uuid.New(), ListID: listID, Description: "Arroz", Quantity: 2, Status: itemsdomain.ItemPending, CreatedAt: now, UpdatedAt: now}
	service := &fakeItemService{createResult: want}
	request := httptest.NewRequest(http.MethodPost, "/lists/"+listID.String()+"/items", bytes.NewBufferString(`{"description":"Arroz","quantity":2}`))
	request.SetPathValue("id", listID.String())
	recorder := httptest.NewRecorder()

	err := callItemAsUser(userID, NewHandler(service).Create, recorder, request)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if service.createCalls != 1 || service.userID != userID || service.listID != listID || service.description != "Arroz" || service.quantity != 2 {
		t.Fatalf("Create arguments = %#v", service)
	}
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	var response struct {
		Data ItemResponse `json:"data"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Data != newItemResponse(want) {
		t.Fatalf("data = %#v, want %#v", response.Data, newItemResponse(want))
	}
}

func TestHandlerCreateRejectsInvalidInput(t *testing.T) {
	userID := uuid.New()
	tests := []struct {
		name string
		id   string
		body string
	}{
		{name: "UUID", id: "invalid", body: `{"description":"Arroz","quantity":2}`},
		{name: "body", id: uuid.NewString(), body: `{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeItemService{}
			request := httptest.NewRequest(http.MethodPost, "/lists/"+tt.id+"/items", bytes.NewBufferString(tt.body))
			request.SetPathValue("id", tt.id)
			err := callItemAsUser(userID, NewHandler(service).Create, httptest.NewRecorder(), request)
			requireItemBadRequest(t, err)
			if service.createCalls != 0 {
				t.Fatal("service called for invalid input")
			}
		})
	}
}

func TestHandlerCreateForwardsServiceError(t *testing.T) {
	wantErr := errors.New("create failed")
	service := &fakeItemService{createErr: wantErr}
	id := uuid.NewString()
	request := httptest.NewRequest(http.MethodPost, "/lists/"+id+"/items", bytes.NewBufferString(`{"description":"x","quantity":1}`))
	request.SetPathValue("id", id)
	err := callItemAsUser(uuid.New(), NewHandler(service).Create, httptest.NewRecorder(), request)
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestHandlerUpdate(t *testing.T) {
	userID, itemID := uuid.New(), uuid.New()
	want := itemsdomain.ShoppingItem{ID: itemID, ListID: uuid.New(), Description: "Feijão", Quantity: 3, Status: itemsdomain.ItemPurchased}
	service := &fakeItemService{updateResult: want}
	request := httptest.NewRequest(http.MethodPatch, "/items/"+itemID.String(), bytes.NewBufferString(`{"description":"Feijão","quantity":3,"status":"purchased"}`))
	request.SetPathValue("id", itemID.String())
	recorder := httptest.NewRecorder()

	err := callItemAsUser(userID, NewHandler(service).Update, recorder, request)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	wantInput := itemsapp.UpdateItemInput{Description: "Feijão", Quantity: 3, Status: itemsdomain.ItemPurchased}
	if service.updateCalls != 1 || service.userID != userID || service.itemID != itemID || service.updateInput != wantInput {
		t.Fatalf("Update arguments = %#v", service)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var response struct {
		Data ItemResponse `json:"data"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil || response.Data != newItemResponse(want) {
		t.Fatalf("data = %#v, error = %v", response.Data, err)
	}
}

func TestHandlerUpdateRejectsInvalidInput(t *testing.T) {
	userID := uuid.New()
	tests := []struct {
		name string
		id   string
		body string
	}{
		{name: "UUID", id: "invalid", body: `{"description":"x"}`},
		{name: "body", id: uuid.NewString(), body: `{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeItemService{}
			request := httptest.NewRequest(http.MethodPatch, "/items/"+tt.id, bytes.NewBufferString(tt.body))
			request.SetPathValue("id", tt.id)
			err := callItemAsUser(userID, NewHandler(service).Update, httptest.NewRecorder(), request)
			requireItemBadRequest(t, err)
			if service.updateCalls != 0 {
				t.Fatal("service called for invalid input")
			}
		})
	}
}

func TestHandlerUpdateForwardsServiceError(t *testing.T) {
	wantErr := errors.New("update failed")
	service := &fakeItemService{updateErr: wantErr}
	id := uuid.NewString()
	request := httptest.NewRequest(http.MethodPatch, "/items/"+id, bytes.NewBufferString(`{"description":"x","quantity":1,"status":"pending"}`))
	request.SetPathValue("id", id)
	err := callItemAsUser(uuid.New(), NewHandler(service).Update, httptest.NewRecorder(), request)
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}
