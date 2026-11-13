package profile

import (
	"Oasis-Go/internal/api/profile/collections"
	"Oasis-Go/internal/api/profile/media"
	"Oasis-Go/internal/api/profile/relationships"
	"Oasis-Go/internal/middleware"
	"encoding/json"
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
	// Inherits
	collectionServices := collections.NewService(h.service.queries, h.service.cm)
	collectionHandler := collections.NewHandler(collectionServices, h.jwtSecret)

	mediaServices := media.NewService(h.service.queries, h.service.cm)
	mediaHandler := media.NewHandler(mediaServices, h.jwtSecret)

	relationshipServices := relationships.NewService(h.service.queries, h.service.cm)
	relationshipHandler := relationships.NewHandler(relationshipServices, h.jwtSecret)

	r.Route("/collection", collectionHandler.RegisterRoutes)
	r.Route("/media", mediaHandler.RegisterRoutes)
	r.Route("/relation", relationshipHandler.RegisterRoutes)

	// Public Routes
	r.Get("/", h.GetProfile)

	// Authenticated Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))

	})

	// User Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(h.service.cm.GetPrivileges().UserPrivilege))

		r.Patch("/", h.UpdateProfile)
		r.Patch("/handle", h.UpdateProfileHandle)
		r.Patch("/recover", h.RecoverProfile)
		r.Delete("/", h.DeactivateProfile)
		r.Delete("/delete", h.DeleteProfile)
	})

	// Moderator Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(h.service.cm.GetPrivileges().ModeratorPrivilege))

	})

	// Admin Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(h.service.cm.GetPrivileges().AdminPrivilege))

		r.Patch("/role", h.UpdateProfileRole)
	})

}

// Public
func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	var req ProfileRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToProfileParameters(&req)

	// Call Service
	profile, err := h.service.Get(r.Context(), params)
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

// User
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req ProfileRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToProfileParameters(&req)

	// Call Service
	profile, err := h.service.Update(r.Context(), params, claims)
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
	var req ProfileRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToProfileParameters(&req)

	// Call Service
	profile, err := h.service.UpdateHandle(r.Context(), params, claims)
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
	var req ProfileRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToProfileParameters(&req)

	// Call Service
	profile, err := h.service.RecoverUser(r.Context(), params, claims)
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
	var req ProfileRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToProfileParameters(&req)

	// Call Service
	err := h.service.Deactivate(r.Context(), params, claims)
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
	var req ProfileRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToProfileParameters(&req)

	// Call Service
	err := h.service.Delete(r.Context(), params, claims)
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
	var req ProfileRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToProfileParameters(&req)

	// Call Service
	profile, err := h.service.UpdateRole(r.Context(), params, claims)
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
