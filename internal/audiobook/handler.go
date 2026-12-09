package audiobook

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type RepositoryInterface interface {
	GetAll(ctx context.Context) ([]Audiobook, error)
	GetByID(ctx context.Context, id int64) (*Audiobook, error)
	Create(ctx context.Context, audiobook *Audiobook) error
	Update(ctx context.Context, id int64, audiobook *Audiobook) error
	Delete(ctx context.Context, id int64) error
}
type Handler struct {
	repo RepositoryInterface
}

func NewHandler(repo RepositoryInterface) *Handler {
	return &Handler{
		repo: repo,
	}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	audiobooks, err := h.repo.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Unable to retrieve audiobooks", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(audiobooks); err != nil {
		http.Error(w, "Unable to encode audiobooks", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid audiobook ID", http.StatusBadRequest)
		return
	}

	audiobook, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Audiobook not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Unable to retrieve audiobook", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(audiobook); err != nil {
		http.Error(w, "Unable to encode audiobook", http.StatusInternalServerError)
		return
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var audiobook Audiobook

	err := json.NewDecoder(r.Body).Decode(&audiobook)
	if err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	if audiobook.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	if audiobook.Description == "" {
		http.Error(w, "Description is required", http.StatusBadRequest)
		return
	}

	if audiobook.PublishedAt.IsZero() {
		http.Error(w, "Published date is required", http.StatusBadRequest)
		return
	}

	if len(audiobook.Authors) == 0 {
		http.Error(w, "At least one author is required", http.StatusBadRequest)
		return
	}

	err = h.repo.Create(r.Context(), &audiobook)
	if err != nil {
		http.Error(w, "Unable to create audiobook", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(audiobook); err != nil {
		log.Println("Unable to encode audiobook:", err)
		return
	}
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid audiobook ID", http.StatusBadRequest)
		return
	}

	var audiobook Audiobook

	err = json.NewDecoder(r.Body).Decode(&audiobook)
	if err != nil {
		http.Error(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}

	if audiobook.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	if audiobook.Description == "" {
		http.Error(w, "Description is required", http.StatusBadRequest)
		return
	}

	if audiobook.PublishedAt.IsZero() {
		http.Error(w, "Published date is required", http.StatusBadRequest)
		return
	}

	if len(audiobook.Authors) == 0 {
		http.Error(w, "At least one author is required", http.StatusBadRequest)
		return
	}
	err = h.repo.Update(r.Context(), id, &audiobook)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Audiobook not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Unable to update audiobook", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(audiobook); err != nil {
		log.Println("Unable to encode audiobook:", err)
		return
	}

}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid audiobook ID", http.StatusBadRequest)
		return
	}

	err = h.repo.Delete(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Audiobook not found", http.StatusNotFound)
			return
		}
		log.Println("Unable to delete audiobook:", err)
		http.Error(w, "Unable to delete audiobook", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
