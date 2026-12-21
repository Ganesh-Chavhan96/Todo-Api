package repository

import "todo-basic/internal/domain"

type TodoRepository interface {
	Create(todo domain.Todo) (domain.Todo, error)
	GetByID(id string) (domain.Todo, error)
	List(filter domain.ListFilter) ([]domain.Todo, error)
	Update(id string, name *string, status *domain.Status) (domain.Todo, error)
	Delete(id string) error
}
