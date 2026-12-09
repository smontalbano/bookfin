package audiobook

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type MockRepository struct {
	audiobooks       []Audiobook
	audiobook        *Audiobook
	createdAudiobook *Audiobook
	err              error
}

func (m *MockRepository) GetAll(ctx context.Context) ([]Audiobook, error) {
	return m.audiobooks, m.err
}

func (m *MockRepository) GetByID(ctx context.Context, id int64) (*Audiobook, error) {
	if m.err != nil {
		return nil, m.err
	}

	if m.audiobook == nil || m.audiobook.ID != id {
		return nil, pgx.ErrNoRows
	}

	return m.audiobook, nil
}

func (m *MockRepository) Create(ctx context.Context, audiobook *Audiobook) error {
	if m.err != nil {
		return m.err
	}

	audiobook.ID = 1
	m.createdAudiobook = audiobook
	return nil
}

func (m *MockRepository) Update(ctx context.Context, id int64, audiobook *Audiobook) error {
	if m.err != nil {
		return m.err
	}
	if m.audiobook == nil || m.audiobook.ID != id {
		return pgx.ErrNoRows
	}

	audiobook.ID = id
	m.createdAudiobook = audiobook
	return nil
}

func (m *MockRepository) Delete(ctx context.Context, id int64) error {
	if m.err != nil {
		return m.err
	}

	if m.audiobook == nil || m.audiobook.ID != id {
		return pgx.ErrNoRows
	}

	return nil
}

func TestGetAll(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/audiobooks", nil)
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{
		audiobooks: []Audiobook{
			{
				ID:          1,
				Title:       "The Hobbit",
				Description: "A fantasy adventure",
				Authors:     []string{"J.R.R. Tolkien"},
			},
		},
	}

	handler := NewHandler(mockRepo)

	handler.GetAll(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var got []Audiobook

	err := json.NewDecoder(rr.Body).Decode(&got)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("expected 1 audiobook, got %d", len(got))
	}

	if got[0].Title != "The Hobbit" {
		t.Errorf("expected title %q, got %q", "The Hobbit", got[0].Title)
	}

}

func TestGetAllError(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/audiobooks", nil)
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{
		err: errors.New("database error"),
	}

	handler := NewHandler(mockRepo)

	handler.GetAll(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rr.Code)
	}

}

func TestGetByID(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/audiobooks/1", nil)
	rr := httptest.NewRecorder()

	expected := &Audiobook{
		ID:      1,
		Title:   "The Hobbit",
		Authors: []string{"J.R.R. Tolkien"},
	}

	mockRepo := &MockRepository{
		audiobook: expected,
	}

	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Get("/api/audiobooks/{id}", handler.GetByID)

	r.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	var got Audiobook

	err := json.NewDecoder(rr.Body).Decode(&got)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if got.Title != "The Hobbit" {
		t.Errorf("expected title %q, got %q", "The Hobbit", got.Title)
	}
}

