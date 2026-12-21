package repository

import (
	"slices"
	"strconv"
	"sync"

	"todo-basic/internal/domain"
)

type MemoryRepository struct {
	mu     sync.RWMutex
	todos  map[string]domain.Todo
	nextID int
}

// var _ TodoRepository = (*MemoryRepository)(nil)

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		todos: make(map[string]domain.Todo),
	}
}

func (r *MemoryRepository) Create(todo domain.Todo) (domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.nextID++
	todo.ID = strconv.Itoa(r.nextID)
	r.todos[todo.ID] = todo
	return todo, nil
}

func (r *MemoryRepository) GetByID(id string) (domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	todo, ok := r.todos[id]
	if !ok {
		return domain.Todo{}, domain.ErrNotFound
	}
	return todo, nil
}

func (r *MemoryRepository) List() ([]domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Todo, 0, len(r.todos))
	for _, todo := range r.todos {
		result = append(result, todo)
	}

	slices.SortFunc(result, func(a, b domain.Todo) int {
		if len(a.ID) != len(b.ID) {
			return len(a.ID) - len(b.ID)
		}
		if a.ID < b.ID {
			return -1
		}
		if a.ID > b.ID {
			return 1
		}
		return 0
	})

	return result, nil
}

func (r *MemoryRepository) Update(id string, changes domain.TodoUpdate) (domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	todo, ok := r.todos[id]
	if !ok {
		return domain.Todo{}, domain.ErrNotFound
	}

	if changes.Name != nil {
		todo.Name = *changes.Name
	}
	if changes.Status != nil {
		todo.Status = *changes.Status
	}
	todo.UpdatedAt = changes.UpdatedAt

	r.todos[id] = todo
	return todo, nil
}

func (r *MemoryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.todos[id]; !ok {
		return domain.ErrNotFound
	}

	delete(r.todos, id)
	return nil
}
