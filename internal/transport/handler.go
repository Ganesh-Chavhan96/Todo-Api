package transport

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"todo-basic/internal/domain"
	"todo-basic/internal/service"
)

type Handler struct {
	svc *service.TodoService
}

func NewHandler(svc *service.TodoService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/todos", h.createTodo)
	mux.HandleFunc("GET /v1/todos", h.listTodos)
	mux.HandleFunc("GET /v1/todos/cursor", h.listTodosCursor)
	mux.HandleFunc("GET /v1/todos/{id}", h.getTodo)
	mux.HandleFunc("PATCH /v1/todos/{id}", h.updateTodo)
	mux.HandleFunc("DELETE /v1/todos/{id}", h.deleteTodo)
}

type createTodoRequest struct {
	Name   string        `json:"name"`
	Status domain.Status `json:"status"`
}

type updateTodoRequest struct {
	Name   *string        `json:"name"`
	Status *domain.Status `json:"status"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (h *Handler) createTodo(w http.ResponseWriter, r *http.Request) {
	var req createTodoRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "request body must be valid JSON")
		return
	}

	todo, err := h.svc.Create(req.Name, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, todo)
}

func (h *Handler) getTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	todo, err := h.svc.GetByID(id)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, todo)
}

func (h *Handler) listTodos(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	limit := 0
	if raw := query.Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid_param", "Limit must be an integer")
			return
		}
		limit = v
	}
	offset := 0
	if raw := query.Get("offset"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid_param", "offset must be an integer")
			return
		}
		offset = v
	}

	todos, err := h.svc.List(query.Get("status"), query.Get("search"), limit, offset, 0)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todos)
}

func (h *Handler) listTodosCursor(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	cursor := 0
	if raw := query.Get("cursor"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid_param", "Cursor must be an integer")
			return
		}
		cursor = v
	}

	limit := 0
	if raw := query.Get("limit"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "Invalid_param", "Limit must be an integer")
			return
		}
		limit = v
	}
	todos, err := h.svc.List(query.Get("Status"), query.Get("search"), limit, 0, cursor)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, todos)

}

func (h *Handler) updateTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req updateTodoRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "request body must be valid JSON")
		return
	}

	todo, err := h.svc.Update(id, req.Name, req.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, todo)
}

func (h *Handler) deleteTodo(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if err := h.svc.Delete(id); err != nil {
		writeServiceError(w, err)
		return
	}

	// 204 means success with no response body
	w.WriteHeader(http.StatusNoContent)
}

// writeServiceError picks the HTTP status that matches the error.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())
	default:
		log.Printf("internal error: %v", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "an unexpected error occurred")
	}
}

// decodeJSON reads the JSON body into dst. It limits the body to 1 MB
// and rejects fields we don't know about (for example a typo like "nmae").
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{
		Error: errorBody{Code: code, Message: message},
	})
}
