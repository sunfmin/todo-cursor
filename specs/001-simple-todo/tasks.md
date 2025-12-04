# Tasks: Simple Todo System

**Input**: Design documents from `/specs/001-simple-todo/`  
**Prerequisites**: plan.md ✓, spec.md ✓, research.md ✓, data-model.md ✓, contracts/ ✓

**Testing**: TDD mandatory - write tests BEFORE implementation (protobuf → tests → implementation).  
**Organization**: Tasks grouped by user story for independent implementation.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3, US4)
- Include exact file paths in descriptions

## Project Structure

- **Protobuf**: `api/proto/todo/v1/` (source), `api/gen/todo/v1/` (generated)
- **Services**: `services/` (PUBLIC - business logic, returns protobuf)
- **Handlers**: `handlers/` (PUBLIC - HTTP layer with `*_test.go`)
- **Models**: `internal/models/` (GORM - internal only)
- **Config**: `internal/config/` (configuration loading)
- **Fixtures**: `testutil/` (helpers and fixtures)
- **Frontend**: `web/` (HTML/CSS/JS)
- **Entry Point**: `cmd/api/`

---

## Phase 1: Setup

- [x] T001 Initialize Go module with `go mod init github.com/todo-cursor` in project root
- [x] T002 [P] Create directory structure: `api/proto/todo/v1/`, `api/gen/todo/v1/`
- [x] T003 [P] Create directory structure: `services/`, `handlers/`, `internal/models/`, `internal/config/`
- [x] T004 [P] Create directory structure: `testutil/`, `cmd/api/`, `web/`
- [x] T005 [P] Copy protobuf definition from `specs/001-simple-todo/contracts/todo.proto` to `api/proto/todo/v1/todo.proto`
- [x] T006 Configure `protoc` with `protoc-gen-go` and generate code to `api/gen/todo/v1/`
- [x] T007 Create `go.mod` dependencies: gorm, postgres driver, testcontainers-go, opentracing, protobuf, go-cmp

---

## Phase 2: Foundation (⚠️ BLOCKS all user stories)

- [x] T010 Setup testcontainers-go with PostgreSQL in `testutil/db.go` (setupTestDB(), truncateTables())
- [x] T011 [P] Create test fixtures helper in `testutil/fixtures.go` (CreateTestTodo() with defaults)
- [x] T012 [P] Define sentinel errors in `services/errors.go` (ErrTodoNotFound, ErrEmptyTitle, ErrTitleTooLong)
- [x] T013 [P] Define HTTP error codes in `handlers/error_codes.go` (ErrorCode struct, Errors singleton, HandleServiceError())
- [x] T014 [P] Setup shared routing configuration in `handlers/routes.go` (SetupRoutes() returns http.Handler)
- [x] T015 [P] Setup middleware in `handlers/middleware.go` (CORS, logging, request ID)
- [x] T016 [P] Create configuration loader in `internal/config/config.go` (DATABASE_URL, PORT from env)
- [x] T017 Create GORM model in `internal/models/todo.go` (Todo struct with GORM tags)
- [x] T018 Create AutoMigrate function in `services/migrations.go` (exports migration for external apps)
- [x] T019 Create main entry point scaffold in `cmd/api/main.go` (loads config, connects DB, starts server)

---

## Phase 3: User Story 1 - Add a New Todo (P1) 🎯 MVP

**Goal**: Users can add new todo items with a title  
**Acceptance Scenarios**: US1-AS1 (create with valid title), US1-AS2 (whitespace trimming), US1-AS3 (reject empty)  
**Endpoint**: `POST /api/todos`

### Step 1: Protobuf (Design) 📝

- [x] T030 [US1] Verify CreateTodoRequest/CreateTodoResponse in `api/proto/todo/v1/todo.proto`
- [x] T031 [US1] Run `protoc` to generate Go code in `api/gen/todo/v1/todo.pb.go`

### Step 2: Tests (Red) 🔴

- [x] T035 [US1] Write test case "US1-AS1: Create todo with valid title" in `handlers/todo_handler_test.go`
- [x] T036 [US1] Write test case "US1-AS2: Create todo trims whitespace" in `handlers/todo_handler_test.go`
- [x] T037 [US1] Write test case "US1-AS3: Create todo rejects empty title" in `handlers/todo_handler_test.go`
- [x] T038 [P] [US1] Write edge case tests: title >500 chars, XSS injection, malformed JSON, wrong HTTP method
- [x] T039 [US1] **RUN TESTS** `go test -v ./handlers/...` - Verify FAIL (red) ❌

