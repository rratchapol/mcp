package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"go-mcp/internal/memory"
	"go-mcp/internal/note"
)

type stubNoteService struct {
	createResult *note.Note
	createErr    error
	listResult   []*note.Note
	listErr      error
	getResult    *note.Note
	getErr       error
	deleteErr    error
	updateResult *note.Note
	updateErr    error
}

func (s *stubNoteService) Create(
	_ context.Context,
	_ string,
	_ string,
) (*note.Note, error) {
	return s.createResult, s.createErr
}

func (s *stubNoteService) List(_ context.Context) ([]*note.Note, error) {
	return s.listResult, s.listErr
}

func (s *stubNoteService) Get(
	_ context.Context,
	_ int64,
) (*note.Note, error) {
	return s.getResult, s.getErr
}

func (s *stubNoteService) Delete(
	_ context.Context,
	_ int64,
) error {
	return s.deleteErr
}

func (s *stubNoteService) Update(
	_ context.Context,
	_ int64,
	_ *string,
	_ *string,
) (*note.Note, error) {
	return s.updateResult, s.updateErr
}

func newTestMux(service NoteService) *http.ServeMux {
	handler := NewHandler(service)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	return mux
}

func newTestAPI() (*http.ServeMux, *note.Service) {
	repository := memory.NewNoteRepository()
	service := note.NewService(repository)

	return newTestMux(service), service
}

func TestCreateNoteReturnsCreated(t *testing.T) {
	mux, _ := newTestAPI()

	requestBody := `{
		"title": "Learn httptest",
		"content": "Test HTTP handlers without a real server"
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusCreated,
		)
	}

	contentType := recorder.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf(
			"Content-Type = %q; want %q",
			contentType,
			"application/json",
		)
	}

	var response noteResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.ID != 1 {
		t.Errorf("response ID = %d; want 1", response.ID)
	}

	if response.Title != "Learn httptest" {
		t.Errorf(
			"response Title = %q; want %q",
			response.Title,
			"Learn httptest",
		)
	}

	if response.Content != "Test HTTP handlers without a real server" {
		t.Errorf(
			"response Content = %q; want expected content",
			response.Content,
		)
	}
}

func TestCreateNoteRejectsEmptyTitle(t *testing.T) {
	mux, _ := newTestAPI()

	requestBody := `{
		"title": "",
		"content": "Title is missing"
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusBadRequest,
		)
	}

	var response errorResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Error != "title is required" {
		t.Errorf(
			"response error = %q; want %q",
			response.Error,
			"title is required",
		)
	}
}

func TestCreateNoteRejectsInvalidJSON(t *testing.T) {
	mux, _ := newTestAPI()

	requestBody := `{"title":`

	request := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusBadRequest,
		)
	}

	var response errorResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Error != "invalid request body" {
		t.Errorf(
			"response error = %q; want %q",
			response.Error,
			"invalid request body",
		)
	}
}

func TestListNotesReturnsNotes(t *testing.T) {
	mux, service := newTestAPI()

	_, err := service.Create(
		context.Background(),
		"First note",
		"First content",
	)
	if err != nil {
		t.Fatalf("create first note: %v", err)
	}

	_, err = service.Create(
		context.Background(),
		"Second note",
		"Second content",
	)
	if err != nil {
		t.Fatalf("create second note: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodGet,
		"/notes",
		nil,
	)

	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusOK,
		)
	}

	var response []noteResponse

	err = json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if len(response) != 2 {
		t.Fatalf(
			"response contains %d notes; want 2",
			len(response),
		)
	}

	if response[0].Title != "First note" {
		t.Errorf(
			"first note Title = %q; want %q",
			response[0].Title,
			"First note",
		)
	}

	if response[1].Title != "Second note" {
		t.Errorf(
			"second note Title = %q; want %q",
			response[1].Title,
			"Second note",
		)
	}
}

