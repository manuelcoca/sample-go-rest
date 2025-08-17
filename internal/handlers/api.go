package handlers

import (
	"github.com/go-chi/chi/v5"
	chimiddle "github.com/go-chi/chi/v5/middleware"

	"github.com/manuelcoca/sample-go-rest/internal/middleware"
)

func Handler(r *chi.Mux) {
	r.Use(chimiddle.StripSlashes)

	r.Use(middleware.CORS)

	r.Route("/api", func(router chi.Router) {
		router.Use(middleware.Authorization)

		router.Get("/account", GetAccount)
	})
}