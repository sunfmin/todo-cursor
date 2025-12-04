// Package handlers provides HTTP handlers for the todo application.
package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/opentracing/opentracing-go"

	pb "github.com/todo-cursor/api/gen/todov1"
	"github.com/todo-cursor/services"
)

// TodoHandler handles HTTP requests for todo operations.
type TodoHandler struct {
	service services.TodoService
}

// NewTodoHandler creates a new TodoHandler.
func NewTodoHandler(service services.TodoService) *TodoHandler {
	return &TodoHandler{service: service}
}

// Create handles POST /api/todos requests.
func (h *TodoHandler) Create(w http.ResponseWriter, r *http.Request) {
	// Create OpenTracing span (Constitution Principle XI)
	span := opentracing.StartSpan("POST /api/todos")
	defer span.Finish()
	span.SetTag("http.method", r.Method)
	span.SetTag("http.url", r.URL.Path)

	ctx := r.Context()

	// Parse request body
	var req pb.CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.SetTag("error", true)
		span.SetTag("http.status_code", http.StatusBadRequest)
		RespondWithError(w, Errors.InvalidRequest)
		return
	}

	// Call service (Constitution Principle X - thin wrapper)
	resp, err := h.service.Create(ctx, &req)
	if err != nil {
		span.SetTag("error", true)
		HandleServiceError(w, err)
		return
	}

	span.SetTag("http.status_code", http.StatusCreated)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// List handles GET /api/todos requests.
func (h *TodoHandler) List(w http.ResponseWriter, r *http.Request) {
	// Create OpenTracing span (Constitution Principle XI)
	span := opentracing.StartSpan("GET /api/todos")
	defer span.Finish()
	span.SetTag("http.method", r.Method)
	span.SetTag("http.url", r.URL.Path)

	ctx := r.Context()

	// Call service
	resp, err := h.service.List(ctx, &pb.ListTodosRequest{})
	if err != nil {
		span.SetTag("error", true)
		HandleServiceError(w, err)
		return
	}

	span.SetTag("http.status_code", http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Get handles GET /api/todos/{id} requests.
func (h *TodoHandler) Get(w http.ResponseWriter, r *http.Request) {
	// Create OpenTracing span (Constitution Principle XI)
	span := opentracing.StartSpan("GET /api/todos/{id}")
	defer span.Finish()
	span.SetTag("http.method", r.Method)
	span.SetTag("http.url", r.URL.Path)

	ctx := r.Context()

	// Extract path parameter using r.PathValue() (Constitution Principle IV)
	id := r.PathValue("id")
	if id == "" {
		span.SetTag("error", true)
		span.SetTag("http.status_code", http.StatusBadRequest)
		RespondWithError(w, Errors.InvalidRequest)
		return
	}

	// Call service
	resp, err := h.service.Get(ctx, &pb.GetTodoRequest{Id: id})
	if err != nil {
		span.SetTag("error", true)
		HandleServiceError(w, err)
		return
	}

	span.SetTag("http.status_code", http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Update handles PATCH /api/todos/{id} requests.
func (h *TodoHandler) Update(w http.ResponseWriter, r *http.Request) {
	// Create OpenTracing span (Constitution Principle XI)
	span := opentracing.StartSpan("PATCH /api/todos/{id}")
	defer span.Finish()
	span.SetTag("http.method", r.Method)
	span.SetTag("http.url", r.URL.Path)

	ctx := r.Context()

	// Extract path parameter using r.PathValue() (Constitution Principle IV)
	id := r.PathValue("id")
	if id == "" {
		span.SetTag("error", true)
		span.SetTag("http.status_code", http.StatusBadRequest)
		RespondWithError(w, Errors.InvalidRequest)
		return
	}

	// Parse request body
	var req pb.UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.SetTag("error", true)
		span.SetTag("http.status_code", http.StatusBadRequest)
		RespondWithError(w, Errors.InvalidRequest)
		return
	}
	req.Id = id

	// Call service
	resp, err := h.service.Update(ctx, &req)
	if err != nil {
		span.SetTag("error", true)
		HandleServiceError(w, err)
		return
	}

	span.SetTag("http.status_code", http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// Delete handles DELETE /api/todos/{id} requests.
func (h *TodoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Create OpenTracing span (Constitution Principle XI)
	span := opentracing.StartSpan("DELETE /api/todos/{id}")
	defer span.Finish()
	span.SetTag("http.method", r.Method)
	span.SetTag("http.url", r.URL.Path)

	ctx := r.Context()

	// Extract path parameter using r.PathValue() (Constitution Principle IV)
	id := r.PathValue("id")
	if id == "" {
		span.SetTag("error", true)
		span.SetTag("http.status_code", http.StatusBadRequest)
		RespondWithError(w, Errors.InvalidRequest)
		return
	}

	// Call service
	_, err := h.service.Delete(ctx, &pb.DeleteTodoRequest{Id: id})
	if err != nil {
		span.SetTag("error", true)
		HandleServiceError(w, err)
		return
	}

	span.SetTag("http.status_code", http.StatusNoContent)
	w.WriteHeader(http.StatusNoContent)
}

