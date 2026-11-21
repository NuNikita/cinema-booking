package movie

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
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

	inp := MovieInput{Title: movie.Title, Description: movie.Description, DurationMinutes: movie.DurationMinutes}

	mov, err := h.service.Create(r.Context(), inp)

	if err != nil {
		writeMovieError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(mov)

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

	writeMovieJSON(w, m)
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

	if movies == nil {
		movies = make([]Movie, 0)
	}
	writeMovieJSON(w, movies)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var movieR movieRequest

	err := json.NewDecoder(r.Body).Decode(&movieR)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "invalid movie id", http.StatusBadRequest)
		return
	}

	movInp := MovieInput{
		Title:           movieR.Title,
		Description:     movieR.Description,
		DurationMinutes: movieR.DurationMinutes,
	}

	movie, err := h.service.Update(r.Context(), movInp, id)

	if err != nil {
		writeMovieError(w, err)
		return
	}

	writeMovieJSON(w, movie)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)

	if err != nil {
		http.Error(w, "invalid movie id", http.StatusBadRequest)
		return
	}

	err = h.service.Delete(r.Context(), id)

	if err != nil {
		writeMovieError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)

}

func writeMovieError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		http.Error(w, "invalid input", http.StatusBadRequest)
	case errors.Is(err, ErrMovieInUse):
		http.Error(w, "movie is used by sessions", http.StatusConflict)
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
