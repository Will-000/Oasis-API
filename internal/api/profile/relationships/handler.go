package relationships

import (
	"Oasis-Go/internal/middleware"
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
	// Public Routes

	// Authenticated Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))

	})

	// User Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(h.service.cm.GetPrivileges().UserPrivilege))

		r.Post("/", h.CreateRelationship)
		r.Get("/", h.GetRelationship)
		r.Patch("/", h.UpdateRelationship)
		r.Delete("/", h.DeleteRelationship)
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

	})

}

// Public

// Authenticated

// User
func (h *Handler) CreateRelationship(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req RelationshipRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToRelationParameter(&req)

	// Call Service
	profile, err := h.service.Create(r.Context(), params, claims)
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

func (h *Handler) GetRelationship(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req RelationshipRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToRelationParameter(&req)

	// Call Service
	profile, err := h.service.Get(r.Context(), params, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"data": profile,
	})
}

func (h *Handler) UpdateRelationship(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req RelationshipRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToRelationParameter(&req)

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

func (h *Handler) DeleteRelationship(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	// Request Handling
	var req RelationshipRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToRelationParameter(&req)

	// Call Service
	err := h.service.Delete(r.Context(), params, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

// Moderator

// Admin
