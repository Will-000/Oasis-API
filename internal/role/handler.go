package role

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
	r.Post("/role", h.CreateRoleHandler)
	r.Get("/role", h.GetRolesHandler)
	r.Get("/role/{id}", h.GetRoleHandler)
	r.Patch("/role/{id}", h.UpdateRoleHandler)
	r.Delete("/role/{id}", h.DeleteRoleHandler)
}

func (h *Handler) CreateRoleHandler(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	var req struct {
		Name     string `json:"name"`
		Metadata []byte `json:"metadata,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	role, err := h.service.CreateRole(r.Context(), req.Name, req.Metadata)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(role)
}

func (h *Handler) GetRoleHandler(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	var req struct {
		ID int32 `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	role, err := h.service.GetRole(r.Context(), req.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(role)
}

func (h *Handler) GetRolesHandler(w http.ResponseWriter, r *http.Request) {
	// Call Service
	role, err := h.service.GetRoles(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(role)
}

func (h *Handler) UpdateRoleHandler(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	var req struct {
		ID       int32  `json:"id"`
		Name     string `json:"name"`
		Metadata []byte `json:"metadata"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	role, err := h.service.UpdateRole(r.Context(), req.ID, req.Name, req.Metadata)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(role)
}

func (h *Handler) DeleteRoleHandler(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	var req struct {
		ID int32 `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	err := h.service.DeleteRole(r.Context(), req.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}
