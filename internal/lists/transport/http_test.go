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
	listsdomain "github.com/rudsonalves/go-list/internal/lists/domain"
	sharederrors "github.com/rudsonalves/go-list/internal/shared/errors"
)

type fakeListService struct {
	createResult listsdomain.ShoppingList
	createErr    error
	getResult    listsdomain.ShoppingList
	getErr       error
	listResult   []listsdomain.ShoppingList
	listErr      error
	createCalls  int
	getCalls     int
	listCalls    int
	userID       uuid.UUID
	listID       uuid.UUID
	name         string
}

func (s *fakeListService) Create(_ context.Context, userID uuid.UUID, name string) (listsdomain.ShoppingList, error) {
	s.createCalls++
	s.userID, s.name = userID, name
	return s.createResult, s.createErr
}

func (s *fakeListService) Get(_ context.Context, userID, listID uuid.UUID) (listsdomain.ShoppingList, error) {
	s.getCalls++
	s.userID, s.listID = userID, listID
	return s.getResult, s.getErr
}

func (s *fakeListService) List(_ context.Context, userID uuid.UUID) ([]listsdomain.ShoppingList, error) {
	s.listCalls++
	s.userID = userID
	return s.listResult, s.listErr
}

type fixedListTokenParser struct{ userID uuid.UUID }

func (p fixedListTokenParser) Parse(string) (uuid.UUID, error) { return p.userID, nil }

func callAsUser(userID uuid.UUID, fn func(http.ResponseWriter, *http.Request) error, recorder *httptest.ResponseRecorder, request *http.Request) error {
	request.Header.Set("Authorization", "Bearer test-token")
	return authtransport.NewAuthentication(fixedListTokenParser{userID: userID}).RequireUser(fn)(recorder, request)
}

func requireBadRequest(t *testing.T, err error) {
	t.Helper()
	var appErr *sharederrors.AppError
	if !errors.As(err, &appErr) || appErr.Code != sharederrors.ErrCodeBadRequest {
		t.Fatalf("error = %v, want bad request AppError", err)
	}
}

func TestHandlerCreate(t *testing.T) {
	userID := uuid.MustParse("f5941997-d02e-41ba-ad07-cbb5ddf01b07")
	now := time.Date(2026, 7, 22, 12, 30, 0, 0, time.UTC)
	want := listsdomain.ShoppingList{ID: uuid.MustParse("ddde03b6-3b0e-4507-9b90-e7f704bf70f9"), Name: "Mercado", CreatedAt: now, UpdatedAt: now}
	service := &fakeListService{createResult: want}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/lists", bytes.NewBufferString(`{"name":"Mercado"}`))

	err := callAsUser(userID, NewHandler(service).Create, recorder, request)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if service.createCalls != 1 || service.userID != userID || service.name != "Mercado" {
		t.Fatalf("Create arguments = calls:%d user:%s name:%q", service.createCalls, service.userID, service.name)
	}
	if recorder.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	var response struct {
		Data ListResponse `json:"data"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Data != newListResponse(want) {
		t.Fatalf("data = %#v, want %#v", response.Data, newListResponse(want))
	}

	badService := &fakeListService{}
	err = callAsUser(userID, NewHandler(badService).Create, httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/lists", bytes.NewBufferString(`{`)))
	requireBadRequest(t, err)
	if badService.createCalls != 0 {
		t.Fatal("service called for invalid body")
	}
}

func TestHandlerCreateForwardsServiceError(t *testing.T) {
	wantErr := errors.New("create failed")
	service := &fakeListService{createErr: wantErr}
	err := callAsUser(uuid.New(), NewHandler(service).Create, httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/lists", bytes.NewBufferString(`{"name":"x"}`)))
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestHandlerGet(t *testing.T) {
	userID, listID := uuid.New(), uuid.New()
	want := listsdomain.ShoppingList{ID: listID, Name: "Casa"}
	service := &fakeListService{getResult: want}
	request := httptest.NewRequest(http.MethodGet, "/lists/"+listID.String(), nil)
	request.SetPathValue("id", listID.String())
	recorder := httptest.NewRecorder()

	err := callAsUser(userID, NewHandler(service).Get, recorder, request)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if service.getCalls != 1 || service.userID != userID || service.listID != listID {
		t.Fatalf("Get arguments = calls:%d user:%s list:%s", service.getCalls, service.userID, service.listID)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	var response struct {
		Data ListResponse `json:"data"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil || response.Data.ID != listID {
		t.Fatalf("response = %#v, error = %v", response, err)
	}

	badService := &fakeListService{}
	badRequest := httptest.NewRequest(http.MethodGet, "/lists/not-a-uuid", nil)
	badRequest.SetPathValue("id", "not-a-uuid")
	err = callAsUser(userID, NewHandler(badService).Get, httptest.NewRecorder(), badRequest)
	requireBadRequest(t, err)
	if badService.getCalls != 0 {
		t.Fatal("service called for invalid UUID")
	}
}

func TestHandlerList(t *testing.T) {
	userID := uuid.New()
	want := []listsdomain.ShoppingList{{ID: uuid.New(), Name: "A"}, {ID: uuid.New(), Name: "B"}}
	service := &fakeListService{listResult: want}
	recorder := httptest.NewRecorder()
	err := callAsUser(userID, NewHandler(service).List, recorder, httptest.NewRequest(http.MethodGet, "/lists", nil))
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if service.listCalls != 1 || service.userID != userID || recorder.Code != http.StatusOK {
		t.Fatalf("calls/user/status = %d/%s/%d", service.listCalls, service.userID, recorder.Code)
	}
	var response struct {
		Data []ListResponse `json:"data"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(response.Data) != 2 || response.Data[0].ID != want[0].ID || response.Data[1].ID != want[1].ID {
		t.Fatalf("data = %#v", response.Data)
	}
}

func TestHandlerListForwardsServiceError(t *testing.T) {
	wantErr := errors.New("list failed")
	err := callAsUser(uuid.New(), NewHandler(&fakeListService{listErr: wantErr}).List, httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/lists", nil))
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}
