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

func (s *TodoService) List() ([]domain.Todo, error) {
	return s.repo.List()
}

func (s *TodoService) Update(id string, name *string, status *domain.Status) (domain.Todo, error) {
	if name == nil && status == nil {
		return domain.Todo{}, fmt.Errorf("%w: at least one of name or status must be provided", domain.ErrInvalidInput)
	}

	changes := domain.TodoUpdate{
		Status:    status,
		UpdatedAt: time.Now().UTC(),
	}

	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return domain.Todo{}, fmt.Errorf("%w: name cannot be empty", domain.ErrInvalidInput)
		}
		changes.Name = &trimmed
	}

	if status != nil && !status.IsValid() {
		return domain.Todo{}, fmt.Errorf("%w: invalid status %q", domain.ErrInvalidInput, *status)
	}

	return s.repo.Update(id, changes)
}

func (s *TodoService) Delete(id string) error {
	return s.repo.Delete(id)
}
