package library

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	libraries, err := h.service.GetAll(r.Context())
	if err != nil {
		http.Error(w, "Unable to retrieve libraries", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(libraries)

}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid library ID", http.StatusBadRequest)
		return
	}

	library, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Library not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Unable to retrieve library", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(library)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var library Library

	if err := json.NewDecoder(r.Body).Decode(&library); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	if err := h.service.Create(r.Context(), &library); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader((http.StatusCreated))

	json.NewEncoder(w).Encode(library)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil {
		http.Error(w, "Invalid library ID", http.StatusBadRequest)
		return
	}

	var library Library

	if err = json.NewDecoder(r.Body).Decode(&library); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	library.ID = id

	if err = h.service.Update(r.Context(), &library); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(library)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)

	if err != nil {
		http.Error(w, "Invalid library ID", http.StatusBadRequest)
		return
	}

	if err = h.service.Delete(r.Context(), id); err != nil {
		if id <= 0 {
			http.Error(w, "Invalid library ID", http.StatusBadRequest)
			return
		}

		http.Error(w, "Unable to delete library", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Scan(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		http.Error(w, "Invalid library ID", http.StatusBadRequest)
	}

	files, err := h.service.Scan(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Library not found", http.StatusNotFound)
			return
		}

		http.Error(w, "Unable to scan library", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}
