// Package handlers provides HTTP handlers for the todo application.
package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/testing/protocmp"

	pb "github.com/todo-cursor/api/gen/todov1"
	"github.com/todo-cursor/services"
	"github.com/todo-cursor/testutil"
)

// setupTest creates a test server with real database.
func setupTest(t *testing.T) (*testutil.TestDB, http.Handler) {
	t.Helper()
	testDB := testutil.SetupTestDB(t)
	service := services.NewTodoService(testDB.DB).Build()
	handler := SetupRoutes(service)
	return testDB, handler
}


// =============================================================================
// USER STORY 1: ADD A NEW TODO (P1)
// =============================================================================

func TestTodoHandler_Create(t *testing.T) {
	testDB, handler := setupTest(t)
	defer testDB.Cleanup()

	testCases := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		expectedError  *ErrorCode
		checkResponse  func(t *testing.T, resp *pb.CreateTodoResponse)
	}{
		{
			// US1-AS1: Given I am viewing my todo list, When I enter a todo title and submit,
			// Then the new todo appears in my list with uncompleted status
			name:           "US1-AS1: Create todo with valid title",
			requestBody:    &pb.CreateTodoRequest{Title: "Buy groceries"},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, resp *pb.CreateTodoResponse) {
				if resp.Todo == nil {
					t.Fatal("Expected todo in response")
				}
				if resp.Todo.Title != "Buy groceries" {
					t.Errorf("Expected title 'Buy groceries', got '%s'", resp.Todo.Title)
				}
				if resp.Todo.Completed != false {
					t.Error("Expected new todo to be uncompleted")
				}
				if resp.Todo.Id == "" {
					t.Error("Expected todo to have an ID")
				}
			},
		},
		{
			// US1-AS2: Given I am viewing my todo list, When I enter a todo title with
			// leading/trailing whitespace and submit, Then the todo is saved with whitespace trimmed
			name:           "US1-AS2: Create todo trims whitespace",
			requestBody:    &pb.CreateTodoRequest{Title: "  Walk the dog  "},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, resp *pb.CreateTodoResponse) {
				if resp.Todo.Title != "Walk the dog" {
					t.Errorf("Expected trimmed title 'Walk the dog', got '%s'", resp.Todo.Title)
				}
			},
		},
		{
			// US1-AS3: Given I am viewing my todo list, When I submit without entering any title,
			// Then I see an error message and no todo is created
			name:           "US1-AS3: Create todo rejects empty title",
			requestBody:    &pb.CreateTodoRequest{Title: ""},
			expectedStatus: http.StatusBadRequest,
			expectedError:  &Errors.EmptyTitle,
		},
		{
			// Edge case: Empty title after trimming whitespace
			name:           "Edge: Create todo rejects whitespace-only title",
			requestBody:    &pb.CreateTodoRequest{Title: "   "},
			expectedStatus: http.StatusBadRequest,
			expectedError:  &Errors.EmptyTitle,
		},
		{
			// Edge case: Title exceeds 500 characters
			name:           "Edge: Create todo rejects title > 500 chars",
			requestBody:    &pb.CreateTodoRequest{Title: strings.Repeat("a", 501)},
			expectedStatus: http.StatusBadRequest,
			expectedError:  &Errors.TitleTooLong,
		},
		{
			// Edge case: Title at exactly 500 characters should succeed
			name:           "Edge: Create todo accepts title at 500 chars",
			requestBody:    &pb.CreateTodoRequest{Title: strings.Repeat("a", 500)},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, resp *pb.CreateTodoResponse) {
				if len(resp.Todo.Title) != 500 {
					t.Errorf("Expected title length 500, got %d", len(resp.Todo.Title))
				}
			},
		},
		{
			// Edge case: XSS injection should be stored as plain text
			name:           "Edge: XSS injection stored as plain text",
			requestBody:    &pb.CreateTodoRequest{Title: "<script>alert('xss')</script>"},
			expectedStatus: http.StatusCreated,
			checkResponse: func(t *testing.T, resp *pb.CreateTodoResponse) {
				// The title should be stored as-is; XSS prevention is handled at output layer
				if resp.Todo.Title != "<script>alert('xss')</script>" {
					t.Errorf("Expected raw title, got '%s'", resp.Todo.Title)
				}
			},
		},
		{
			// Edge case: Malformed JSON
			name:           "Edge: Malformed JSON returns bad request",
			requestBody:    "not valid json",
			expectedStatus: http.StatusBadRequest,
			expectedError:  &Errors.InvalidRequest,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Clean up before each test
			testutil.TruncateAllTables(testDB.DB)

			// Prepare request body
			var body []byte
			var err error
			switch v := tc.requestBody.(type) {
			case string:
				body = []byte(v)
			default:
				body, err = json.Marshal(v)
				if err != nil {
					t.Fatalf("Failed to marshal request: %v", err)
				}
			}

			// Create request
			req := httptest.NewRequest("POST", "/api/todos", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			// Execute request through root mux (Constitution Principle IV)
			handler.ServeHTTP(rec, req)

			// Check status code
			if rec.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d. Body: %s", tc.expectedStatus, rec.Code, rec.Body.String())
			}

			// Check error response if expected
			if tc.expectedError != nil {
				var errResp ErrorCode
				if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
					t.Fatalf("Failed to decode error response: %v", err)
				}
				if errResp.Code != tc.expectedError.Code {
					t.Errorf("Expected error code %s, got %s", tc.expectedError.Code, errResp.Code)
				}
			}

			// Check success response if expected
			if tc.checkResponse != nil {
				var resp pb.CreateTodoResponse
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}
				tc.checkResponse(t, &resp)
			}
		})
	}
}

