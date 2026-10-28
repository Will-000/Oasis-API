package role

import (
	"Oasis-Go/internal/middleware"
	"Oasis-Go/internal/util"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) RegisterPublicRoutes(r chi.Router) {
	r.Get("/role/{id}", h.GetRoleHandler)
	r.Get("/role", h.GetFilteredRolesHandler)
}

func (h *Handler) RegisterUserRoutes(r chi.Router) {
}

func (h *Handler) RegisterModeratorRoutes(r chi.Router) {
	r.Post("/role", h.CreateRoleHandler)
	r.Patch("/role/{id}", h.UpdateRoleHandler)
	r.Delete("/role/{id}", h.DeleteRoleHandler)
}

func (h *Handler) RegisterAdminRoutes(r chi.Router) {
}

// Public Routes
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

func (h *Handler) GetFilteredRolesHandler(w http.ResponseWriter, r *http.Request) {
	// Request Handling
	query := r.URL.Query()

	var params ListParams
	var err error

	params.Limit, err = util.UrlToInt32(query, "limit")
	if err != nil {
		http.Error(w, "Invalid limit parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	params.Offset, err = util.UrlToInt32(query, "offset")
	if err != nil {
		http.Error(w, "Invalid offset parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	params.Sort = util.UrlToString(query, "sort")
	params.Query = util.UrlToString(query, "query")

	params.MinID, err = util.UrlToInt32(query, "min_id")
	if err != nil {
		http.Error(w, "Invalid min_id parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	params.MaxID, err = util.UrlToInt32(query, "max_id")
	if err != nil {
		http.Error(w, "Invalid max_id parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	params.MinPrivilege, err = util.UrlToInt32(query, "min_privilege")
	if err != nil {
		http.Error(w, "Invalid min_privilege parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	params.MaxPrivilege, err = util.UrlToInt32(query, "max_privilege")
	if err != nil {
		http.Error(w, "Invalid max_privilege parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	params.MinCreated, err = util.UrlToTimestamptz(query, "min_created")
	if err != nil {
		http.Error(w, "Invalid min_created parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	params.MaxCreated, err = util.UrlToTimestamptz(query, "max_created")
	if err != nil {
		http.Error(w, "Invalid max_created parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	params.MinModified, err = util.UrlToTimestamptz(query, "min_modified")
	if err != nil {
		http.Error(w, "Invalid min_modified parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	params.MaxModified, err = util.UrlToTimestamptz(query, "max_modified")
	if err != nil {
		http.Error(w, "Invalid max_modified parameter: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Call Service
	fmt.Printf("Filtered Roles Params: %+v\n", params)
	roles, err := h.service.ListFilteredRoles(r.Context(), params)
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
	claims, ok := r.Context().Value(middleware.UserContextKey).(jwt.MapClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userID := int32(userIDFloat)

	userPrivilegeFloat, ok := claims["privilege"].(float64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userPrivilege := int32(userPrivilegeFloat)

	// Request Handling
	var req struct {
		Name      string          `json:"name"`
		Privilege int32           `json:"privilege"`
		Metadata  json.RawMessage `json:"metadata,omitempty"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Metadata injection
	tmp, err := util.AddToJson(req.Metadata, map[string]any{"creator_id": userID})
	if err == nil {
		req.Metadata = tmp
	}

	// Call Service
	role, err := h.service.CreateRole(r.Context(), req.Name, req.Privilege, req.Metadata, userPrivilege)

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
	claims, ok := r.Context().Value(middleware.UserContextKey).(jwt.MapClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userPrivilegeFloat, ok := claims["privilege"].(float64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userPrivilege := int32(userPrivilegeFloat)

	// Request Handling
	var req struct {
		ID       int32           `json:"id"`
		Name     string          `json:"name"`
		Metadata json.RawMessage `json:"metadata"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	role, err := h.service.UpdateRole(r.Context(), req.ID, req.Name, req.Metadata, userPrivilege)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(role)
}

func (h *Handler) DeleteRoleHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(middleware.UserContextKey).(jwt.MapClaims)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	userPrivilegeFloat, ok := claims["privilege"].(float64)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userPrivilege := int32(userPrivilegeFloat)

	// Request Handling
	var req struct {
		ID int32 `json:"id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// Call Service
	err := h.service.DeleteRole(r.Context(), req.ID, userPrivilege)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}

// Admin Routes
