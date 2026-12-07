package audiobook

import (
	"encoding/json"
	"net/http"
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
