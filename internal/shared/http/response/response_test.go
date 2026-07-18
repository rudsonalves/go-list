package httpresponse

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteError(t *testing.T) {
	recorder := httptest.NewRecorder()
	details := []FieldError{
		{Field: "name", Message: "é obrigatório"},
	}

	WriteError(
		recorder,
		http.StatusBadRequest,
		"VALIDATION_ERROR",
		"Dados inválidos.",
		"request-123",
		details,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}

	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want %q", got, "application/json")
	}

	var got ErrorResponse
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if got.Error.Code != "VALIDATION_ERROR" {
		t.Errorf("error.code = %q, want %q", got.Error.Code, "VALIDATION_ERROR")
	}
	if got.Error.Message != "Dados inválidos." {
		t.Errorf("error.message = %q, want %q", got.Error.Message, "Dados inválidos.")
	}
	if got.Error.RequestID != "request-123" {
		t.Errorf("error.request_id = %q, want %q", got.Error.RequestID, "request-123")
	}
	if len(got.Error.Details) != 1 || got.Error.Details[0] != details[0] {
		t.Errorf("error.details = %#v, want %#v", got.Error.Details, details)
	}
}

type failingResponseWriter struct {
	header http.Header
	status int
	err    error
}

func (w *failingResponseWriter) Header() http.Header {
	return w.header
}

func (w *failingResponseWriter) WriteHeader(status int) {
	w.status = status
}

func (w *failingResponseWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func TestWriteErrorHandlesResponseWriteFailure(t *testing.T) {
	wantErr := errors.New("client disconnected")
	writer := &failingResponseWriter{
		header: make(http.Header),
		err:    wantErr,
	}

	WriteError(
		writer,
		http.StatusInternalServerError,
		"INTERNAL_ERROR",
		"Erro interno do servidor.",
		"request-123",
		nil,
	)

	if writer.status != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d", writer.status, http.StatusInternalServerError)
	}
	if got := writer.header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
}

func TestWriteErrorOmitsEmptyOptionalFields(t *testing.T) {
	recorder := httptest.NewRecorder()

	WriteError(
		recorder,
		http.StatusInternalServerError,
		"INTERNAL_ERROR",
		"Erro interno do servidor.",
		"",
		nil,
	)

	var got map[string]map[string]json.RawMessage
	if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	errorBody, ok := got["error"]
	if !ok {
		t.Fatal("response does not contain error envelope")
	}
	if _, ok := errorBody["request_id"]; ok {
		t.Error("error.request_id should be omitted when empty")
	}
	if _, ok := errorBody["details"]; ok {
		t.Error("error.details should be omitted when empty")
	}
}