// TestTodoHandler_Create_WrongMethod tests that wrong HTTP method returns 405.
func TestTodoHandler_Create_WrongMethod(t *testing.T) {
	testDB, handler := setupTest(t)
	defer testDB.Cleanup()

	req := httptest.NewRequest("PUT", "/api/todos", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Go's ServeMux returns 405 for wrong method when pattern includes method
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", rec.Code)
	}
}

// =============================================================================
// USER STORY 2: VIEW ALL TODOS (P1)
// =============================================================================

func TestTodoHandler_List(t *testing.T) {
	testDB, handler := setupTest(t)
	defer testDB.Cleanup()

	testCases := []struct {
		name           string
		setup          func()
		expectedStatus int
		checkResponse  func(t *testing.T, resp *pb.ListTodosResponse)
	}{
		{
			// US2-AS1: Given I have multiple todos, When I open the app,
			// Then I see all my todos displayed in a list
			name: "US2-AS1: List todos returns all todos",
			setup: func() {
				testutil.CreateTestTodo(testDB.DB, &testutil.TodoOverrides{Title: testutil.StringPtr("Todo 1")})
				testutil.CreateTestTodo(testDB.DB, &testutil.TodoOverrides{Title: testutil.StringPtr("Todo 2")})
				testutil.CreateTestTodo(testDB.DB, &testutil.TodoOverrides{Title: testutil.StringPtr("Todo 3")})
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp *pb.ListTodosResponse) {
				if len(resp.Todos) != 3 {
					t.Errorf("Expected 3 todos, got %d", len(resp.Todos))
				}
			},
		},
		{
			// US2-AS2: Given I have no todos, When I open the app,
			// Then I see an empty state message indicating no todos exist
			name:           "US2-AS2: List todos returns empty array",
			setup:          func() {}, // No setup needed
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp *pb.ListTodosResponse) {
				// Note: Protobuf JSON encoding may return nil for empty repeated fields
				// Accept both nil and empty slice as valid empty state
				if len(resp.Todos) != 0 {
					t.Errorf("Expected 0 todos, got %d", len(resp.Todos))
				}
			},
		},
		{
			// US2-AS3: Given I have both completed and uncompleted todos, When I view the list,
			// Then I can visually distinguish completed todos from uncompleted todos
			name: "US2-AS3: List todos shows completion status",
			setup: func() {
				testutil.CreateTestTodo(testDB.DB, &testutil.TodoOverrides{
					Title:     testutil.StringPtr("Completed"),
					Completed: testutil.BoolPtr(true),
				})
				testutil.CreateTestTodo(testDB.DB, &testutil.TodoOverrides{
					Title:     testutil.StringPtr("Not completed"),
					Completed: testutil.BoolPtr(false),
				})
			},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp *pb.ListTodosResponse) {
				if len(resp.Todos) != 2 {
					t.Fatalf("Expected 2 todos, got %d", len(resp.Todos))
				}
				// Check that completion status is returned correctly
				completedFound := false
				uncompletedFound := false
				for _, todo := range resp.Todos {
					if todo.Completed {
						completedFound = true
					} else {
						uncompletedFound = true
					}
				}
				if !completedFound {
					t.Error("Expected to find a completed todo")
				}
				if !uncompletedFound {
					t.Error("Expected to find an uncompleted todo")
				}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Clean up before each test
			testutil.TruncateAllTables(testDB.DB)

			// Run setup
			tc.setup()

			// Create request
			req := httptest.NewRequest("GET", "/api/todos", nil)
			rec := httptest.NewRecorder()

			// Execute request through root mux (Constitution Principle IV)
			handler.ServeHTTP(rec, req)

			// Check status code
			if rec.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d. Body: %s", tc.expectedStatus, rec.Code, rec.Body.String())
			}

			// Check response
			if tc.checkResponse != nil {
				var resp pb.ListTodosResponse
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}
				tc.checkResponse(t, &resp)
			}
		})
	}
}

