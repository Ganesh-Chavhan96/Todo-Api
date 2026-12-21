package transport

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"todo-basic/internal/domain"
	"todo-basic/internal/repository"
	"todo-basic/internal/service"
)

// newTestServer builds the real app (memory repository, service, handler)
// and returns a function that sends a request to it without opening a port.
func newTestServer() func(method, path, body string) *httptest.ResponseRecorder {
	repo := repository.NewMemoryRepository()
	handler := NewHandler(service.NewTodoService(repo))

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	return func(method, path, body string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
}

func decodeTodo(t *testing.T, rec *httptest.ResponseRecorder) domain.Todo {
	t.Helper()
	var todo domain.Todo
	if err := json.NewDecoder(rec.Body).Decode(&todo); err != nil {
		t.Fatalf("response is not a todo: %v (body %q)", err, rec.Body.String())
	}
	return todo
}

func decodeTodos(t *testing.T, rec *httptest.ResponseRecorder) []domain.Todo {
	t.Helper()
	var todos []domain.Todo
	if err := json.NewDecoder(rec.Body).Decode(&todos); err != nil {
		t.Fatalf("response is not a list: %v (body %q)", err, rec.Body.String())
	}
	return todos
}

// checkError makes sure the response has the right status and error code.
func checkError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, wantStatus, rec.Body.String())
	}

	var body errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("error response is not JSON: %v", err)
	}
	if body.Error.Code != wantCode {
		t.Errorf("error code = %q, want %q", body.Error.Code, wantCode)
	}
	if body.Error.Message == "" {
		t.Error("error message is empty")
	}
}

func TestCreateTodo(t *testing.T) {
	send := newTestServer()

	rec := send("POST", "/v1/todos", `{"name":"  buy milk  "}`)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %q)", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q", got)
	}
	todo := decodeTodo(t, rec)
	if todo.ID == "" || todo.Name != "buy milk" || todo.Status != domain.StatusPending {
		t.Errorf("unexpected todo: %+v", todo)
	}
}

func TestCreateTodoErrors(t *testing.T) {
	tests := []struct {
		name     string
		body     string
		wantCode string
	}{
		{"not json", `not json`, "INVALID_JSON"},
		{"empty body", ``, "INVALID_JSON"},
		{"unknown field", `{"nmae":"typo"}`, "INVALID_JSON"},
		{"wrong type", `{"name":123}`, "INVALID_JSON"},
		{"missing name", `{}`, "INVALID_INPUT"},
		{"blank name", `{"name":"   "}`, "INVALID_INPUT"},
		{"unknown status", `{"name":"a","status":"done"}`, "INVALID_INPUT"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			send := newTestServer()

			checkError(t, send("POST", "/v1/todos", tt.body), http.StatusBadRequest, tt.wantCode)

			list := decodeTodos(t, send("GET", "/v1/todos", ""))
			if len(list) != 0 {
				t.Error("a rejected request must not create a todo")
			}
		})
	}
}

func TestGetTodo(t *testing.T) {
	send := newTestServer()
	send("POST", "/v1/todos", `{"name":"buy milk"}`)

	rec := send("GET", "/v1/todos/1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if todo := decodeTodo(t, rec); todo.ID != "1" || todo.Name != "buy milk" {
		t.Errorf("unexpected todo: %+v", todo)
	}

	checkError(t, send("GET", "/v1/todos/99", ""), http.StatusNotFound, "NOT_FOUND")
	checkError(t, send("GET", "/v1/todos/abc", ""), http.StatusNotFound, "NOT_FOUND")
}

func TestListTodos(t *testing.T) {
	send := newTestServer()

	rec := send("GET", "/v1/todos", "")
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Errorf("empty list: status %d, body %q, want 200 and []", rec.Code, rec.Body.String())
	}

	send("POST", "/v1/todos", `{"name":"Buy milk"}`)
	send("POST", "/v1/todos", `{"name":"Walk dog","status":"completed"}`)
	send("POST", "/v1/todos", `{"name":"Milk the cow","status":"completed"}`)

	tests := []struct {
		name  string
		path  string
		count int
	}{
		{"all", "/v1/todos", 3},
		{"by status", "/v1/todos?status=completed", 2},
		{"by search", "/v1/todos?search=MILK", 2},
		{"status and search", "/v1/todos?status=completed&search=milk", 1},
		{"empty parameters mean no filter", "/v1/todos?status=&search=", 3},
		{"no match", "/v1/todos?search=zzz", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send("GET", tt.path, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200", rec.Code)
			}
			if got := len(decodeTodos(t, rec)); got != tt.count {
				t.Errorf("got %d todos, want %d", got, tt.count)
			}
		})
	}

	checkError(t, send("GET", "/v1/todos?status=done", ""), http.StatusBadRequest, "INVALID_INPUT")
}

func TestUpdateTodo(t *testing.T) {
	send := newTestServer()
	send("POST", "/v1/todos", `{"name":"old"}`)

	rec := send("PATCH", "/v1/todos/1", `{"status":"completed"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %q)", rec.Code, rec.Body.String())
	}
	if todo := decodeTodo(t, rec); todo.Name != "old" || todo.Status != domain.StatusCompleted {
		t.Errorf("unexpected todo: %+v", todo)
	}

	rec = send("PATCH", "/v1/todos/1", `{"name":" new "}`)
	if todo := decodeTodo(t, rec); todo.Name != "new" || todo.Status != domain.StatusCompleted {
		t.Errorf("unexpected todo: %+v", todo)
	}

	errorCases := []struct {
		name     string
		path     string
		body     string
		status   int
		wantCode string
	}{
		{"not json", "/v1/todos/1", `nope`, 400, "INVALID_JSON"},
		{"unknown field", "/v1/todos/1", `{"title":"x"}`, 400, "INVALID_JSON"},
		{"nothing to change", "/v1/todos/1", `{}`, 400, "INVALID_INPUT"},
		{"blank name", "/v1/todos/1", `{"name":"  "}`, 400, "INVALID_INPUT"},
		{"unknown status", "/v1/todos/1", `{"status":"done"}`, 400, "INVALID_INPUT"},
		{"unknown id", "/v1/todos/99", `{"name":"x"}`, 404, "NOT_FOUND"},
	}
	for _, tt := range errorCases {
		t.Run(tt.name, func(t *testing.T) {
			checkError(t, send("PATCH", tt.path, tt.body), tt.status, tt.wantCode)
		})
	}
}

func TestDeleteTodo(t *testing.T) {
	send := newTestServer()
	send("POST", "/v1/todos", `{"name":"buy milk"}`)

	rec := send("DELETE", "/v1/todos/1", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Errorf("a 204 response must have no body, got %q", rec.Body.String())
	}

	checkError(t, send("GET", "/v1/todos/1", ""), http.StatusNotFound, "NOT_FOUND")
	checkError(t, send("DELETE", "/v1/todos/1", ""), http.StatusNotFound, "NOT_FOUND")
}

func TestRouting(t *testing.T) {
	send := newTestServer()

	if rec := send("GET", "/nothing-here", ""); rec.Code != http.StatusNotFound {
		t.Errorf("unknown path: status = %d, want 404", rec.Code)
	}
	if rec := send("PUT", "/v1/todos/1", `{}`); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("PUT: status = %d, want 405", rec.Code)
	}
	if rec := send("DELETE", "/v1/todos", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE on the collection: status = %d, want 405", rec.Code)
	}
}
