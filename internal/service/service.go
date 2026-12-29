package service

import (
	"fmt"
	"strings"
	"time"

	"todo-basic/internal/domain"
	"todo-basic/internal/repository"
)

type TodoService struct {
	repo repository.TodoRepository
}

func NewTodoService(repo repository.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) Create(name string, status domain.Status) (domain.Todo, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return domain.Todo{}, fmt.Errorf("%w: name is required", domain.ErrInvalidInput)
	}

	if status == "" {
		status = domain.StatusPending
	} else if !status.IsValid() {
		return domain.Todo{}, fmt.Errorf("%w: invalid status %q", domain.ErrInvalidInput, status)
	}

	now := time.Now().UTC()
	todo := domain.Todo{
		Name:      name,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
	}

	return s.repo.Create(todo)
}

func (s *TodoService) GetByID(id string) (domain.Todo, error) {
	return s.repo.GetByID(id)
}

func (s *TodoService) List(status, search string, limit, offset, cursor int) ([]domain.Todo, error) {
	if limit < 0 || offset < 0 || cursor < 0 {
		return nil, fmt.Errorf("%w: limit and offset and cursor  must be non-negative", domain.ErrInvalidInput)
	}
	if limit == 0 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	filter := domain.ListFilter{
		Search: strings.TrimSpace(search),
		Limit:  limit,
		Offset: offset,
		Cursor: cursor,
	}
	if status != "" {
		st := domain.Status(status)
		if !st.IsValid() {
			return nil, fmt.Errorf("%w: invalid status %q", domain.ErrInvalidInput, status)
		}
		filter.Status = &st
	}
	return s.repo.List(filter)
}

// func (s *TodoService) ListCursor(status, search string, limit, cursor int) ([]domain.Todo, error) {
// 	if limit < 0 || cursor < 0 {
// 		return nil, fmt.Errorf("%w: limit and cursor must be non-negative", domain.ErrInvalidInput)
// 	}
// 	if limit == 0 {
// 		limit = 10
// 	}
// 	if limit > 100 {
// 		limit = 100
// 	}
// 	filter := domain.ListFilter{
// 		Search: strings.TrimSpace(search),
// 		Limit:  limit,
// 		Cursor: cursor,
// 	}
// 	if status != "" {
// 		st := domain.Status(status)
// 		if !st.IsValid() {
// 			return nil, fmt.Errorf("%w: invalid status %q", domain.ErrInvalidInput, status)
// 		}
// 		filter.Status = &st
// 	}
// 	return s.repo.List(filter)
// }

func (s *TodoService) Update(id string, name *string, status *domain.Status) (domain.Todo, error) {
	if name == nil && status == nil {
		return domain.Todo{}, fmt.Errorf("%w: at least one of name or status must be provided", domain.ErrInvalidInput)
	}

	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return domain.Todo{}, fmt.Errorf("%w: name cannot be empty", domain.ErrInvalidInput)
		}
		name = &trimmed
	}

	if status != nil && !status.IsValid() {
		return domain.Todo{}, fmt.Errorf("%w: invalid status %q", domain.ErrInvalidInput, *status)
	}

	return s.repo.Update(id, name, status)
}

func (s *TodoService) Delete(id string) error {
	return s.repo.Delete(id)
}
