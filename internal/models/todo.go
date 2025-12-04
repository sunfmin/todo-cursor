// Package models provides GORM models for database operations.
// These are internal models - services return protobuf types, not these models.
package models

import (
	"time"
)

// Todo represents a single task item in the todo list.
// This is an internal model for database operations only.
// Services convert between this model and protobuf types.
type Todo struct {
	ID        string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
	Title     string    `gorm:"type:varchar(500);not null"`
	Completed bool      `gorm:"not null;default:false"`
	CreatedAt time.Time `gorm:"not null;default:now()"`
	UpdatedAt time.Time `gorm:"not null;default:now()"`
}

// TableName specifies the table name for GORM.
func (Todo) TableName() string {
	return "todos"
}

