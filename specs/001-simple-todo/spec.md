# Feature Specification: Simple Todo System

**Feature Branch**: `001-simple-todo`  
**Created**: 2025-12-04  
**Status**: Draft  
**Input**: User description: "create very simple todo system"

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Add a New Todo (Priority: P1)

As a user, I want to add a new todo item so that I can track things I need to do.

**Why this priority**: Adding todos is the core value proposition. Without the ability to create todos, the system has no purpose. This is the foundational feature that all other features depend on.

**Independent Test**: Can be fully tested by opening the app, entering a todo title, and verifying the todo appears in the list. Delivers immediate value by allowing users to capture their tasks.

**Acceptance Scenarios**:

1. **US1-AS1**: **Given** I am viewing my todo list, **When** I enter a todo title and submit, **Then** the new todo appears in my list with uncompleted status
2. **US1-AS2**: **Given** I am viewing my todo list, **When** I enter a todo title with leading/trailing whitespace and submit, **Then** the todo is saved with whitespace trimmed
3. **US1-AS3**: **Given** I am viewing my todo list, **When** I submit without entering any title, **Then** I see an error message and no todo is created

---

### User Story 2 - View All Todos (Priority: P1)

As a user, I want to see all my todos in a list so that I can review what needs to be done.

**Why this priority**: Viewing todos is essential for the system to provide value. Users need to see their todos to manage them. This is co-equal with adding todos as a foundational feature.

**Independent Test**: Can be fully tested by having existing todos in the system and verifying they all display in a readable list format. Delivers value by providing visibility into all tracked tasks.

**Acceptance Scenarios**:

1. **US2-AS1**: **Given** I have multiple todos, **When** I open the app, **Then** I see all my todos displayed in a list
2. **US2-AS2**: **Given** I have no todos, **When** I open the app, **Then** I see an empty state message indicating no todos exist
3. **US2-AS3**: **Given** I have both completed and uncompleted todos, **When** I view the list, **Then** I can visually distinguish completed todos from uncompleted todos

---

### User Story 3 - Mark Todo as Complete (Priority: P2)

As a user, I want to mark a todo as complete so that I can track my progress.

**Why this priority**: Marking todos complete is the primary way users interact with their list after creation. It enables the core workflow of task management but depends on having todos to mark.

**Independent Test**: Can be fully tested by having an uncompleted todo, marking it complete, and verifying the status changes visually. Delivers value by enabling progress tracking.

**Acceptance Scenarios**:

1. **US3-AS1**: **Given** I have an uncompleted todo, **When** I mark it as complete, **Then** the todo shows as completed
2. **US3-AS2**: **Given** I have a completed todo, **When** I mark it as uncompleted, **Then** the todo shows as uncompleted (toggle behavior)

---

### User Story 4 - Delete a Todo (Priority: P3)

As a user, I want to delete a todo so that I can remove items I no longer need.

**Why this priority**: Deletion is important for list hygiene but is not critical to the core create-track-complete workflow. Users can still get value from the system without deletion.

**Independent Test**: Can be fully tested by having an existing todo, deleting it, and verifying it no longer appears in the list. Delivers value by keeping the list clean and relevant.

**Acceptance Scenarios**:

1. **US4-AS1**: **Given** I have a todo in my list, **When** I delete it, **Then** the todo is removed from my list
2. **US4-AS2**: **Given** I delete a todo, **When** I view my list, **Then** the deleted todo does not appear

---

### Edge Cases

**Invalid or Missing Input**:
- Empty todo title: System displays error message and does not create todo
- Very long todo title (>500 characters): System truncates to 500 characters or displays warning
- Script injection attempts in title: System sanitizes input and displays as plain text

**Boundary Conditions**:
- Zero todos: Display friendly empty state message
- Large number of todos (100+): System handles gracefully with scrollable list
- Maximum title length: System enforces 500 character limit

**Data Conflicts**:
- Deleting a todo that no longer exists: System handles gracefully without error
- Toggling a todo that no longer exists: System handles gracefully without error

**System Errors**:
- Data cannot be saved: User sees clear error message indicating save failed
- Data cannot be loaded: User sees clear error message with option to retry

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST allow users to create a new todo with a title
- **FR-002**: System MUST display all todos in a list view
- **FR-003**: System MUST allow users to mark a todo as complete or uncomplete (toggle)
- **FR-004**: System MUST allow users to delete a todo
- **FR-005**: System MUST persist todos so they remain after page refresh
- **FR-006**: System MUST visually distinguish completed todos from uncompleted todos
- **FR-007**: System MUST display an empty state when no todos exist
- **FR-008**: System MUST trim whitespace from todo titles before saving
- **FR-009**: System MUST prevent creating todos with empty titles
- **FR-010**: System MUST enforce a maximum title length of 500 characters

**Error Handling Requirements** (Constitution Principle XIII):
- **FR-ERR-001**: System MUST provide clear error messages when todo creation fails
- **FR-ERR-002**: System MUST distinguish between user errors (empty title) and system errors (save failed)
- **FR-ERR-003**: Error messages MUST NOT expose sensitive technical details to users

### Key Entities

- **Todo**: Represents a single task item. Has a title (text), completion status (completed/uncompleted), and unique identifier. Todos belong to the user's list and can be created, viewed, toggled, or deleted.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Users can add a new todo in under 5 seconds
- **SC-002**: Users can view their complete todo list immediately upon opening the app (under 2 seconds load time)
- **SC-003**: Users can mark a todo as complete/uncomplete with a single click
- **SC-004**: Users can delete a todo with a single interaction
- **SC-005**: 100% of todos persist correctly across page refreshes
- **SC-006**: System handles at least 100 todos without noticeable performance degradation

### Verification Requirements

All acceptance scenarios and edge cases listed above MUST be:

