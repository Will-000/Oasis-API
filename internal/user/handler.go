package user

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/users", h.CreateUserHandler)
	// r.Get("/users/{id}", h.GetUserHandler)
	// r.Patch("/users/{id}", h.UpdateUserHandler)
	// r.Delete("/users/{id}", h.DeleteUserHandler)
}

func (h *Handler) CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	var req struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	user, err := h.service.queries.CreateUserBasic(r.Context(), req.Name)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}
