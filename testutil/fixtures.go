// Package testutil provides test helpers and fixtures.
package testutil

import (
	"github.com/todo-cursor/internal/models"
	"gorm.io/gorm"
)

// TodoOverrides contains optional overrides for creating test todos.
type TodoOverrides struct {
	Title     *string
	Completed *bool
}

// CreateTestTodo creates a todo with default values for testing.
// Override specific fields using the overrides parameter.
// Default: Title="Test Todo", Completed=false
func CreateTestTodo(db *gorm.DB, overrides *TodoOverrides) *models.Todo {
	todo := &models.Todo{
		Title:     "Test Todo",
		Completed: false,
	}

	if overrides != nil {
		if overrides.Title != nil {
			todo.Title = *overrides.Title
		}
		if overrides.Completed != nil {
			todo.Completed = *overrides.Completed
		}
	}

	db.Create(todo)
	return todo
}

// CreateTestTodos creates multiple todos for testing.
func CreateTestTodos(db *gorm.DB, count int) []*models.Todo {
	todos := make([]*models.Todo, count)
	for i := 0; i < count; i++ {
		title := "Test Todo " + string(rune('A'+i))
		todos[i] = CreateTestTodo(db, &TodoOverrides{Title: &title})
	}
	return todos
}

// StringPtr returns a pointer to the string value.
func StringPtr(s string) *string {
	return &s
}

// BoolPtr returns a pointer to the bool value.
func BoolPtr(b bool) *bool {
	return &b
}

