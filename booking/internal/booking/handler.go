package booking

import (
	"cinema-booking/booking/internal/movieclient"
	"cinema-booking/booking/internal/token"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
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
	case errors.Is(err, ErrBookingNotFound), errors.Is(err, movieclient.ErrSessionNotFound), errors.Is(err, ErrSeatNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrCancellationNotAllowed), errors.Is(err, ErrSessionNotBookable), errors.Is(err, ErrSeatAlreadyBooked):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, movieclient.ErrMovieUnavailable):
		log.Printf("create booking: %v", err)
		http.Error(w, "movie service unavailable", http.StatusServiceUnavailable)
	default:
		log.Printf("create booking: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	identity, ok := token.IdentityFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	limit, offset := 20, 0
	query := r.URL.Query()
	for name, target := range map[string]*int{"limit": &limit, "offset": &offset} {
		if query.Has(name) {
			value, err := strconv.Atoi(query.Get(name))
			if err != nil {
				http.Error(w, "invalid "+name, http.StatusBadRequest)
				return
			}
			*target = value
		}
	}
	bookings, err := h.service.ListByUser(r.Context(), identity.ID, limit, offset)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, bookings)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	identity, ok := token.IdentityFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid booking id", http.StatusBadRequest)
		return
	}
	b, err := h.service.GetByID(r.Context(), id, identity.ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, b)
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode booking response: %v", err)
	}
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	identity, ok := token.IdentityFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid booking id", http.StatusBadRequest)
		return
	}
	if err := h.service.Cancel(r.Context(), id, identity.ID); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListBookedSeats(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid session id", http.StatusBadRequest)
		return
	}
	seats, err := h.service.ListBookedSeats(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, seats)
}
