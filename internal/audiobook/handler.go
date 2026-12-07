package audiobook

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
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
	if err != nil {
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
