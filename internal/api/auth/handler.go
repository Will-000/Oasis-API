package auth

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service   *Service
	jwtSecret []byte
}

func NewHandler(s *Service, jwtSecret []byte) *Handler {
	return &Handler{
		service:   s,
		jwtSecret: jwtSecret,
	}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.LoginHandler)
	r.Patch("/", h.RefreshHandler)
}

func (h *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	var req LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	req.UserAgent = r.Header.Get("User-Agent")

	var existingToken string
	if cookie, err := r.Cookie("refresh_token"); err == nil {
		existingToken = cookie.Value
	}

	// Call Service
	response, err := h.service.Login(r.Context(), req, existingToken)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    response.RefreshToken,
		HttpOnly: true,
		Secure:   true,
		Path:     "/api/v1",
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"profiles":             response.Profiles,
		"active_profile_token": response.ActiveProfileToken,
	})
}

func (h *Handler) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	// Cookie extraction
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		http.Error(w, "Missing refresh token cookie", http.StatusUnauthorized)
		return
	}
	rawToken := cookie.Value

	// Request Handling
	var req struct {
		ActiveProfileToken string `json:"active_profile_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	active_profile_token, err := h.service.jwtManager.VerifyProfileToken(req.ActiveProfileToken)
	if err != nil {
		http.Error(w, "Invalid request token", http.StatusBadRequest)
		return
	}

	// Call Service
	newToken, err := h.service.RefreshToken(r.Context(), rawToken, *active_profile_token)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"active_profile_token": newToken,
	})
}
