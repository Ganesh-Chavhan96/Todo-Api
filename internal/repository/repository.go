package repository

import "todo-basic/internal/domain"

type TodoRepository interface {
	Create(todo domain.Todo) (domain.Todo, error)
	GetByID(id string) (domain.Todo, error)
	List() ([]domain.Todo, error)
	Update(id string, changes domain.TodoUpdate) (domain.Todo, error)
	Delete(id string) error
}