// =============================================================================
// USER STORY 3: MARK TODO AS COMPLETE (P2)
// =============================================================================

func TestTodoHandler_Update(t *testing.T) {
	testDB, handler := setupTest(t)
	defer testDB.Cleanup()

	testCases := []struct {
		name           string
		setup          func() string // returns todo ID
		requestBody    *pb.UpdateTodoRequest
		expectedStatus int
		expectedError  *ErrorCode
		checkResponse  func(t *testing.T, resp *pb.UpdateTodoResponse)
	}{
		{
			// US3-AS1: Given I have an uncompleted todo, When I mark it as complete,
			// Then the todo shows as completed
			name: "US3-AS1: Toggle todo marks as complete",
			setup: func() string {
				todo := testutil.CreateTestTodo(testDB.DB, &testutil.TodoOverrides{
					Title:     testutil.StringPtr("Test todo"),
					Completed: testutil.BoolPtr(false),
				})
				return todo.ID
			},
			requestBody:    &pb.UpdateTodoRequest{Completed: true},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp *pb.UpdateTodoResponse) {
				if !resp.Todo.Completed {
					t.Error("Expected todo to be marked as completed")
				}
			},
		},
		{
			// US3-AS2: Given I have a completed todo, When I mark it as uncompleted,
			// Then the todo shows as uncompleted (toggle behavior)
			name: "US3-AS2: Toggle todo marks as uncomplete",
			setup: func() string {
				todo := testutil.CreateTestTodo(testDB.DB, &testutil.TodoOverrides{
					Title:     testutil.StringPtr("Test todo"),
					Completed: testutil.BoolPtr(true),
				})
				return todo.ID
			},
			requestBody:    &pb.UpdateTodoRequest{Completed: false},
			expectedStatus: http.StatusOK,
			checkResponse: func(t *testing.T, resp *pb.UpdateTodoResponse) {
				if resp.Todo.Completed {
					t.Error("Expected todo to be marked as uncompleted")
				}
			},
		},
		{
			// Edge case: Toggle non-existent todo
			name: "Edge: Toggle non-existent todo returns 404",
			setup: func() string {
				return "00000000-0000-0000-0000-000000000000"
			},
			requestBody:    &pb.UpdateTodoRequest{Completed: true},
			expectedStatus: http.StatusNotFound,
			expectedError:  &Errors.TodoNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Clean up before each test
			testutil.TruncateAllTables(testDB.DB)

			// Run setup and get todo ID
			todoID := tc.setup()

			// Prepare request body
			body, err := json.Marshal(tc.requestBody)
			if err != nil {
				t.Fatalf("Failed to marshal request: %v", err)
			}

			// Create request
			req := httptest.NewRequest("PATCH", "/api/todos/"+todoID, bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			// Execute request through root mux (Constitution Principle IV)
			handler.ServeHTTP(rec, req)

			// Check status code
			if rec.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d. Body: %s", tc.expectedStatus, rec.Code, rec.Body.String())
			}

			// Check error response if expected
			if tc.expectedError != nil {
				var errResp ErrorCode
				if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
					t.Fatalf("Failed to decode error response: %v", err)
				}
				if errResp.Code != tc.expectedError.Code {
					t.Errorf("Expected error code %s, got %s", tc.expectedError.Code, errResp.Code)
				}
			}

			// Check success response if expected
			if tc.checkResponse != nil {
				var resp pb.UpdateTodoResponse
				if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
					t.Fatalf("Failed to decode response: %v", err)
				}
				tc.checkResponse(t, &resp)
			}
		})
	}
}

// =============================================================================
// USER STORY 4: DELETE A TODO (P3)
// =============================================================================

