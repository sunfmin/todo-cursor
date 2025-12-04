// Package services provides business logic for the todo application.
package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/opentracing/opentracing-go"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"

	pb "github.com/todo-cursor/api/gen/todov1"
	"github.com/todo-cursor/internal/models"
)

// TodoService defines the interface for todo business logic.
// All methods accept context.Context as first parameter (Constitution Principle XII).
// All parameters and return types use protobuf structs (Constitution Principle X).
type TodoService interface {
	Create(ctx context.Context, req *pb.CreateTodoRequest) (*pb.CreateTodoResponse, error)
	List(ctx context.Context, req *pb.ListTodosRequest) (*pb.ListTodosResponse, error)
	Get(ctx context.Context, req *pb.GetTodoRequest) (*pb.GetTodoResponse, error)
	Update(ctx context.Context, req *pb.UpdateTodoRequest) (*pb.UpdateTodoResponse, error)
	Delete(ctx context.Context, req *pb.DeleteTodoRequest) (*pb.DeleteTodoResponse, error)
}

// todoService implements TodoService.
type todoService struct {
	db *gorm.DB
}

// todoServiceBuilder is the builder for creating TodoService instances.
type todoServiceBuilder struct {
	db *gorm.DB
}

// NewTodoService creates a new TodoService builder.
// Required parameters are passed to the constructor (Constitution Principle X).
func NewTodoService(db *gorm.DB) *todoServiceBuilder {
	return &todoServiceBuilder{db: db}
}

// Build creates the TodoService instance.
func (b *todoServiceBuilder) Build() TodoService {
	return &todoService{db: b.db}
}

// Create creates a new todo item.
// Validates and trims the title (FR-008, FR-009, FR-010).
func (s *todoService) Create(ctx context.Context, req *pb.CreateTodoRequest) (*pb.CreateTodoResponse, error) {
	// Create OpenTracing span (Constitution Principle XI)
	span, ctx := opentracing.StartSpanFromContext(ctx, "TodoService.Create")
	defer span.Finish()

	// Validate and trim title (FR-008)
	title := strings.TrimSpace(req.Title)

	// Check for empty title (FR-009)
	if title == "" {
		span.SetTag("error", true)
		return nil, fmt.Errorf("create todo: %w", ErrEmptyTitle)
	}

	// Check title length (FR-010)
	if len(title) > MaxTitleLength {
		span.SetTag("error", true)
		return nil, fmt.Errorf("create todo: %w", ErrTitleTooLong)
	}

	// Create model
	todo := &models.Todo{
		Title:     title,
		Completed: false,
	}

	// Save to database with context (Constitution Principle XII)
	if err := s.db.WithContext(ctx).Create(todo).Error; err != nil {
		span.SetTag("error", true)
		return nil, fmt.Errorf("create todo: %w", err)
	}

	return &pb.CreateTodoResponse{
		Todo: toProto(todo),
	}, nil
}

// List returns all todos ordered by creation time (newest first).
func (s *todoService) List(ctx context.Context, req *pb.ListTodosRequest) (*pb.ListTodosResponse, error) {
	// Create OpenTracing span (Constitution Principle XI)
	span, ctx := opentracing.StartSpanFromContext(ctx, "TodoService.List")
	defer span.Finish()

	var todos []models.Todo
	if err := s.db.WithContext(ctx).Order("created_at DESC").Find(&todos).Error; err != nil {
		span.SetTag("error", true)
		return nil, fmt.Errorf("list todos: %w", err)
	}

	// Always return an initialized slice (never nil) for empty state
	pbTodos := make([]*pb.Todo, 0, len(todos))
	for i := range todos {
		pbTodos = append(pbTodos, toProto(&todos[i]))
	}

	return &pb.ListTodosResponse{
		Todos: pbTodos,
	}, nil
}

// Get returns a single todo by ID.
func (s *todoService) Get(ctx context.Context, req *pb.GetTodoRequest) (*pb.GetTodoResponse, error) {
	// Create OpenTracing span (Constitution Principle XI)
	span, ctx := opentracing.StartSpanFromContext(ctx, "TodoService.Get")
	defer span.Finish()

	var todo models.Todo
	if err := s.db.WithContext(ctx).First(&todo, "id = ?", req.Id).Error; err != nil {
		span.SetTag("error", true)
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("get todo %s: %w", req.Id, ErrTodoNotFound)
		}
		return nil, fmt.Errorf("get todo %s: %w", req.Id, err)
	}

	return &pb.GetTodoResponse{
		Todo: toProto(&todo),
	}, nil
}

// Update updates a todo's completion status.
func (s *todoService) Update(ctx context.Context, req *pb.UpdateTodoRequest) (*pb.UpdateTodoResponse, error) {
	// Create OpenTracing span (Constitution Principle XI)
	span, ctx := opentracing.StartSpanFromContext(ctx, "TodoService.Update")
	defer span.Finish()

	var todo models.Todo
	if err := s.db.WithContext(ctx).First(&todo, "id = ?", req.Id).Error; err != nil {
		span.SetTag("error", true)
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("update todo %s: %w", req.Id, ErrTodoNotFound)
		}
		return nil, fmt.Errorf("update todo %s: %w", req.Id, err)
	}

	// Update completion status
	todo.Completed = req.Completed

	if err := s.db.WithContext(ctx).Save(&todo).Error; err != nil {
		span.SetTag("error", true)
		return nil, fmt.Errorf("update todo %s: %w", req.Id, err)
	}

	return &pb.UpdateTodoResponse{
		Todo: toProto(&todo),
	}, nil
}

// Delete removes a todo by ID.
func (s *todoService) Delete(ctx context.Context, req *pb.DeleteTodoRequest) (*pb.DeleteTodoResponse, error) {
	// Create OpenTracing span (Constitution Principle XI)
	span, ctx := opentracing.StartSpanFromContext(ctx, "TodoService.Delete")
	defer span.Finish()

	result := s.db.WithContext(ctx).Delete(&models.Todo{}, "id = ?", req.Id)
	if result.Error != nil {
		span.SetTag("error", true)
		return nil, fmt.Errorf("delete todo %s: %w", req.Id, result.Error)
	}

	if result.RowsAffected == 0 {
		span.SetTag("error", true)
		return nil, fmt.Errorf("delete todo %s: %w", req.Id, ErrTodoNotFound)
	}

	return &pb.DeleteTodoResponse{}, nil
}

// toProto converts a models.Todo to a protobuf Todo.
func toProto(todo *models.Todo) *pb.Todo {
	return &pb.Todo{
		Id:        todo.ID,
		Title:     todo.Title,
		Completed: todo.Completed,
		CreatedAt: timestamppb.New(todo.CreatedAt),
		UpdatedAt: timestamppb.New(todo.UpdatedAt),
	}
}

