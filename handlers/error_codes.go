// Package handlers provides HTTP handlers for the todo application.
package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/todo-cursor/services"
)

// ErrorCode represents an HTTP error response with automatic service error mapping.
type ErrorCode struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
	ServiceErr error  `json:"-"` // Maps to service sentinel error
}

// Errors is the singleton containing all HTTP error codes.
// Each error code maps to a service layer sentinel error for automatic mapping.
var Errors = struct {
	EmptyTitle     ErrorCode
	TitleTooLong   ErrorCode
	TodoNotFound   ErrorCode
	InvalidRequest ErrorCode
	InternalError  ErrorCode
}{
	EmptyTitle: ErrorCode{
		Code:       "EMPTY_TITLE",
		Message:    "Todo title cannot be empty",
		HTTPStatus: http.StatusBadRequest,
		ServiceErr: services.ErrEmptyTitle,
	},
	TitleTooLong: ErrorCode{
		Code:       "TITLE_TOO_LONG",
		Message:    "Todo title exceeds 500 characters",
		HTTPStatus: http.StatusBadRequest,
		ServiceErr: services.ErrTitleTooLong,
	},
	TodoNotFound: ErrorCode{
		Code:       "TODO_NOT_FOUND",
		Message:    "Todo not found",
		HTTPStatus: http.StatusNotFound,
		ServiceErr: services.ErrTodoNotFound,
	},
	InvalidRequest: ErrorCode{
		Code:       "INVALID_REQUEST",
		Message:    "Invalid request format",
		HTTPStatus: http.StatusBadRequest,
		ServiceErr: nil,
	},
	InternalError: ErrorCode{
		Code:       "INTERNAL_ERROR",
		Message:    "Internal server error",
		HTTPStatus: http.StatusInternalServerError,
		ServiceErr: nil,
	},
}

// AllErrors returns all error codes for iteration.
func AllErrors() []ErrorCode {
	return []ErrorCode{
		Errors.EmptyTitle,
		Errors.TitleTooLong,
		Errors.TodoNotFound,
		Errors.InvalidRequest,
		Errors.InternalError,
	}
}

// RespondWithError writes an error response to the HTTP response writer.
func RespondWithError(w http.ResponseWriter, errCode ErrorCode) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(errCode.HTTPStatus)
	json.NewEncoder(w).Encode(errCode)
}

// HandleServiceError automatically maps service errors to HTTP responses.
// It checks context errors first, then service sentinel errors.
// If no match is found, it returns an internal server error.
func HandleServiceError(w http.ResponseWriter, err error) {
	// Check context errors first (Constitution Principle XII)
	if errors.Is(err, context.Canceled) {
		http.Error(w, "Request cancelled", 499) // Client Closed Request
		return
	}
	if errors.Is(err, context.DeadlineExceeded) {
		http.Error(w, "Request timeout", http.StatusGatewayTimeout)
		return
	}

	// Check service error mapping (Constitution Principle XIII)
	for _, errCode := range AllErrors() {
		if errCode.ServiceErr != nil && errors.Is(err, errCode.ServiceErr) {
			RespondWithError(w, errCode)
			return
		}
	}

	// Default to internal error
	RespondWithError(w, Errors.InternalError)
}

