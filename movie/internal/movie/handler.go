package movie

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

type movieResponse struct {
	ID              int64     `json:"id"`
	Title           string    `json:"title"`
	Description     string    `json:"description"`
	DurationMinutes int       `json:"duration_minutes"`
	CreatedAt       time.Time `json:"created_at"`
}

type movieRequest struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	DurationMinutes int    `json:"duration_minutes"`
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	movie := &movieRequest{}

	err := json.NewDecoder(r.Body).Decode(movie)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	inp := CreateInput{Title: movie.Title, Description: movie.Description, DurationMinutes: movie.DurationMinutes}

	mov, err := h.service.Create(r.Context(), inp)

	if err != nil {
		writeMovieError(w, err)
		return
	}

	resp := movieResponse{
		ID:              mov.ID,
		Title:           mov.Title,
		Description:     mov.Description,
		DurationMinutes: mov.DurationMinutes,
		CreatedAt:       mov.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(resp)

	if err != nil {
		log.Printf("encode created movie: %v", err)
	}

}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "invalid movie id", http.StatusBadRequest)
		return
	}

	m, err := h.service.GetByID(r.Context(), id)
	if err != nil {
		writeMovieError(w, err)
		return
	}

	writeMovieJSON(w, toMovieResponse(*m))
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

	movies, err := h.service.List(r.Context(), limit, offset)
	if err != nil {
		writeMovieError(w, err)
		return
	}

	response := make([]movieResponse, 0, len(movies))
	for _, m := range movies {
		response = append(response, toMovieResponse(m))
	}

	writeMovieJSON(w, response)
}

func toMovieResponse(m Movie) movieResponse {
	return movieResponse{
		ID:              m.ID,
		Title:           m.Title,
		Description:     m.Description,
		DurationMinutes: m.DurationMinutes,
		CreatedAt:       m.CreatedAt,
	}
}

func writeMovieError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		http.Error(w, "invalid input", http.StatusBadRequest)
	case errors.Is(err, ErrMovieNotFound):
		http.Error(w, "movie not found", http.StatusNotFound)
	default:
		log.Printf("movie request: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func writeMovieJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("encode movie response: %v", err)
	}
}