### Step 3: Implementation (Green) 🟢

- [x] T045 [US1] Define TodoService interface in `services/todo_service.go` with Create() method
- [x] T046 [US1] Implement todoService.Create() in `services/todo_service.go` (validation, trim, GORM create)
- [x] T047 [US1] Create TodoHandler.Create() in `handlers/todo_handler.go` (thin wrapper, uses r.Context())
- [x] T048 [US1] Register POST /api/todos route in `handlers/routes.go`
- [x] T049 [US1] Add OpenTracing span to Create handler and service method
- [x] T050 [US1] **RUN TESTS** `go test -v ./handlers/...` - Verify PASS (green) ✅

### Step 4: Refactor ♻️

- [x] T055 [US1] Extract validation logic to helper if needed, improve error messages
- [x] T056 [US1] **RUN TESTS** after each change ✅, run with `-race` flag ✅

### Step 5: Verify ✅

- [x] T060 [US1] Run `go test -coverprofile=coverage.out ./services/... ./handlers/...` - verify >80%
- [x] T061 [US1] Verify all US1 scenarios (AS1, AS2, AS3) and edge cases have passing tests

---

## Phase 4: User Story 2 - View All Todos (P1)

**Goal**: Users can see all todos in a list  
**Acceptance Scenarios**: US2-AS1 (list all), US2-AS2 (empty state), US2-AS3 (show completion status)  
**Endpoint**: `GET /api/todos`

### Step 1: Protobuf (Design) 📝

- [x] T070 [US2] Verify ListTodosRequest/ListTodosResponse in `api/proto/todo/v1/todo.proto`

### Step 2: Tests (Red) 🔴

- [x] T075 [US2] Write test case "US2-AS1: List todos returns all todos" in `handlers/todo_handler_test.go`
- [x] T076 [US2] Write test case "US2-AS2: List todos returns empty array" in `handlers/todo_handler_test.go`
- [x] T077 [US2] Write test case "US2-AS3: List todos shows completion status" in `handlers/todo_handler_test.go`
- [x] T078 [P] [US2] Write edge case tests: large list (100+ todos), wrong HTTP method
- [x] T079 [US2] **RUN TESTS** - Verify FAIL (red) ❌

### Step 3: Implementation (Green) 🟢

- [x] T085 [US2] Add List() method to TodoService interface in `services/todo_service.go`
- [x] T086 [US2] Implement todoService.List() (GORM query, ORDER BY created_at DESC)
- [x] T087 [US2] Create TodoHandler.List() in `handlers/todo_handler.go`
- [x] T088 [US2] Register GET /api/todos route in `handlers/routes.go`
- [x] T089 [US2] Add OpenTracing span to List handler and service method
- [x] T090 [US2] **RUN TESTS** - Verify PASS (green) ✅

### Step 4: Refactor & Verify ♻️

- [x] T095 [US2] Refactor, run tests after each change, run with `-race`
- [x] T096 [US2] Verify coverage >80%, all US2 scenarios tested

---

## Phase 5: User Story 3 - Mark Todo as Complete (P2)

**Goal**: Users can toggle todo completion status  
**Acceptance Scenarios**: US3-AS1 (mark complete), US3-AS2 (mark uncomplete/toggle)  
**Endpoint**: `PATCH /api/todos/{id}`

### Step 1: Protobuf (Design) 📝

- [x] T100 [US3] Verify UpdateTodoRequest/UpdateTodoResponse in `api/proto/todo/v1/todo.proto`

### Step 2: Tests (Red) 🔴

- [x] T105 [US3] Write test case "US3-AS1: Toggle todo marks as complete" in `handlers/todo_handler_test.go`
- [x] T106 [US3] Write test case "US3-AS2: Toggle todo marks as uncomplete" in `handlers/todo_handler_test.go`
- [x] T107 [P] [US3] Write edge case tests: toggle non-existent todo (404), invalid UUID, malformed JSON
- [x] T108 [US3] **RUN TESTS** - Verify FAIL (red) ❌

