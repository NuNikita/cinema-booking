package user

import (
	"cinema-booking/auth/internal/token"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"
)

type Handler struct {
	ser          *Service
	tokenManager *token.Manager
}

func NewHandler(ser *Service, tokenManager *token.Manager) *Handler {
	return &Handler{ser: ser, tokenManager: tokenManager}
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type userResponse struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	req := RegisterRequest{}

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		log.Println(err)
		return
	}

	input := RegisterInput{
		Username: req.Username,
		Email:    req.Email,
		Password: req.Password,
	}

	user, err := h.ser.Register(r.Context(), input)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidInput):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, ErrUserAlreadyExists):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			log.Printf("register user: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	resp := userResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(w).Encode(resp)

	if err != nil {
		log.Println("Register: ", err)
	}

}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		log.Println(err)
		return
	}

	user, err := h.ser.Authenticate(r.Context(), req.Login, req.Password)

	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCredentials):
			http.Error(w, err.Error(), http.StatusUnauthorized)
		default:
			log.Printf("login user: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	AccToken, err := h.tokenManager.Generate(user.ID, user.Role)

	if err != nil {
		log.Printf("Login generate token: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	resp := loginResponse{
		AccessToken: AccToken,
		TokenType:   "Bearer",
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(resp)

	if err != nil {
		log.Printf("Login encode: %v", err)
		return
	}
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {

	id, ok := token.UserIDFromContext(r.Context())

	if !ok {
		log.Printf("me: not ok")
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	user, err := h.ser.GetProfile(r.Context(), id)

	if err != nil {
		switch {
		case errors.Is(err, ErrUserNotFound):
			http.Error(w, "user not found", http.StatusNotFound)
		default:
			log.Printf("get profile: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")

	resp := userResponse{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	err = json.NewEncoder(w).Encode(resp)

	if err != nil {
		log.Printf("handler me: %v", err)
	}
}