- **Testable**: Each scenario can be demonstrated and verified in a test environment
- **Complete**: Tests verify the entire expected behavior, not partial outcomes
- **Automated**: Tests can be run repeatedly without manual intervention
- **Independent**: Each scenario can be tested separately

Every acceptance scenario (US#-AS#) listed above will have a corresponding automated test that validates the expected outcome matches the "Then" clause (Constitution Principle VIII).

### Testing Requirements

Implementation MUST follow Constitution Testing Principles:

- **I. Integration Testing (No Mocking)**: Real PostgreSQL via testcontainers (NO mocking in implementation code), test isolation with table truncation, fixtures via GORM. Mocking ONLY in test code (`*_test.go`) for external systems with written justification. Mock implementations NEVER in production code files.
- **II. Table-Driven Design**: Test cases as slices of structs with descriptive `name` fields, execute using `t.Run(testCase.name, func(t *testing.T) {...})`
- **III. Comprehensive Edge Case Coverage**: All edge cases listed above MUST have corresponding tests (input validation, boundary conditions, auth, data state, database, HTTP)
- **IV. ServeHTTP Endpoint Testing**: Tests call root mux ServeHTTP (NOT individual handlers) using `httptest.ResponseRecorder`, identical routing configuration from shared routes package, HTTP path patterns, `r.PathValue()` for parameters
- **V. Protobuf Data Structures**: API contracts in `.proto` files (single source of truth), tests use protobuf structs (NO `map[string]interface{}`), compare using `cmp.Diff()` with `protocmp.Transform()` (NO `==`, `reflect.DeepEqual`, or individual field checks). Expected values MUST be derived from TEST FIXTURES (request data, database fixtures, config). Copy from response ONLY for truly random fields: UUIDs, timestamps, crypto-rand tokens.
- **VI. Continuous Test Verification**: Tests MUST be executed after EVERY code change. Run `go test -v ./...` and `go test -v -race ./...` for concurrency safety. Tests MUST pass before commit. Test failures MUST be fixed immediately (NO skipping/disabling tests).
- **VII. Root Cause Tracing (Debugging Discipline)**: When problems occur, MUST trace backward through call chain to find root cause. Distinguish symptoms from root causes. Fixes MUST address source, NOT work around symptoms. Test cases MUST NOT be removed or weakened. Use debuggers and logging to understand control flow.
- **VIII. Acceptance Scenario Coverage (Spec-to-Test Mapping)**: Every user scenario (US#-AS#) in this spec MUST have corresponding automated test. Test case names MUST reference source scenarios (e.g., "US1-AS1: New customer enrolls"). Tests MUST validate complete "Then" clause, not partial behavior.
- **IX. Test Coverage & Gap Analysis**: Run `go test -coverprofile=coverage.out ./...` and `go tool cover -func=coverage.out` to identify gaps. Target >80% coverage for business logic. Remove dead code if unreachable.

### Architecture Requirements

Implementation MUST follow Constitution System Architecture Principles:

- **X. Service Layer Architecture (Dependency Injection)**: Business logic MUST be Go interfaces (service layer). Services MUST NOT depend on HTTP types (only `context.Context` allowed). Handlers MUST be thin wrappers delegating to services. Services and handlers MUST be in public packages (NOT `internal/`) for reusability. External dependencies MUST be injected via builder pattern: `NewService(db).WithLogger(log).Build()`. Service methods MUST use protobuf structs for ALL parameters and return types (NO primitives, NO maps). `cmd/main.go` MUST ONLY call handlers or services (NEVER `internal/` packages directly).

- **XI. Distributed Tracing (OpenTracing)**: HTTP endpoints MUST create OpenTracing spans with operation name (e.g., "POST /api/products"). Service methods SHOULD create child spans (e.g., "ProductService.Create"). Database operations: ONE span per transaction (NOT per SQL query - too much overhead). External calls (HTTP, gRPC) MUST propagate trace context. Errors MUST set `span.SetTag("error", true)`. Spans MUST include tags: `http.method`, `http.url`, `http.status_code`. Development/Tests use `opentracing.NoopTracer{}`, Production configured from environment variables.

- **XII. Context-Aware Operations**: Service methods MUST accept `context.Context` as first parameter. HTTP handlers MUST use `r.Context()`. Database operations MUST use `db.WithContext(ctx)`. External HTTP calls MUST use `http.NewRequestWithContext(ctx, ...)`. Long-running operations MUST check context cancellation periodically. Tests MUST verify context cancellation behavior. **Rationale**: Enables timeout handling, graceful cancellation, trace propagation, prevents resource leaks.

- **XIII. Comprehensive Error Handling**: Two-layer strategy. **Service Layer**: Sentinel errors (package-level vars) with `fmt.Errorf("%w")` wrapping for error breadcrumb trail. **HTTP Layer**: Singleton error code struct with automatic service error mapping via `HandleServiceError()` (NO switch statements). **Testing**: ALL errors (sentinel + HTTP codes) MUST have test cases. Error assertions MUST use error code definitions (NOT literal strings).

## Assumptions

The following reasonable defaults have been assumed based on the "very simple" requirement:

1. **Single user**: No authentication or multi-user support. All todos belong to one implicit user.
2. **Local persistence**: Data persists in local storage/database; no cloud sync required.
3. **No due dates**: Todos do not have due dates or reminders.
4. **No categories/tags**: Todos are not organized into categories or tagged.
5. **No priority levels**: All todos have equal priority.
6. **No search/filter**: Users view all todos without filtering capabilities.
7. **Title only**: Todos have only a title, no description field.
8. **No sharing**: Todos cannot be shared with others.
9. **Web-based**: System is accessed via web browser.
10. **Standard performance**: Typical web application response times are acceptable.
