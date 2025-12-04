// Package handlers provides HTTP handlers for the todo application.
package handlers

import (
	"net/http"

	"github.com/todo-cursor/services"
)

// SetupRoutes creates the HTTP router with all routes registered.
// CRITICAL: Production and tests MUST use the SAME routing configuration.
// This ensures tests validate actual routing behavior (Constitution Principle IV).
func SetupRoutes(todoService services.TodoService) http.Handler {
	mux := http.NewServeMux()
	handler := NewTodoHandler(todoService)

	// Register routes using HTTP path patterns (Go 1.22+)
	// Pattern includes method for type-safe routing
	mux.HandleFunc("POST /api/todos", handler.Create)
	mux.HandleFunc("GET /api/todos", handler.List)
	mux.HandleFunc("GET /api/todos/{id}", handler.Get)
	mux.HandleFunc("PATCH /api/todos/{id}", handler.Update)
	mux.HandleFunc("DELETE /api/todos/{id}", handler.Delete)

	// Apply middleware
	return ApplyMiddleware(mux)
}

