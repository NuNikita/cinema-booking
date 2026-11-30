package booking

import (
	"cinema-booking/booking/internal/movieclient"
	"cinema-booking/booking/internal/token"
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	identity, ok := token.IdentityFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	var input CreateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	b, err := h.service.Create(r.Context(), identity.ID, input)
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(b); err != nil {
		log.Printf("encode booking: %v", err)
	}
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		http.Error(w, "invalid input", http.StatusBadRequest)
	case errors.Is(err, movieclient.ErrSessionNotFound), errors.Is(err, ErrSeatNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrSessionNotBookable), errors.Is(err, ErrSeatAlreadyBooked):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, movieclient.ErrMovieUnavailable):
		log.Printf("create booking: %v", err)
		http.Error(w, "movie service unavailable", http.StatusServiceUnavailable)
	default:
		log.Printf("create booking: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