### Step 3: Implementation (Green) 🟢

- [x] T115 [US3] Add Update() method to TodoService interface in `services/todo_service.go`
- [x] T116 [US3] Implement todoService.Update() (find by ID, update completed, return ErrTodoNotFound if missing)
- [x] T117 [US3] Create TodoHandler.Update() in `handlers/todo_handler.go` (uses r.PathValue("id"))
- [x] T118 [US3] Register PATCH /api/todos/{id} route in `handlers/routes.go`
- [x] T119 [US3] Add OpenTracing span to Update handler and service method
- [x] T120 [US3] **RUN TESTS** - Verify PASS (green) ✅

### Step 4: Refactor & Verify ♻️

- [x] T125 [US3] Refactor, run tests after each change, run with `-race`
- [x] T126 [US3] Verify coverage >80%, all US3 scenarios tested

---

## Phase 6: User Story 4 - Delete a Todo (P3)

**Goal**: Users can delete todos they no longer need  
**Acceptance Scenarios**: US4-AS1 (delete removes from list), US4-AS2 (deleted not in list)  
**Endpoint**: `DELETE /api/todos/{id}`

### Step 1: Protobuf (Design) 📝

- [x] T130 [US4] Verify DeleteTodoRequest/DeleteTodoResponse in `api/proto/todo/v1/todo.proto`

### Step 2: Tests (Red) 🔴

- [x] T135 [US4] Write test case "US4-AS1: Delete todo removes from list" in `handlers/todo_handler_test.go`
- [x] T136 [US4] Write test case "US4-AS2: Deleted todo not in list" in `handlers/todo_handler_test.go`
- [x] T137 [P] [US4] Write edge case tests: delete non-existent todo (404 or 204 idempotent), invalid UUID
- [x] T138 [US4] **RUN TESTS** - Verify FAIL (red) ❌

### Step 3: Implementation (Green) 🟢

- [x] T145 [US4] Add Delete() method to TodoService interface in `services/todo_service.go`
- [x] T146 [US4] Implement todoService.Delete() (find by ID, delete, return ErrTodoNotFound if missing)
- [x] T147 [US4] Create TodoHandler.Delete() in `handlers/todo_handler.go` (returns 204 No Content)
- [x] T148 [US4] Register DELETE /api/todos/{id} route in `handlers/routes.go`
- [x] T149 [US4] Add OpenTracing span to Delete handler and service method
- [x] T150 [US4] **RUN TESTS** - Verify PASS (green) ✅

### Step 4: Refactor & Verify ♻️

- [x] T155 [US4] Refactor, run tests after each change, run with `-race`
- [x] T156 [US4] Verify coverage >80%, all US4 scenarios tested

---

## Phase 7: Frontend

**Goal**: Web UI for interacting with the todo system  
**Supports**: All user stories (US1-US4)

- [x] T160 [P] Create HTML structure in `web/index.html` (input field, todo list, empty state)
- [x] T161 [P] Create CSS styling in `web/style.css` (completed vs uncompleted visual distinction)
- [x] T162 Create JavaScript API client in `web/app.js` (fetch todos, create, toggle, delete)
- [x] T163 Implement create todo form submission in `web/app.js`
- [x] T164 Implement todo list rendering with completion toggle in `web/app.js`
- [x] T165 Implement delete functionality in `web/app.js`
- [x] T166 Add error handling and user feedback in `web/app.js`
- [x] T167 Add static file serving to `cmd/api/main.go` for `web/` directory

---

## Phase 8: Polish

- [x] T200 [P] Run `go test -coverprofile=coverage.out ./...` - verify >80% coverage
- [x] T201 [P] Run `go test -race ./...` - verify no race conditions
- [x] T202 [P] Run `go vet ./...` - verify no code issues
- [x] T203 Verify ALL acceptance scenarios (US1-AS1 through US4-AS2) have passing tests
- [x] T204 Verify ALL edge cases from spec have corresponding tests
- [x] T205 Security review: SQL injection prevention (parameterized queries via GORM)
- [x] T206 Security review: XSS prevention (HTML escaping in frontend)
- [x] T207 Code cleanup: Remove debug statements, ensure comments explain WHY
- [x] T208 Update `cmd/api/main.go` with graceful shutdown
- [ ] T209 Manual testing: Create, list, toggle, delete todos via UI

