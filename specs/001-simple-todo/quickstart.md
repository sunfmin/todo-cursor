# Quickstart: Simple Todo System

**Branch**: `001-simple-todo` | **Date**: 2025-12-04

## Prerequisites

- Go 1.25+ installed
- Docker running (for testcontainers)
- PostgreSQL 15+ (or use Docker)
- Protocol Buffers compiler (`protoc`)

## Quick Setup

### 1. Clone and Checkout Branch

```bash
git clone <repository-url>
cd todo-cursor
git checkout 001-simple-todo
```

### 2. Install Dependencies

```bash
# Go modules
go mod tidy

# Protocol Buffers (if not installed)
# macOS:
brew install protobuf
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest

# Verify protoc
protoc --version
```

### 3. Generate Protobuf Code

```bash
# Generate Go code from proto definitions
protoc --go_out=. --go_opt=paths=source_relative \
  api/proto/todo/v1/todo.proto
```

### 4. Set Up Database

**Option A: Docker (Recommended)**
```bash
docker run -d \
  --name todo-postgres \
  -e POSTGRES_USER=todo \
  -e POSTGRES_PASSWORD=todo \
  -e POSTGRES_DB=todoapp \
  -p 5432:5432 \
  postgres:15-alpine
```

**Option B: Local PostgreSQL**
```bash
createdb todoapp
```

### 5. Configure Environment

```bash
# Create .env file
cat > .env << EOF
DATABASE_URL=postgres://todo:todo@localhost:5432/todoapp?sslmode=disable
PORT=8080
EOF
```

### 6. Run Migrations

```bash
# Migrations run automatically on startup via GORM AutoMigrate
# Or run manually:
go run cmd/api/main.go --migrate-only
```

### 7. Run Tests

```bash
# Run all tests (requires Docker for testcontainers)
go test -v ./...

# Run with race detector
go test -v -race ./...

# Run with coverage
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

### 8. Start the Server

```bash
go run cmd/api/main.go
```

Server starts at `http://localhost:8080`

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/todos` | List all todos |
| POST | `/api/todos` | Create a new todo |
| GET | `/api/todos/{id}` | Get a single todo |
| PATCH | `/api/todos/{id}` | Toggle todo completion |
| DELETE | `/api/todos/{id}` | Delete a todo |

## API Examples

### Create Todo

```bash
curl -X POST http://localhost:8080/api/todos \
  -H "Content-Type: application/json" \
  -d '{"title": "Buy groceries"}'
```

Response:
```json
{
  "todo": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "title": "Buy groceries",
    "completed": false,
    "created_at": "2025-12-04T10:00:00Z",
    "updated_at": "2025-12-04T10:00:00Z"
  }
}
```

### List All Todos

```bash
curl http://localhost:8080/api/todos
```

Response:
```json
{
  "todos": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Buy groceries",
      "completed": false,
      "created_at": "2025-12-04T10:00:00Z",
      "updated_at": "2025-12-04T10:00:00Z"
    }
  ]
}
```

### Toggle Completion

```bash
curl -X PATCH http://localhost:8080/api/todos/550e8400-e29b-41d4-a716-446655440000 \
  -H "Content-Type: application/json" \
  -d '{"completed": true}'
```

### Delete Todo

```bash
curl -X DELETE http://localhost:8080/api/todos/550e8400-e29b-41d4-a716-446655440000
```

Response: `204 No Content`

## Error Responses

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `EMPTY_TITLE` | 400 | Todo title cannot be empty |
| `TITLE_TOO_LONG` | 400 | Title exceeds 500 characters |
| `TODO_NOT_FOUND` | 404 | Todo with given ID not found |
| `INVALID_REQUEST` | 400 | Malformed JSON or invalid request |
| `INTERNAL_ERROR` | 500 | Server error |

Example error response:
```json
{
  "code": "EMPTY_TITLE",
  "message": "Todo title cannot be empty"
}
```

## Frontend

Open `http://localhost:8080` in your browser to access the web interface.

The frontend is served from the `web/` directory and provides:
- Input field to add new todos
- List view of all todos
- Checkbox to toggle completion
- Delete button for each todo
- Visual distinction between completed/uncompleted todos

## Development Workflow

### TDD Cycle

1. **Write test first** (in `handlers/todo_handler_test.go`)
2. **Run test** - should fail (`go test -v ./handlers/...`)
3. **Implement feature**
4. **Run test** - should pass
5. **Refactor** if needed, run tests after each change

### Test Commands

```bash
# Run specific test
go test -v -run "US1-AS1" ./handlers/...

# Run all handler tests
go test -v ./handlers/...

# Run with verbose output and race detection
go test -v -race ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
open coverage.html
```

## Project Structure

```
todo-cursor/
├── api/
│   ├── proto/todo/v1/todo.proto    # API contract definition
│   └── gen/todo/v1/todo.pb.go      # Generated Go code
├── services/
│   ├── todo_service.go             # Business logic
│   ├── errors.go                   # Sentinel errors
│   └── migrations.go               # Database migrations
├── handlers/
│   ├── todo_handler.go             # HTTP handlers
│   ├── todo_handler_test.go        # Integration tests
│   ├── error_codes.go              # HTTP error mapping
│   └── routes.go                   # Route configuration
├── internal/
│   ├── models/todo.go              # GORM model
│   └── config/config.go            # Configuration
├── cmd/api/main.go                 # Application entry point
├── web/                            # Frontend assets
│   ├── index.html
│   ├── style.css
│   └── app.js
└── testutil/
    ├── fixtures.go                 # Test data helpers
    └── db.go                       # Test database setup
```

## Troubleshooting

### Docker not running
```
Error: Cannot connect to Docker daemon
```
**Solution**: Start Docker Desktop or Docker daemon

### Port already in use
```
Error: listen tcp :8080: bind: address already in use
```
**Solution**: Change PORT in .env or kill process using port 8080

### Database connection failed
```
Error: dial tcp: connect: connection refused
```
**Solution**: Ensure PostgreSQL is running and DATABASE_URL is correct

### Protobuf generation fails
```
Error: protoc-gen-go: program not found
```
**Solution**: Install protoc-gen-go:
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

