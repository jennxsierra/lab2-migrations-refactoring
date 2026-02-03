// Filename: internal/routes/routes.go
// Package routes handles all route definitions and setup for the application
package routes

import (
	"net/http"

	"github.com/jennxsierra/lab2-jennessasierra/internal/handlers"
	"github.com/jennxsierra/lab2-jennessasierra/internal/middleware"
)

// SetupRoutes creates and configures the HTTP routes with middleware
// It registers all handlers with the provided ServeMux and applies middleware
// Returns the configured handler with middleware chained
func SetupRoutes(mux *http.ServeMux) http.Handler {
	// Register all routes with their handlers
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/about", handlers.AboutHandler)
	mux.HandleFunc("/contact", handlers.ContactHandler)
	mux.HandleFunc("/quote", handlers.QuoteHandler)

	// Chain middleware: RequestTimingMiddleware -> LoggingMiddleware -> handlers
	timingMiddleware := middleware.RequestTimingMiddleware(mux)
	fullMiddleware := middleware.LoggingMiddleware(timingMiddleware)

	return fullMiddleware
}
