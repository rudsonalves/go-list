package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type errorResponseWriter struct {
	header http.Header
	err    error
}

func (w *errorResponseWriter) Header() http.Header {
	return w.header
}

func (w *errorResponseWriter) WriteHeader(int) {}

func (w *errorResponseWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestPlaceholderHandlersWriteResponses(t *testing.T) {
	tests := []struct {
		name string
		body string
		call func(http.ResponseWriter, *http.Request) error
	}{
		{name: "create user", body: "create user", call: createUser},
		{name: "list users", body: "list users", call: listUsers},
		{name: "get user", body: "get user", call: getUser},
		{name: "update user", body: "update user", call: updateUser},
		{name: "delete user", body: "delete user", call: deleteUser},
		{name: "list lists", body: "list lists", call: listLists},
		{name: "create list", body: "create list", call: createList},
		{name: "get list", body: "get list", call: getList},
		{name: "update list", body: "update list", call: updateList},
		{name: "delete list", body: "delete list", call: deleteList},
		{name: "create item", body: "create item", call: createItem},
		{name: "get item", body: "get item", call: getItem},
		{name: "update item", body: "update item", call: updateItem},
		{name: "delete item", body: "delete item", call: deleteItem},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/", nil)

			if err := test.call(recorder, request); err != nil {
				t.Fatalf("handler returned unexpected error: %v", err)
			}
			if got := recorder.Body.String(); got != test.body {
				t.Errorf("response body = %q, want %q", got, test.body)
			}
		})
	}
}

func TestPlaceholderHandlersHandleWriteFailures(t *testing.T) {
	wantErr := errors.New("client disconnected")
	handlers := []struct {
		name string
		call func(http.ResponseWriter, *http.Request) error
	}{
		{name: "create user", call: createUser},
		{name: "list users", call: listUsers},
		{name: "get user", call: getUser},
		{name: "update user", call: updateUser},
		{name: "delete user", call: deleteUser},
		{name: "list lists", call: listLists},
		{name: "create list", call: createList},
		{name: "get list", call: getList},
		{name: "update list", call: updateList},
		{name: "delete list", call: deleteList},
		{name: "create item", call: createItem},
		{name: "get item", call: getItem},
		{name: "update item", call: updateItem},
		{name: "delete item", call: deleteItem},
	}

	for _, handler := range handlers {
		t.Run(handler.name, func(t *testing.T) {
			writer := &errorResponseWriter{header: make(http.Header), err: wantErr}
			request := httptest.NewRequest(http.MethodGet, "/", nil)

			if err := handler.call(writer, request); err != nil {
				t.Fatalf("handler returned error = %v, want nil", err)
			}
		})
	}
}
