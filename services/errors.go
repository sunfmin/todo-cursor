// Package services provides business logic for the todo application.
package services

import "errors"

// Sentinel errors for the todo service.
// These are used by the HTTP layer to map to appropriate HTTP error codes.
var (
	// ErrTodoNotFound is returned when a todo with the given ID does not exist.
	ErrTodoNotFound = errors.New("todo not found")

	// ErrEmptyTitle is returned when attempting to create a todo with an empty title.
	ErrEmptyTitle = errors.New("todo title cannot be empty")

	// ErrTitleTooLong is returned when the todo title exceeds the maximum length (500 characters).
	ErrTitleTooLong = errors.New("todo title exceeds maximum length")
)

// MaxTitleLength is the maximum allowed length for a todo title.
const MaxTitleLength = 500