func TestGetByIDNotFound(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/audiobooks/999", nil)
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Get("/api/audiobooks/{id}", handler.GetByID)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestGetByIDInvalidID(t *testing.T) {

	req := httptest.NewRequest(http.MethodGet, "/api/audiobooks/zz", nil)
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Get("/api/audiobooks/{id}", handler.GetByID)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestGetByIDError(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/audiobooks/1", nil)
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{
		err: errors.New("database error"),
	}

	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Get("/api/audiobooks/{id}", handler.GetByID)
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

func TestCreate(t *testing.T) {

	body := `{
		"title": "The Hobbit",
		"description": "A fantasy adventure",
		"published_at":	"1937-09-21T00:00:00Z",
		"authors":	["J.R.R. Tolkien"]
		}`

	req := httptest.NewRequest(http.MethodPost, "/api/audiobooks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	handler.Create(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status %d, got %d", http.StatusCreated, rr.Code)
	}

	if mockRepo.createdAudiobook == nil {
		t.Fatal("expected audiobook to be created")
	}

	if mockRepo.createdAudiobook.Title != "The Hobbit" {
		t.Errorf("expected title %q, got %q",
			"The Hobbit",
			mockRepo.createdAudiobook.Title,
		)
	}
}

func TestCreateInvalidJSON(t *testing.T) {

	req := httptest.NewRequest(http.MethodPost, "/api/audiobooks", strings.NewReader(`{"title": "The Hobbit"`))
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	handler.Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}

}

func TestCreateMissingDescription(t *testing.T) {

	body := `{
		"title": "The Hobbit",
		"published_at":	"1937-09-21T00:00:00Z",
		"authors":	["J.R.R. Tolkien"]
		}`

	req := httptest.NewRequest(http.MethodPost, "/api/audiobooks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	handler.Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCreateMissingPublishedAt(t *testing.T) {

	body := `{
		"title": "The Hobbit",
		"description": "A fantasy adventure",
		"authors":	["J.R.R. Tolkien"]
		}`

	req := httptest.NewRequest(http.MethodPost, "/api/audiobooks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	handler.Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCreateMissingAuthors(t *testing.T) {

	body := `{
		"title": "The Hobbit",
		"description": "A fantasy adventure",
		"published_at":	"1937-09-21T00:00:00Z"
		}`

	req := httptest.NewRequest(http.MethodPost, "/api/audiobooks", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	handler.Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestCreateInvalidInput(t *testing.T) {
	body := `{
		"description":	"A fantasy adventure",
		"authors":	["J.R.R. Tolkien"]
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/audiobooks",
		strings.NewReader(body),
	)

	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	handler.Create(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d",
			http.StatusBadRequest, rr.Code)
	}
}

func TestCreateError(t *testing.T) {

	body := `{
		"title": "The Hobbit",
		"description": "A fantasy adventure",
		"published_at":	"1937-09-21T00:00:00Z",
		"authors":	["J.R.R. Tolkien"]
		}`

	req := httptest.NewRequest(http.MethodPost, "/api/audiobooks", strings.NewReader(body))
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{
		err: errors.New("database error"),
	}
	handler := NewHandler(mockRepo)
	req.Header.Set("Content-Type", "application/json")

	handler.Create(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d",
			http.StatusInternalServerError, rr.Code)
	}
}

func TestUpdate(t *testing.T) {
	body := `{
		"title": "The Hobbit - Updated",
        "description": "An updated fantasy adventure",
        "published_at": "1937-09-21T00:00:00Z",
        "authors": ["J.R.R. Tolkien"]
	}`

	req := httptest.NewRequest(
		http.MethodPut,
		"/api/audiobooks/1",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{
		audiobook: &Audiobook{
			ID:    1,
			Title: "The Hobbit",
		},
	}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Put("/api/audiobooks/{id}", handler.Update)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
	}

	if mockRepo.createdAudiobook == nil {
		t.Fatal("expected audiobook to be updated")
	}

	if mockRepo.createdAudiobook.ID != 1 {
		t.Errorf("expected ID 1, got %d", mockRepo.createdAudiobook.ID)
	}

	if mockRepo.createdAudiobook.Title != "The Hobbit - Updated" {
		t.Errorf("expected updated title, got %q", mockRepo.createdAudiobook.Title)
	}
}

func TestUpdateNotFound(t *testing.T) {
	body := `{
        "title": "The Hobbit",
        "description": "A fantasy adventure",
        "published_at": "1937-09-21T00:00:00Z",
        "authors": ["J.R.R. Tolkien"]
    }`

	req := httptest.NewRequest(
		http.MethodPut,
		"/api/audiobooks/999",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Put("/api/audiobooks/{id}", handler.Update)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d",
			http.StatusNotFound, rr.Code)
	}
}

func TestUpdateInvalidID(t *testing.T) {

	req := httptest.NewRequest(http.MethodPut, "/api/audiobooks/zz", nil)
	rr := httptest.NewRecorder()
	req.Header.Set("Content-Type", "application/json")

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Put("/api/audiobooks/{id}", handler.Update)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestUpdateInvalidJSON(t *testing.T) {

	req := httptest.NewRequest(http.MethodPut, "/api/audiobooks/1", strings.NewReader(`{"title": "The Hobbit"`))
	rr := httptest.NewRecorder()
	req.Header.Set("Content-Type", "application/json")

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Put("/api/audiobooks/{id}", handler.Update)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestUpdateMissingTitle(t *testing.T) {

	body := `{
        "description": "An updated fantasy adventure",
        "published_at": "1937-09-21T00:00:00Z",
        "authors": ["J.R.R. Tolkien"]
	}`

	req := httptest.NewRequest(http.MethodPut, "/api/audiobooks/1", strings.NewReader(body))
	rr := httptest.NewRecorder()
	req.Header.Set("Content-Type", "application/json")

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Put("/api/audiobooks/{id}", handler.Update)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestUpdateMissingDescription(t *testing.T) {

	body := `{
		"title": "The Hobbit - Updated",
        "published_at": "1937-09-21T00:00:00Z",
        "authors": ["J.R.R. Tolkien"]
	}`

	req := httptest.NewRequest(http.MethodPut, "/api/audiobooks/1", strings.NewReader(body))
	rr := httptest.NewRecorder()
	req.Header.Set("Content-Type", "application/json")

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Put("/api/audiobooks/{id}", handler.Update)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestUpdateMissingPublishedAt(t *testing.T) {

	body := `{
		"title": "The Hobbit - Updated",
        "description": "An updated fantasy adventure",
        "authors": ["J.R.R. Tolkien"]
	}`

	req := httptest.NewRequest(http.MethodPut, "/api/audiobooks/1", strings.NewReader(body))
	rr := httptest.NewRecorder()
	req.Header.Set("Content-Type", "application/json")

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Put("/api/audiobooks/{id}", handler.Update)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestUpdateMissingAuthors(t *testing.T) {

	body := `{
		"title": "The Hobbit - Updated",
        "description": "An updated fantasy adventure",
        "published_at": "1937-09-21T00:00:00Z"
	}`

	req := httptest.NewRequest(http.MethodPut, "/api/audiobooks/1", strings.NewReader(body))
	rr := httptest.NewRecorder()
	req.Header.Set("Content-Type", "application/json")

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Put("/api/audiobooks/{id}", handler.Update)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestUpdateError(t *testing.T) {

	body := `{
    	"title": "The Hobbit - Updated",
   		"description": "An updated fantasy adventure",
    	"published_at": "1937-09-21T00:00:00Z",
    	"authors": ["J.R.R. Tolkien"]
		}`

	req := httptest.NewRequest(http.MethodPut, "/api/audiobooks/1", strings.NewReader(body))
	rr := httptest.NewRecorder()
	req.Header.Set("Content-Type", "application/json")

	mockRepo := &MockRepository{
		err: errors.New("database error"),
	}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Put("/api/audiobooks/{id}", handler.Update)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

func TestDelete(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/audiobooks/1",
		nil,
	)

	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{
		audiobook: &Audiobook{
			ID:    1,
			Title: "The Hobbit",
		},
	}

	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Delete("/api/audiobooks/{id}", handler.Delete)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNoContent {
		t.Errorf("expected status %d, got %d",
			http.StatusNoContent, rr.Code)
	}
}

func TestDeleteInvalidID(t *testing.T) {

	req := httptest.NewRequest(http.MethodDelete, "/api/audiobooks/zz", nil)
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Delete("/api/audiobooks/{id}", handler.Delete)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestDeleteError(t *testing.T) {

	req := httptest.NewRequest(http.MethodDelete, "/api/audiobooks/1", nil)
	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{
		err: errors.New("database error"),
	}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Delete("/api/audiobooks/{id}", handler.Delete)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("expected status %d, got %d", http.StatusInternalServerError, rr.Code)
	}
}

func TestDeleteNotFound(t *testing.T) {
	req := httptest.NewRequest(
		http.MethodDelete,
		"/api/audiobooks/999",
		nil,
	)

	rr := httptest.NewRecorder()

	mockRepo := &MockRepository{}
	handler := NewHandler(mockRepo)

	r := chi.NewRouter()
	r.Delete("/api/audiobooks/{id}", handler.Delete)

	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status %d, got %d",
			http.StatusNotFound, rr.Code)
	}
}
