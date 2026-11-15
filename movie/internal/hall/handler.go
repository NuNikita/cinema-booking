package hall

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type Handler struct {
	serv *Service
}

func NewHandler(serv *Service) *Handler {
	return &Handler{serv: serv}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var input CreateInput

	err := json.NewDecoder(r.Body).Decode(&input)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	hall, err := h.serv.Create(r.Context(), input)

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(hall)

	if err != nil {
		log.Printf("create handler: %v", err)
	}

}

func (h *Handler) GetHallByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "id must be int", http.StatusBadRequest)
		return
	}

	hall, err := h.serv.GetHallByID(r.Context(), id)

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(hall)

	if err != nil {
		log.Printf("get hall by id handler: %v", err)
	}

}

func (h *Handler) ListHalls(w http.ResponseWriter, r *http.Request) {
	halls, err := h.serv.ListHalls(r.Context())

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(halls)

	if err != nil {
		log.Printf("list halls handler: %v", err)
	}

}

func (h *Handler) ListSeats(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "id must be int", http.StatusBadRequest)
		return
	}

	seats, err := h.serv.ListSeats(r.Context(), id)

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(seats)

	if err != nil {
		log.Printf("list seats handler: %v", err)
	}

}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, ErrHallAlreadyExists):
		http.Error(w, err.Error(), http.StatusConflict)
	case errors.Is(err, ErrHallNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)

	default:
		http.Error(w, "server error", http.StatusInternalServerError)
		log.Printf("handler error: %v", err)
	}
}