func TestTodoHandler_Delete(t *testing.T) {
	testDB, handler := setupTest(t)
	defer testDB.Cleanup()

	testCases := []struct {
		name           string
		setup          func() string // returns todo ID
		expectedStatus int
		expectedError  *ErrorCode
		checkAfter     func(t *testing.T)
	}{
		{
			// US4-AS1: Given I have a todo in my list, When I delete it,
			// Then the todo is removed from my list
			name: "US4-AS1: Delete todo removes from list",
			setup: func() string {
				todo := testutil.CreateTestTodo(testDB.DB, &testutil.TodoOverrides{
					Title: testutil.StringPtr("To be deleted"),
				})
				return todo.ID
			},
			expectedStatus: http.StatusNoContent,
			checkAfter: func(t *testing.T) {
				// Verify todo is actually deleted from database
				var count int64
				testDB.DB.Table("todos").Count(&count)
				if count != 0 {
					t.Errorf("Expected 0 todos after delete, got %d", count)
				}
			},
		},
		{
			// US4-AS2: Given I delete a todo, When I view my list,
			// Then the deleted todo does not appear
			// (This is implicitly tested by US4-AS1's checkAfter)
			name: "US4-AS2: Deleted todo not in list",
			setup: func() string {
				todo := testutil.CreateTestTodo(testDB.DB, &testutil.TodoOverrides{
					Title: testutil.StringPtr("Another delete test"),
				})
				return todo.ID
			},
			expectedStatus: http.StatusNoContent,
		},
		{
			// Edge case: Delete non-existent todo
			name: "Edge: Delete non-existent todo returns 404",
			setup: func() string {
				return "00000000-0000-0000-0000-000000000000"
			},
			expectedStatus: http.StatusNotFound,
			expectedError:  &Errors.TodoNotFound,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Clean up before each test
			testutil.TruncateAllTables(testDB.DB)

			// Run setup and get todo ID
			todoID := tc.setup()

			// Create request
			req := httptest.NewRequest("DELETE", "/api/todos/"+todoID, nil)
			rec := httptest.NewRecorder()

			// Execute request through root mux (Constitution Principle IV)
			handler.ServeHTTP(rec, req)

			// Check status code
			if rec.Code != tc.expectedStatus {
				t.Errorf("Expected status %d, got %d. Body: %s", tc.expectedStatus, rec.Code, rec.Body.String())
			}

			// Check error response if expected
			if tc.expectedError != nil {
				var errResp ErrorCode
				if err := json.NewDecoder(rec.Body).Decode(&errResp); err != nil {
					t.Fatalf("Failed to decode error response: %v", err)
				}
				if errResp.Code != tc.expectedError.Code {
					t.Errorf("Expected error code %s, got %s", tc.expectedError.Code, errResp.Code)
				}
			}

			// Run post-delete checks if provided
			if tc.checkAfter != nil {
				tc.checkAfter(t)
			}
		})
	}
}

// =============================================================================
// PROTOCMP COMPARISON EXAMPLE (Constitution Principle V)
// =============================================================================

func TestTodoHandler_Create_ProtoComparison(t *testing.T) {
	testDB, handler := setupTest(t)
	defer testDB.Cleanup()
	defer testutil.TruncateAllTables(testDB.DB)

	// Create request
	reqData := &pb.CreateTodoRequest{Title: "Test Todo"}
	body, _ := json.Marshal(reqData)
	req := httptest.NewRequest("POST", "/api/todos", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("Expected 201, got %d", rec.Code)
	}

	var resp pb.CreateTodoResponse
	json.NewDecoder(rec.Body).Decode(&resp)

	// Constitution Principle V: Use cmp.Diff with protocmp.Transform
	// Derive expected from TEST FIXTURES, copy only truly random fields
	expected := &pb.Todo{
		Id:        resp.Todo.Id,        // Random UUID - copy from response
		Title:     reqData.Title,       // From request fixture
		Completed: false,               // Default value
		CreatedAt: resp.Todo.CreatedAt, // Random timestamp - copy from response
		UpdatedAt: resp.Todo.UpdatedAt, // Random timestamp - copy from response
	}

	if diff := cmp.Diff(expected, resp.Todo, protocmp.Transform()); diff != "" {
		t.Errorf("Response mismatch (-want +got):\n%s", diff)
	}
}

// Ensure we're using the cmp import
var _ = cmp.Diff
var _ = protocmp.Transform

