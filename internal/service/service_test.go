package service

import (
	"errors"
	"testing"

	"todo-basic/internal/domain"
	"todo-basic/internal/repository"
)

// The service is tested with the real in-memory repository, so no mocks are needed.
func newTestService() *TodoService {
	return NewTodoService(repository.NewMemoryRepository())
}

func TestCreate(t *testing.T) {
	t.Run("trims the name and defaults the status to pending", func(t *testing.T) {
		svc := newTestService()

		todo, err := svc.Create("  buy milk  ", "")
		if err != nil {
			t.Fatal(err)
		}
		if todo.Name != "buy milk" {
			t.Errorf("name = %q, want %q", todo.Name, "buy milk")
		}
		if todo.Status != domain.StatusPending {
			t.Errorf("status = %q, want pending", todo.Status)
		}
		if todo.ID == "" || todo.CreatedAt.IsZero() || !todo.CreatedAt.Equal(todo.UpdatedAt) {
			t.Errorf("id and timestamps were not set properly: %+v", todo)
		}
	})

	t.Run("keeps a valid status", func(t *testing.T) {
		svc := newTestService()

		todo, err := svc.Create("buy milk", domain.StatusCompleted)
		if err != nil {
			t.Fatal(err)
		}
		if todo.Status != domain.StatusCompleted {
			t.Errorf("status = %q, want completed", todo.Status)
		}
	})

	invalid := []struct {
		name   string
		todo   string
		status domain.Status
	}{
		{"empty name", "", ""},
		{"blank name", "   ", ""},
		{"unknown status", "buy milk", "done"},
	}
	for _, tt := range invalid {
		t.Run("rejects "+tt.name, func(t *testing.T) {
			svc := newTestService()

			_, err := svc.Create(tt.todo, tt.status)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Errorf("got %v, want ErrInvalidInput", err)
			}

			todos, _ := svc.List("", "")
			if len(todos) != 0 {
				t.Error("an invalid todo must not be saved")
			}
		})
	}
}

func TestUpdate(t *testing.T) {
	newName := func(s string) *string { return &s }
	newStatus := func(s domain.Status) *domain.Status { return &s }

	t.Run("changes the name and trims it", func(t *testing.T) {
		svc := newTestService()
		created, _ := svc.Create("old", "")

		updated, err := svc.Update(created.ID, newName("  new  "), nil)
		if err != nil {
			t.Fatal(err)
		}
		if updated.Name != "new" || updated.Status != domain.StatusPending {
			t.Errorf("got %+v", updated)
		}
	})

	t.Run("changes the status", func(t *testing.T) {
		svc := newTestService()
		created, _ := svc.Create("old", "")

		updated, err := svc.Update(created.ID, nil, newStatus(domain.StatusCompleted))
		if err != nil {
			t.Fatal(err)
		}
		if updated.Name != "old" || updated.Status != domain.StatusCompleted {
			t.Errorf("got %+v", updated)
		}
	})

	invalid := []struct {
		name   string
		id     string
		todo   *string
		status *domain.Status
		want   error
	}{
		{"nothing to change", "1", nil, nil, domain.ErrInvalidInput},
		{"empty name", "1", newName(""), nil, domain.ErrInvalidInput},
		{"blank name", "1", newName("   "), nil, domain.ErrInvalidInput},
		{"unknown status", "1", nil, newStatus("done"), domain.ErrInvalidInput},
		{"unknown id", "99", newName("x"), nil, domain.ErrNotFound},
	}
	for _, tt := range invalid {
		t.Run("rejects "+tt.name, func(t *testing.T) {
			svc := newTestService()
			svc.Create("old", "") // gets id 1

			_, err := svc.Update(tt.id, tt.todo, tt.status)
			if !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}

	t.Run("a rejected update changes nothing", func(t *testing.T) {
		svc := newTestService()
		created, _ := svc.Create("old", "")

		svc.Update(created.ID, newName("new"), newStatus("done"))

		got, _ := svc.GetByID(created.ID)
		if got.Name != "old" {
			t.Errorf("name was changed to %q even though the update was invalid", got.Name)
		}
	})
}

func TestList(t *testing.T) {
	svc := newTestService()
	svc.Create("Buy milk", domain.StatusPending)
	svc.Create("Walk dog", domain.StatusCompleted)
	svc.Create("Milk the cow", domain.StatusCompleted)

	tests := []struct {
		name    string
		status  string
		search  string
		want    int
		wantErr error
	}{
		{"no filter", "", "", 3, nil},
		{"by status", "completed", "", 2, nil},
		{"by search", "", "milk", 2, nil},
		{"search is trimmed", "", "  milk  ", 2, nil},
		{"status and search", "completed", "milk", 1, nil},
		{"unknown status", "done", "", 0, domain.ErrInvalidInput},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			todos, err := svc.List(tt.status, tt.search)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}
			if len(todos) != tt.want {
				t.Errorf("got %d todos, want %d", len(todos), tt.want)
			}
		})
	}
}

func TestGetAndDelete(t *testing.T) {
	svc := newTestService()
	created, _ := svc.Create("buy milk", "")

	got, err := svc.GetByID(created.ID)
	if err != nil || got.Name != "buy milk" {
		t.Fatalf("GetByID = %+v, %v", got, err)
	}

	if err := svc.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetByID(created.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("after delete got %v, want ErrNotFound", err)
	}
	if err := svc.Delete(created.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("second delete got %v, want ErrNotFound", err)
	}
}
