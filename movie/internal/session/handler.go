package session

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
	var input SessionInput
	err := json.NewDecoder(r.Body).Decode(&input)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	session, err := h.serv.Create(r.Context(), input)

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	if err := json.NewEncoder(w).Encode(session); err != nil {
		log.Printf("create handler: %v", err)
	}

}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var input SessionInput
	err := json.NewDecoder(r.Body).Decode(&input)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "id must be int", http.StatusBadRequest)
		return
	}

	session, err := h.serv.Update(r.Context(), input, id)

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(session); err != nil {
		log.Printf("update encode: %v", err)
	}

}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "id must be int", http.StatusBadRequest)
		return
	}

	err = h.serv.Delete(r.Context(), id)

	if err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (h *Handler) AdminList(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query()

	limit, offset := 20, 0

	if query.Has("limit") {
		value, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		limit = value
	}

	if query.Has("offset") {
		value, err := strconv.Atoi(query.Get("offset"))
		if err != nil {
			http.Error(w, "invalid offset", http.StatusBadRequest)
			return
		}
		offset = value
	}

	sessions, err := h.serv.AdminList(r.Context(), limit, offset)

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(sessions); err != nil {
		log.Printf("admin list encode: %v", err)
	}

}

func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	id, err :=strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "id must be int", http.StatusBadRequest)
		return
	}

	err = h.serv.Publish(r.Context(), id)

	if err != nil {
		writeError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {

	query := r.URL.Query()

	limit, offset := 20, 0

	if query.Has("limit") {
		value, err := strconv.Atoi(query.Get("limit"))
		if err != nil {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
		limit = value
	}

	if query.Has("offset") {
		value, err := strconv.Atoi(query.Get("offset"))
		if err != nil {
			http.Error(w, "invalid offset", http.StatusBadRequest)
			return
		}
		offset = value
	}

	sessions, err := h.serv.List(r.Context(), limit, offset)

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(sessions); err != nil {
		log.Printf("list encode: %v", err)
	}

}

func (h *Handler) AdminGetByID(w http.ResponseWriter, r *http.Request) {
	id, err :=strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "id must be int", http.StatusBadRequest)
		return
	}

	session, err := h.serv.AdminGetByID(r.Context(), id)

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	if err := json.NewEncoder(w).Encode(session); err != nil {
		log.Printf("adm get by id handler: %v", err)
	}

}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err :=strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "id must be int", http.StatusBadRequest)
		return
	}

	session, err := h.serv.GetByID(r.Context(), id)

	if err != nil {
		writeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	if err := json.NewEncoder(w).Encode(session); err != nil {
		log.Printf("get by id handler: %v", err)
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
	case errors.Is(err, ErrMovieNotFound) || errors.Is(err, ErrHallNotFound) || errors.Is(err, ErrSessionNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	case errors.Is(err, ErrScheduleConflict) || errors.Is(err, ErrSessionPublished) || errors.Is(err, ErrSessionStarted):
		http.Error(w, err.Error(), http.StatusConflict)
	default:
		http.Error(w, "server error", http.StatusInternalServerError)
		log.Printf("create session: %v", err)
	}
}
