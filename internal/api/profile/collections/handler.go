package collections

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

		r.Post("/", h.CreateState)
		r.Get("/", h.GetState)
		r.Patch("/upsert", h.UpsertState)
		r.Patch("/permission", h.UpdatePermissionState)
		r.Delete("/", h.DeleteState)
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
func (h *Handler) CreateState(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req CollectionStateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToCollectionStateParameter(&req)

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

func (h *Handler) GetState(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req CollectionStateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToCollectionStateParameter(&req)

	// Call Service
	profile, err := h.service.Get(r.Context(), params, claims)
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

func (h *Handler) UpsertState(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req CollectionStateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToCollectionStateParameter(&req)

	// Call Service
	profile, err := h.service.Upsert(r.Context(), params, claims)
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

func (h *Handler) UpdatePermissionState(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req CollectionStateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToCollectionStateParameter(&req)

	// Call Service
	profile, err := h.service.UpdatePermission(r.Context(), params, claims)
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

func (h *Handler) DeleteState(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	// Request Handling
	var req CollectionStateRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToCollectionStateParameter(&req)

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
