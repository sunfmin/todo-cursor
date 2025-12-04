# Implementation Plan: Simple Todo System

**Branch**: `001-simple-todo` | **Date**: 2025-12-04 | **Spec**: [spec.md](./spec.md)
**Input**: Feature specification from `/specs/001-simple-todo/spec.md`

## Summary

A very simple todo system enabling users to create, view, toggle completion status, and delete todo items. The system provides a web-based interface with persistent storage, supporting basic CRUD operations without authentication, categories, or advanced features. Implementation uses Go with PostgreSQL backend and RESTful API design following Constitution principles.

## Technical Context

**Stack**: Go 1.25+, PostgreSQL 15+, GORM, Protobuf, OpenTracing, testcontainers-go  
**Project Type**: Web application (single-page frontend with REST API backend)  
**Target**: Linux server (containerized)  
**Performance**: Standard web app (<2s page load, <5s for operations per SC-001/SC-002)  
**Scale**: Single user, ~100 todos (per SC-006), local persistence

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

### Testing Principles (I-IX)
- [x] **I. Integration Testing (No Mocking)**: Real PostgreSQL via testcontainers, test isolation with table truncation, fixtures via GORM, NO mocks in implementation code, mocking ONLY in `*_test.go` for external systems with justification
- [x] **II. Table-Driven Design**: Test cases as slices of structs with descriptive `name` fields, execute using `t.Run(testCase.name, func(t *testing.T) {...})`
- [x] **III. Comprehensive Edge Case Coverage**: Input validation (empty/nil, invalid formats, SQL injection, XSS), boundaries (zero/negative/max), auth (N/A - no auth), data state (404s, conflicts), database (constraint violations, foreign key failures), HTTP (wrong methods, missing headers, invalid content-types, malformed JSON)
- [x] **IV. ServeHTTP Endpoint Testing**: Call root mux ServeHTTP (NOT individual handlers) using `httptest.ResponseRecorder`, identical routing configuration, HTTP path patterns, `r.PathValue()` for parameters
- [x] **V. Protobuf Data Structures**: API contracts in `.proto` files, tests use protobuf structs (NO `map[string]interface{}`), compare using `cmp.Diff()` with `protocmp.Transform()`, derive expected from TEST FIXTURES (NOT response except truly random: UUIDs, timestamps, crypto-rand tokens)
- [x] **VI. Continuous Test Verification**: Run `go test -v ./...` after every change, pass before commit, fix failures immediately, run with `-race` for concurrency safety
- [x] **VII. Root Cause Tracing**: Trace backward through call chain, distinguish symptoms from root causes, fix source NOT symptoms, NEVER remove/weaken tests, use debuggers/logging
- [x] **VIII. Acceptance Scenario Coverage**: Every user scenario (US#-AS#) in spec.md has corresponding test, test case names reference scenarios, validate complete "Then" clause
- [x] **IX. Test Coverage & Gap Analysis**: Run `go test -coverprofile=coverage.out ./...`, analyze with `go tool cover -func=coverage.out`, target >80%, remove dead code if unreachable

### System Architecture (X)
- [x] **X. Service Layer Architecture**: Business logic in Go interfaces (service layer), services MUST NOT depend on HTTP types (only `context.Context` allowed), handlers thin wrappers
- [x] **Package Structure**: Services/handlers in public packages (NOT `internal/`) for reusability, external dependencies injected via builder pattern
- [x] **Builder Pattern**: Services use `NewService(db).WithLogger(log).Build()` (required params in constructor, optional via `With*()` methods)
- [x] **Service Method Parameters**: MUST use protobuf structs for ALL parameters and return types (NO primitives, NO maps)
- [x] **Main Entry Point**: `cmd/main.go` MUST ONLY call handlers or services (NEVER `internal/` packages directly). If needs `internal/` functionality, promote to public service
- [x] **Data Flow**: HTTP → Handler (thin) → Service (protobuf) → GORM Model → Database

### Distributed Tracing (XI)
- [x] **XI. Distributed Tracing (OpenTracing)**: HTTP endpoints MUST create OpenTracing spans with operation name (e.g., "POST /api/todos")
- [x] **Service Spans**: Service methods SHOULD create child spans (e.g., "TodoService.Create")
- [x] **Database Operations**: ONE span per transaction (NOT per SQL query - too much overhead)
- [x] **External Calls**: N/A - no external API calls in this simple feature
- [x] **Error Tagging**: Errors MUST set `span.SetTag("error", true)`
- [x] **Span Tags**: MUST include `http.method`, `http.url`, `http.status_code`
- [x] **Setup**: Development/Tests use `opentracing.NoopTracer{}`, Production configured from env vars

### Context-Aware Operations (XII)
- [x] **XII. Context-Aware Operations**: Service methods MUST accept `context.Context` as first parameter
- [x] **HTTP Handlers**: MUST use `r.Context()`
- [x] **Database Operations**: MUST use `db.WithContext(ctx)`
- [x] **External HTTP Calls**: N/A - no external HTTP calls
- [x] **Long-Running Operations**: N/A - simple CRUD operations
- [x] **Tests**: MUST verify context cancellation behavior

### Error Handling Strategy (XIII)
- [x] **XIII. Comprehensive Error Handling**: Two-layer strategy (service + HTTP)
- [x] **Service Layer**: Sentinel errors (package-level vars in `services/errors.go`) with `fmt.Errorf("%w")` wrapping for breadcrumb trail
- [x] **HTTP Layer**: Singleton error code struct in `handlers/error_codes.go` with `ServiceErr` field for automatic mapping via `HandleServiceError()`
- [x] **Testing**: ALL errors (sentinel + HTTP codes) MUST have test cases
- [x] **Error Assertions**: Tests use error code definitions (NOT literal strings)
- [x] **Context Errors**: `HandleServiceError()` checks `context.Canceled` and `context.DeadlineExceeded` first

## Project Structure

### Documentation (this feature)

```text
specs/001-simple-todo/
├── spec.md              # Feature specification
├── plan.md              # This file
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/           # Phase 1 output (protobuf definitions)
│   └── todo.proto
└── checklists/          # Quality checklists
    └── requirements.md
```

### Source Code (repository root)

```text
api/
├── proto/                  # Protobuf definitions (.proto files)
│   └── todo/v1/
│       └── todo.proto
└── gen/                    # Protobuf generated code (PUBLIC)
    └── todo/v1/
        └── todo.pb.go

services/                   # PUBLIC package - business logic
├── todo_service.go         # TodoService interface and implementation
├── errors.go               # Sentinel errors (ErrTodoNotFound, ErrEmptyTitle, etc.)
└── migrations.go           # AutoMigrate() function

handlers/                   # PUBLIC package - HTTP handlers
├── todo_handler.go         # HTTP handlers for todo endpoints
├── todo_handler_test.go    # Integration tests
├── error_codes.go          # HTTP error code singleton
├── middleware.go           # CORS, logging middleware
└── routes.go               # Shared routing configuration

internal/                   # INTERNAL - implementation details only
├── models/                 # GORM models
│   └── todo.go
└── config/                 # Configuration loading
    └── config.go

cmd/
└── api/                    # Main application entry point
    └── main.go

web/                        # Frontend assets
├── index.html              # Single page application
├── style.css               # Styling
└── app.js                  # Frontend JavaScript

testutil/                   # Test helpers and fixtures
├── fixtures.go             # CreateTestTodo() with default values
└── db.go                   # setupTestDB() with testcontainers
```

**Structure Decision**: Single Go API (Option 1) selected as this is a simple, single-purpose application with no need for microservices architecture.

**Architecture** (Constitution Principle X):
- Services/handlers: PUBLIC packages (return protobuf, reusable)
- Models: `internal/models/` (GORM only, never exposed)
- Protobuf: PUBLIC `api/gen/` (external apps need these)
- `AutoMigrate()`: Exported in `services/migrations.go`

## Testing Strategy

### Test-First Development (TDD)

TDD workflow (Constitution Development Workflow):

1. **Design**: Define API in `.proto` files → generate code
2. **Red**: Write integration tests → verify FAIL
3. **Green**: Implement → run tests → verify PASS
4. **Refactor**: Improve code → run tests after each change
5. **Complete**: Done only when ALL tests pass

### Acceptance Scenario Test Mapping

| Scenario ID | Test Case Name | Endpoint |
|-------------|----------------|----------|
| US1-AS1 | "US1-AS1: Create todo with valid title" | POST /api/todos |
| US1-AS2 | "US1-AS2: Create todo trims whitespace" | POST /api/todos |
| US1-AS3 | "US1-AS3: Create todo rejects empty title" | POST /api/todos |
| US2-AS1 | "US2-AS1: List todos returns all todos" | GET /api/todos |
| US2-AS2 | "US2-AS2: List todos returns empty array" | GET /api/todos |
| US2-AS3 | "US2-AS3: List todos shows completion status" | GET /api/todos |
| US3-AS1 | "US3-AS1: Toggle todo marks as complete" | PATCH /api/todos/{id} |
| US3-AS2 | "US3-AS2: Toggle todo marks as uncomplete" | PATCH /api/todos/{id} |
| US4-AS1 | "US4-AS1: Delete todo removes from list" | DELETE /api/todos/{id} |
| US4-AS2 | "US4-AS2: Deleted todo not in list" | DELETE /api/todos/{id} |

### Edge Case Tests

| Category | Test Case | Expected Behavior |
|----------|-----------|-------------------|
| Empty input | Create with empty title | 400 Bad Request, EMPTY_TITLE error |
| Long input | Create with >500 char title | 400 Bad Request or truncation |
| XSS | Create with `<script>` in title | Sanitized/escaped output |
| Not found | Toggle non-existent todo | 404 Not Found |
| Not found | Delete non-existent todo | 404 Not Found (or 204 idempotent) |
| Invalid JSON | Malformed request body | 400 Bad Request |
| Wrong method | PUT /api/todos | 405 Method Not Allowed |

### Integration Testing Requirements

Constitution Testing Principles I-IX:

- **Integration tests ONLY** (NO mocking in implementation code), real PostgreSQL via testcontainers
- **Mocking Policy**: ONLY in test code (`*_test.go`) for external systems with justification, NEVER in production code
- **Test Setup**: Use public APIs and dependency injection (NOT direct `internal/` package imports)
- **Table-driven** with `name` fields, execute using `t.Run(testCase.name, func(t *testing.T) {...})`
- **Edge cases MANDATORY**: All edge cases from spec must have corresponding tests
- **ServeHTTP testing** via root mux (NOT individual handlers), identical routing configuration
- **Protobuf** structs (NO `map[string]interface{}`), use `cmp.Diff()` with `protocmp.Transform()`
- **Derive from fixtures** (request data, database fixtures). Copy from response ONLY for: id, created_at, updated_at
- **Run tests** after EVERY change: `go test -v ./...` and `go test -v -race ./...`
- **Map scenarios** to tests (US#-AS# in test case names)
- **Coverage >80%** for business logic

### Error Handling Strategy

Constitution Principle XIII:

**Service Layer Errors** (`services/errors.go`):
```go
var (
    ErrTodoNotFound  = errors.New("todo not found")
    ErrEmptyTitle    = errors.New("todo title cannot be empty")
    ErrTitleTooLong  = errors.New("todo title exceeds maximum length")
)
```

**HTTP Layer Errors** (`handlers/error_codes.go`):
```go
var Errors = struct {
    EmptyTitle    ErrorCode
    TitleTooLong  ErrorCode
    TodoNotFound  ErrorCode
    InvalidRequest ErrorCode
    InternalError  ErrorCode
}{
    EmptyTitle:    ErrorCode{"EMPTY_TITLE", "Todo title cannot be empty", 400, services.ErrEmptyTitle},
    TitleTooLong:  ErrorCode{"TITLE_TOO_LONG", "Todo title exceeds 500 characters", 400, services.ErrTitleTooLong},
    TodoNotFound:  ErrorCode{"TODO_NOT_FOUND", "Todo not found", 404, services.ErrTodoNotFound},
    InvalidRequest: ErrorCode{"INVALID_REQUEST", "Invalid request format", 400, nil},
    InternalError:  ErrorCode{"INTERNAL_ERROR", "Internal server error", 500, nil},
}
```

### Test Database Isolation

- **testcontainers-go** with PostgreSQL (Docker required)
- **Truncation**: `defer truncateTables(db, "todos")` with CASCADE
- **Parallel**: `t.Parallel()` safe with isolated test databases

## Complexity Tracking

> No Constitution Check violations. All principles apply cleanly to this simple CRUD feature.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| None | N/A | N/A |
