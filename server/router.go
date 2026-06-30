package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/cors"
	httpSwagger "github.com/swaggo/http-swagger"
	"golangpdf/config"
	"golangpdf/server/scalar"
	"golangpdf/pkg/response"
)

const (
	envDevelopment = "development"
	envStaging     = "staging"
)

// RouteRegistrar is implemented by every domain module.
type RouteRegistrar interface {
	RegisterRoutes(r chi.Router)
}

func RegisterRoutes(cfg *config.Config, modules ...RouteRegistrar) http.Handler {
	r := chi.NewRouter()

	r.Use(chiMiddleware.RealIP)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.WriteResponse(w, nil, map[string]string{"status": "ok"})
	})

	if cfg.App.Environment == envDevelopment || cfg.App.Environment == envStaging {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
		scalar.RegisterRoutes(r)
	}

	for _, mod := range modules {
		mod.RegisterRoutes(r)
	}

	c := cors.New(cors.Options{
		AllowedOrigins: cfg.HTTP.AllowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
		MaxAge:         300,
	})

	return c.Handler(r)
}
