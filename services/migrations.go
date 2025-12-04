// Package services provides business logic for the todo application.
package services

import (
	"github.com/todo-cursor/internal/models"
	"gorm.io/gorm"
)

// AutoMigrate runs database migrations for all application models.
// This is exported so external applications can migrate without importing internal models.
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&models.Todo{})
}