func TestCreateNoteReturnsInternalServerError(t *testing.T) {
	service := &stubNoteService{
		createErr: errors.New("database unavailable"),
	}
	mux := newTestMux(service)

	requestBody := `{
		"title": "Learn Go",
		"content": "Simulate service failure"
	}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusInternalServerError,
		)
	}

	var response errorResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Error != "internal server error" {
		t.Errorf(
			"response error = %q; want %q",
			response.Error,
			"internal server error",
		)
	}
}

func TestListNotesReturnsInternalServerError(t *testing.T) {
	service := &stubNoteService{
		listErr: errors.New("database unavailable"),
	}
	mux := newTestMux(service)

	request := httptest.NewRequest(
		http.MethodGet,
		"/notes",
		nil,
	)
	request.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusInternalServerError,
		)
	}

	var response errorResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Error != "internal server error" {
		t.Errorf(
			"response error = %q; want %q",
			response.Error,
			"internal server error",
		)
	}
}

func TestGetNoteReturnsNotFound(t *testing.T) {
	service := &stubNoteService{
		getErr: note.ErrNotFound,
	}
	mux := newTestMux(service)

	request := httptest.NewRequest(
		http.MethodGet,
		"/notes/999",
		nil,
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusNotFound,
		)
	}

	var response errorResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Error != "note not found" {
		t.Errorf(
			"response error = %q; want %q",
			response.Error,
			"note not found",
		)
	}
}

func TestGetNoteRejectsInvalidID(t *testing.T) {
	service := &stubNoteService{}
	mux := newTestMux(service)

	request := httptest.NewRequest(
		http.MethodGet,
		"/notes/not-a-number",
		nil,
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusBadRequest,
		)
	}
}

func TestDeleteNoteReturnsNoContent(t *testing.T) {
	service := &stubNoteService{}
	mux := newTestMux(service)

	request := httptest.NewRequest(
		http.MethodDelete,
		"/notes/1",
		nil,
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusNoContent,
		)
	}

	if recorder.Body.Len() != 0 {
		t.Errorf(
			"response body = %q; want empty body",
			recorder.Body.String(),
		)
	}
}

func TestDeleteNoteReturnsNotFound(t *testing.T) {
	service := &stubNoteService{
		deleteErr: note.ErrNotFound,
	}
	mux := newTestMux(service)

	request := httptest.NewRequest(
		http.MethodDelete,
		"/notes/999",
		nil,
	)
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusNotFound,
		)
	}

	var response errorResponse

	err := json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Error != "note not found" {
		t.Errorf(
			"response error = %q; want %q",
			response.Error,
			"note not found",
		)
	}
}

func TestUpdateNoteChangesOnlyTitle(t *testing.T) {
	mux, service := newTestAPI()

	createdNote, err := service.Create(
		context.Background(),
		"Old title",
		"Original content",
	)
	if err != nil {
		t.Fatalf("create note: %v", err)
	}

	requestBody := `{
		"title": "New title"
	}`

	request := httptest.NewRequest(
		http.MethodPatch,
		"/notes/"+strconv.FormatInt(createdNote.ID(), 10),
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"status code = %d; want %d; body = %s",
			recorder.Code,
			http.StatusOK,
			recorder.Body.String(),
		)
	}

	var response noteResponse

	err = json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Title != "New title" {
		t.Errorf(
			"response title = %q; want %q",
			response.Title,
			"New title",
		)
	}

	if response.Content != "Original content" {
		t.Errorf(
			"response content = %q; want unchanged content",
			response.Content,
		)
	}
}

func TestUpdateNoteAllowsEmptyContent(t *testing.T) {
	mux, service := newTestAPI()

	createdNote, err := service.Create(
		context.Background(),
		"Keep this title",
		"Remove this content",
	)
	if err != nil {
		t.Fatalf("create note: %v", err)
	}

	requestBody := `{
		"content": ""
	}`

	request := httptest.NewRequest(
		http.MethodPatch,
		"/notes/"+strconv.FormatInt(createdNote.ID(), 10),
		strings.NewReader(requestBody),
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"status code = %d; want %d; body = %s",
			recorder.Code,
			http.StatusOK,
			recorder.Body.String(),
		)
	}

	var response noteResponse

	err = json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Content != "" {
		t.Errorf(
			"response content = %q; want empty string",
			response.Content,
		)
	}

	if response.Title != "Keep this title" {
		t.Errorf(
			"response title = %q; want unchanged title",
			response.Title,
		)
	}
}

func TestUpdateNoteRejectsNoFields(t *testing.T) {
	mux, service := newTestAPI()

	createdNote, err := service.Create(
		context.Background(),
		"Original title",
		"Original content",
	)
	if err != nil {
		t.Fatalf("create note: %v", err)
	}

	request := httptest.NewRequest(
		http.MethodPatch,
		"/notes/"+strconv.FormatInt(createdNote.ID(), 10),
		strings.NewReader(`{}`),
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusBadRequest,
		)
	}

	var response errorResponse

	err = json.NewDecoder(recorder.Body).Decode(&response)
	if err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if response.Error != "at least one field is required" {
		t.Errorf(
			"response error = %q; want %q",
			response.Error,
			"at least one field is required",
		)
	}
}

func TestUpdateNoteReturnsNotFound(t *testing.T) {
	service := &stubNoteService{
		updateErr: note.ErrNotFound,
	}
	mux := newTestMux(service)

	request := httptest.NewRequest(
		http.MethodPatch,
		"/notes/999",
		strings.NewReader(`{"title":"New title"}`),
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusNotFound,
		)
	}
}

func TestCreateNoteRejectsUnsupportedContentType(t *testing.T) {
	mux, _ := newTestAPI()

	request := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(`{"title":"Learn Go"}`),
	)
	request.Header.Set("Content-Type", "text/plain")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusUnsupportedMediaType {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusUnsupportedMediaType,
		)
	}
}

func TestCreateNoteRejectsOversizedBody(t *testing.T) {
	service := &stubNoteService{}
	handler := NewHandler(service, WithMaxBodyBytes(32))
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	request := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(
			`{"title":"Learn Go","content":"`+
				strings.Repeat("x", 100)+`"}`,
		),
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusRequestEntityTooLarge,
		)
	}
}

func TestCreateNoteRejectsMultipleJSONValues(t *testing.T) {
	mux, _ := newTestAPI()

	request := httptest.NewRequest(
		http.MethodPost,
		"/notes",
		strings.NewReader(
			`{"title":"First"} {"title":"Second"}`,
		),
	)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"status code = %d; want %d",
			recorder.Code,
			http.StatusBadRequest,
		)
	}
}
