package profile

import (
	"Oasis-Go/internal/config"
	"Oasis-Go/internal/middleware"
	"encoding/json"
	"fmt"
	"log"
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
	// Public Routes
	r.Get("/", h.GetProfile)

	// Authenticated Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))

		r.Post("/", h.CreateProfile)
	})

	// User Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(config.PrivilegeUser))

		r.Patch("/", h.UpdateProfile)
		r.Patch("/handle", h.UpdateProfileHandle)
		r.Patch("/recover", h.RecoverProfile)
		r.Delete("/", h.DeactivateProfile)
		r.Delete("/delete", h.DeleteProfile)
	})

	// Moderator Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(config.PrivilegeModerator))

	})

	// Admin Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(config.PrivilegeAdmin))

		r.Patch("/role", h.UpdateProfileRole)
	})

}

// Public
func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	var req struct {
		ID int32 `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	profile, err := h.service.Get(r.Context(), req.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"data": profile,
	})
}

// Authenticated
func (h *Handler) CreateProfile(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req CreateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	profile, err := h.service.Create(r.Context(), req, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"data": profile,
	})
}

// User
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req UpdateUserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request payload: %v", err), http.StatusBadRequest)
		return
	}

	// Call Service
	profile, err := h.service.Update(r.Context(), req, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"data": profile,
	})
}

func (h *Handler) UpdateProfileHandle(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req struct {
		ID     int32  `json:"id"`
		Handle string `json:"handle"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	profile, err := h.service.UpdateHandle(r.Context(), req.ID, req.Handle, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"data": profile,
	})
}

func (h *Handler) RecoverProfile(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req struct {
		ID int32 `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	profile, err := h.service.RecoverUser(r.Context(), req.ID, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"data": profile,
	})
}

func (h *Handler) DeactivateProfile(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req struct {
		ID int32 `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	err := h.service.Deactivate(r.Context(), req.ID, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req struct {
		ID int32 `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	err := h.service.Delete(r.Context(), req.ID, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
}

// Moderator

// Admin
func (h *Handler) UpdateProfileRole(w http.ResponseWriter, r *http.Request) {
	log.Println("Check 1")
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		log.Println("Check 2")
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req struct {
		ID     int32 `json:"id"`
		RoleID int32 `json:"role_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		log.Println("Check 3")
		return
	}

	// Call Service
	profile, err := h.service.UpdateRole(r.Context(), req.ID, req.RoleID, claims)
	if err != nil {
		log.Println("Check 4")
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Check 5")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{
		"data": profile,
	})
}
