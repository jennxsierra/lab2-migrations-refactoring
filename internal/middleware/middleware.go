// Filename: internal/middleware/middleware.go
// Package middleware contains HTTP middleware functions for request processing
package middleware

import (
	"fmt"
	"net/http"
	"time"
)

// LoggingMiddleware logs the HTTP method, path, and timestamp for each request
// It wraps the provided http.Handler and logs details before passing the request through
func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Log the HTTP method, path, and current timestamp
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		fmt.Printf("[%s] %s %s\n", timestamp, r.Method, r.URL.Path)

		// Call the next handler in the chain
		next.ServeHTTP(w, r)
	})
}

// RequestTimingMiddleware measures and logs how long each request takes to process
// It wraps the provided http.Handler and records the duration of request processing
func RequestTimingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Record the start time
		startTime := time.Now()

		// Call the next handler in the chain
		next.ServeHTTP(w, r)

		// Calculate the duration
		duration := time.Since(startTime)

		// Log the request path and duration
		fmt.Printf("Request to %s completed in %v\n", r.URL.Path, duration)
	})
}
