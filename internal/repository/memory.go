package repository

import (
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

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

func (r *MemoryRepository) List(filter domain.ListFilter) ([]domain.Todo, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]domain.Todo, 0, len(r.todos))
	search := strings.ToLower(filter.Search)
	for _, todo := range r.todos {
		if filter.Status != nil && todo.Status != *filter.Status {
			continue
		}
		if !strings.Contains(strings.ToLower(todo.Name), search) {
			continue
		}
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

func (r *MemoryRepository) Update(id string, name *string, status *domain.Status) (domain.Todo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	todo, ok := r.todos[id]
	if !ok {
		return domain.Todo{}, domain.ErrNotFound
	}

	if name != nil {
		todo.Name = *name
	}
	if status != nil {
		todo.Status = *status
	}
	todo.UpdatedAt = time.Now().UTC()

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
