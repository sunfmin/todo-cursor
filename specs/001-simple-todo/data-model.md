# Data Model: Simple Todo System

**Branch**: `001-simple-todo` | **Date**: 2025-12-04
**Phase**: 1 - Design & Contracts

## Entity Overview

The Simple Todo System has a single entity: **Todo**

```
┌─────────────────────────────────────┐
│              Todo                   │
├─────────────────────────────────────┤
│ id: UUID (PK)                       │
│ title: VARCHAR(500) NOT NULL        │
│ completed: BOOLEAN DEFAULT false    │
│ created_at: TIMESTAMP               │
│ updated_at: TIMESTAMP               │
└─────────────────────────────────────┘
```

## Entity: Todo

### Description

Represents a single task item that users can create, view, complete, and delete.

### Fields

| Field | Type | Constraints | Description |
|-------|------|-------------|-------------|
| `id` | UUID | PRIMARY KEY, DEFAULT gen_random_uuid() | Unique identifier |
| `title` | VARCHAR(500) | NOT NULL | Task description text |
| `completed` | BOOLEAN | NOT NULL, DEFAULT false | Completion status |
| `created_at` | TIMESTAMP | NOT NULL, DEFAULT NOW() | Creation timestamp |
| `updated_at` | TIMESTAMP | NOT NULL, DEFAULT NOW() | Last modification timestamp |

### Validation Rules

| Field | Rule | Error Code |
|-------|------|------------|
| `title` | Must not be empty after trimming whitespace | EMPTY_TITLE |
| `title` | Must not exceed 500 characters | TITLE_TOO_LONG |
| `title` | HTML entities escaped on output (XSS prevention) | N/A |

### State Transitions

```
                    ┌──────────────┐
    Create Todo     │              │
   ─────────────────►  Uncompleted │
                    │ (completed=  │
                    │    false)    │
                    └──────┬───────┘
                           │
                           │ Toggle
                           │ (PATCH)
                           ▼
                    ┌──────────────┐
                    │              │
                    │  Completed   │◄────┐
                    │ (completed=  │     │
                    │    true)     │     │ Toggle
                    └──────┬───────┘     │ (PATCH)
                           │             │
                           └─────────────┘
                           
                    Either state can be deleted
```

### Indexes

| Index | Columns | Type | Purpose |
|-------|---------|------|---------|
| `todos_pkey` | `id` | PRIMARY KEY | Unique lookup |
| `idx_todos_created_at` | `created_at` | BTREE | Sort by creation date |

## GORM Model Definition

```go
// internal/models/todo.go
package models

import (
    "time"
)

// Todo represents a single task item in the todo list.
// This is an internal model - services return protobuf types, not this model.
type Todo struct {
    ID        string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
    Title     string    `gorm:"type:varchar(500);not null"`
    Completed bool      `gorm:"not null;default:false"`
    CreatedAt time.Time `gorm:"not null;default:now()"`
    UpdatedAt time.Time `gorm:"not null;default:now()"`
}

// TableName specifies the table name for GORM
func (Todo) TableName() string {
    return "todos"
}
```

## Database Migration

```sql
-- Migration: Create todos table
CREATE TABLE IF NOT EXISTS todos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(500) NOT NULL,
    completed BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Index for sorting by creation date
CREATE INDEX IF NOT EXISTS idx_todos_created_at ON todos(created_at DESC);
```

## Protobuf Mapping

| GORM Model Field | Protobuf Field | Notes |
|------------------|----------------|-------|
| `ID` | `id` | String (UUID format) |
| `Title` | `title` | String |
| `Completed` | `completed` | Bool |
| `CreatedAt` | `created_at` | google.protobuf.Timestamp |
| `UpdatedAt` | `updated_at` | google.protobuf.Timestamp |

## Data Flow

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   HTTP      │    │   Handler   │    │   Service   │    │  Database   │
│   Request   │───►│  (protobuf) │───►│  (protobuf) │───►│   (GORM)    │
│   (JSON)    │    │             │    │             │    │             │
└─────────────┘    └─────────────┘    └─────────────┘    └─────────────┘
                          │                  │                  │
                          │                  │                  │
                   pb.CreateTodo      pb.CreateTodo        models.Todo
                   Request            Request              (internal)
                          │                  │                  │
                          ▼                  ▼                  ▼
                   pb.Todo            pb.Todo              models.Todo
                   (response)         (returned)           (persisted)
```

## Test Fixtures

```go
// testutil/fixtures.go

// CreateTestTodo creates a todo with default values for testing.
// Override specific fields as needed.
func CreateTestTodo(db *gorm.DB, overrides map[string]interface{}) *models.Todo {
    todo := &models.Todo{
        Title:     "Test Todo",      // Default title
        Completed: false,            // Default uncompleted
    }
    
    // Apply overrides
    if title, ok := overrides["title"].(string); ok {
        todo.Title = title
    }
    if completed, ok := overrides["completed"].(bool); ok {
        todo.Completed = completed
    }
    
    db.Create(todo)
    return todo
}
```

