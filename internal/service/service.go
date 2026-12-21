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

	// status is optional, new todos start as pending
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

// List takes the raw query values. An empty status or search means "no filter".
func (s *TodoService) List(status, search string) ([]domain.Todo, error) {
	filter := domain.ListFilter{Search: strings.TrimSpace(search)}

	if status != "" {
		st := domain.Status(status)
		if !st.IsValid() {
			return nil, fmt.Errorf("%w: invalid status %q", domain.ErrInvalidInput, status)
		}
		filter.Status = &st
	}

	return s.repo.List(filter)
}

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
