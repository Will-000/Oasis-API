package api

import (
	"Oasis-Go/internal/api/auth"
	"Oasis-Go/internal/api/profile"
	"Oasis-Go/internal/api/role"

	"github.com/go-chi/chi/v5"
)

type RouterParams struct {
	Auth    auth.Handler
	Profile profile.Handler
	Role    role.Handler
}

func Router(handlers RouterParams) *chi.Mux {
	r := chi.NewRouter()

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", handlers.Auth.RegisterRoutes)
		r.Route("/profiles", handlers.Profile.RegisterRoutes)
		r.Route("/roles", handlers.Role.RegisterRoutes)
	})

	return r
}
