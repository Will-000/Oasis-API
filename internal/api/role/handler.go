package role

import (
	"Oasis-Go/internal/middleware"
	"Oasis-Go/internal/util"
	"encoding/json"
	"fmt"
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
	r.Get("/", h.GetRoleHandler)
	r.Get("/list", h.GetFilteredRolesHandler)

	// Authenticated Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))

	})

	// User Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(h.service.cm.GetPrivileges().UserPrivilege))

	})

	// Moderator Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(h.service.cm.GetPrivileges().ModeratorPrivilege))

		r.Post("/", h.CreateRoleHandler)
		r.Patch("/", h.UpdateRoleHandler)
		r.Delete("/", h.DeleteRoleHandler)
	})

	// Admin Routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(h.jwtSecret))
		r.Use(middleware.RequirePrivilege(h.service.cm.GetPrivileges().AdminPrivilege))

	})

}

// Public Routes
func (h *Handler) GetRoleHandler(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	var req RoleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToRoleParameters(&req)

	// Call Service
	role, err := h.service.Get(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(role)
}

func (h *Handler) GetFilteredRolesHandler(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	query := r.URL.Query()

	req, err := ExtractRoleQueryRequest(query)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	params := ToRoleQueryParameters(req, h.service.cm.GetRoleDefault())

	// Call Service
	fmt.Printf("Filtered Roles Params: %+v\n", params)
	roles, err := h.service.ListFiltered(r.Context(), params)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]any{
		"data":   roles,
		"params": params,
	})
}

// User Routes

// Moderator Routes
func (h *Handler) CreateRoleHandler(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req RoleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToRoleParameters(&req)

	// Metadata injection
	tmp, err := util.AddToJson(params.Metadata, map[string]any{"creator_id": claims.ProfileID})
	if err == nil {
		params.Metadata = tmp
	}

	// Call Service
	role, err := h.service.Create(r.Context(), params, claims)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(role)
}

func (h *Handler) UpdateRoleHandler(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req RoleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToRoleParameters(&req)

	// Call Service
	role, err := h.service.Update(r.Context(), params, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(role)
}

func (h *Handler) DeleteRoleHandler(w http.ResponseWriter, r *http.Request) {
	// Claim extraction
	claims, ok := middleware.GetProfileClaims(r.Context())
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// Request Handling
	var req RoleRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	params := ToRoleParameters(&req)

	// Call Service
	err := h.service.Delete(r.Context(), params, claims)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}

// Admin Routes
