// Filename: cmd/api/main.go
// Package main is the entry point for the application
package main

import (
	"log"
	"net/http"

	"github.com/jennxsierra/lab2-jennessasierra/internal/routes"
)

func main() {
	// Create a new HTTP multiplexer
	mux := http.NewServeMux()

	// Setup routes with middleware chained
	wrappedHandler := routes.SetupRoutes(mux)

	// Start the web server on port 4000
	log.Print("Starting server on :4000")
	err := http.ListenAndServe(":4000", wrappedHandler)
	log.Fatal(err)
}
