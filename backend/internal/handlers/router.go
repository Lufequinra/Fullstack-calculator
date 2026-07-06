package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/example/fullstack-calculator/backend/internal/middleware"
	"github.com/example/fullstack-calculator/backend/internal/service"
)

// NewRouter builds the application's HTTP router with all routes and
// middleware wired up.
func NewRouter(svc *service.CalculatorService) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logging)
	r.Use(middleware.CORS)

	calcHandler := NewCalculatorHandler(svc)

	r.Get("/api/health", Health)
	r.Post("/api/calculate", calcHandler.Calculate)

	return r
}