---

## Execution Order

**Phase Dependencies**:

```
Phase 1 (Setup) → Phase 2 (Foundation) → Phase 3-6 (User Stories) → Phase 7 (Frontend) → Phase 8 (Polish)
                                              ↓
                         Foundation BLOCKS all user stories
                                              ↓
                    US1 (P1) ──┬── US2 (P1) can run in parallel
                               │
                               ↓
                    US3 (P2) depends on US1 (needs todos to toggle)
                               ↓
                    US4 (P3) depends on US1 (needs todos to delete)
```

**Story Completion Order** (recommended):
1. **MVP**: Phase 1 → Phase 2 → Phase 3 (US1) + Phase 4 (US2) → Validate
2. **Increment 1**: Phase 5 (US3) → Validate
3. **Increment 2**: Phase 6 (US4) → Validate
4. **Finalize**: Phase 7 (Frontend) → Phase 8 (Polish)

**TDD Cycle** (Constitution Principle VI):
1. Protobuf → 2. Tests (red) → 3. Implementation (green) → 4. Refactor → 5. Verify
- Tests BEFORE implementation (mandatory)
- Run tests after EVERY code change
- Story complete ONLY when all tests pass

**Parallel Opportunities**:
- T002, T003, T004: Directory creation
- T011, T012, T013, T014, T015, T016: Foundation components
- T038: Edge case tests (US1)
- T078, T107, T137: Edge case tests (US2, US3, US4)
- T160, T161: Frontend HTML/CSS
- T200, T201, T202: Final verification

---

## Implementation Strategy

**MVP First** (User Stories 1 & 2 only):
```
Setup → Foundation → US1 (Create) → US2 (List) → Basic Frontend → Validate → Deploy
```
This delivers a functional todo app where users can add and view todos.

**Incremental**:
- Each story follows TDD cycle (Protobuf → Red → Green → Refactor → Verify)
- Checkpoint and validate after each story completion
- Frontend can be developed in parallel after US1+US2 backend is complete

**Parallel Team**:
- Complete Foundation together
- Then: Developer A → US1, Developer B → US2 (both P1, independent)
- Then: Developer A → US3, Developer B → US4
- Coordinate on protobuf changes and fixtures

---

## Summary

| Phase | Tasks | Parallel | Description |
|-------|-------|----------|-------------|
| 1: Setup | T001-T007 | 5 | Project initialization |
| 2: Foundation | T010-T019 | 7 | Blocking prerequisites |
| 3: US1 (P1) | T030-T061 | 2 | Add Todo - MVP |
| 4: US2 (P1) | T070-T096 | 2 | View Todos - MVP |
| 5: US3 (P2) | T100-T126 | 1 | Toggle Complete |
| 6: US4 (P3) | T130-T156 | 1 | Delete Todo |
| 7: Frontend | T160-T167 | 2 | Web UI |
| 8: Polish | T200-T209 | 3 | Final verification |

**Total Tasks**: 62  
**MVP Tasks** (Phases 1-4): 38  
**Parallel Opportunities**: 23 tasks can run in parallel

---

## Notes

**Conventions**:
- [P] = parallel (different files, no dependencies)
- [US#] = user story mapping
- Tests BEFORE implementation (TDD mandatory)
- Story complete ONLY when all tests pass

**Testing Requirements** (Constitution Principles I-IX):
- **I. Integration Testing**: Real PostgreSQL via testcontainers (NO mocking)
- **II. Table-Driven Design**: Test cases as structs with `name` fields
- **III. Edge Cases MANDATORY**: All spec edge cases must have tests
- **IV. ServeHTTP Testing**: Call root mux (NOT individual handlers)
- **V. Protobuf Structs**: Use `cmp.Diff()` with `protocmp.Transform()`
- **VI. Continuous Test Verification**: Run tests after EVERY change
- **VIII. Acceptance Scenario Coverage**: Every US#-AS# has corresponding test

**Architecture Requirements** (Constitution Principles X-XIII):
- **X. Service Layer**: Business logic in services/ (public), models in internal/
- **XI. Distributed Tracing**: OpenTracing spans on handlers and services
- **XII. Context-Aware**: All service methods accept context.Context
- **XIII. Error Handling**: Sentinel errors → HTTP error codes via HandleServiceError()

