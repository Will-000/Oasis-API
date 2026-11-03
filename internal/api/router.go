package api

import (
	"Oasis-Go/internal/api/auth"
	"Oasis-Go/internal/api/profile"

	"github.com/go-chi/chi/v5"
)

type RouterParams struct {
	Auth    auth.Handler
	Profile profile.Handler
}

func Router(jwtSecret string, handlers RouterParams) *chi.Mux {
	r := chi.NewRouter()

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/auth", handlers.Auth.RegisterRoutes)
		r.Route("/profiles", handlers.Profile.RegisterRoutes)
	})

	return r
}
