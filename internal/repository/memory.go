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

	result := []domain.Todo{}
	search := strings.ToLower(filter.Search)
	for _, todo := range r.todos {
		if filter.Status != nil && todo.Status != *filter.Status {
			continue
		}
		if !strings.Contains(strings.ToLower(todo.Name), search) {
			continue
		}
		if filter.Cursor > 0 {
			id, _ := strconv.Atoi(todo.ID)
			if id <= filter.Cursor {
				continue
			}
		}
		result = append(result, todo)
	}

	slices.SortFunc(result, func(a, b domain.Todo) int {
		idA, _ := strconv.Atoi(a.ID)
		idB, _ := strconv.Atoi(b.ID)
		return idA - idB
	})

	if filter.Offset >= len(result) {
		return []domain.Todo{}, nil
	}
	result = result[filter.Offset:]
	if filter.Limit > 0 && filter.Limit < len(result) {
		result = result[:filter.Limit]
	}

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
