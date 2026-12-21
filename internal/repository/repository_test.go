package repository

import (
	"database/sql"
	"errors"
	"path/filepath"
	"sync"
	"testing"
	"time"

	_ "modernc.org/sqlite"

	"todo-basic/internal/domain"
)

// Both repositories must behave the same, so one set of tests runs against each.
func TestMemoryRepository(t *testing.T) {
	runRepositoryTests(t, func(t *testing.T) TodoRepository {
		return NewMemoryRepository()
	})
}

func TestSQLRepository(t *testing.T) {
	runRepositoryTests(t, func(t *testing.T) TodoRepository {
		path := filepath.Join(t.TempDir(), "test.db")
		db, err := sql.Open("sqlite", path)
		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		t.Cleanup(func() { db.Close() })

		repo, err := NewSQLRepository(db)
		if err != nil {
			t.Fatal(err)
		}
		return repo
	})
}

func runRepositoryTests(t *testing.T, newRepo func(t *testing.T) TodoRepository) {
	t.Run("create gives an id and keeps the fields", func(t *testing.T) {
		repo := newRepo(t)
		now := time.Now().UTC()

		created := mustCreate(t, repo, "buy milk", domain.StatusPending)

		if created.ID == "" {
			t.Error("expected an id")
		}
		if created.Name != "buy milk" || created.Status != domain.StatusPending {
			t.Errorf("unexpected todo: %+v", created)
		}
		if created.CreatedAt.Before(now.Add(-time.Minute)) {
			t.Errorf("unexpected CreatedAt: %v", created.CreatedAt)
		}
	})

	t.Run("ids are different for each todo", func(t *testing.T) {
		repo := newRepo(t)
		first := mustCreate(t, repo, "a", domain.StatusPending)
		second := mustCreate(t, repo, "b", domain.StatusPending)

		if first.ID == second.ID {
			t.Errorf("both todos got id %q", first.ID)
		}
	})

	t.Run("get by id returns what was saved", func(t *testing.T) {
		repo := newRepo(t)
		created := mustCreate(t, repo, "buy milk", domain.StatusInProgress)

		got, err := repo.GetByID(created.ID)
		if err != nil {
			t.Fatal(err)
		}
		if got.Name != created.Name || got.Status != created.Status {
			t.Errorf("got %+v, want %+v", got, created)
		}
		if !got.CreatedAt.Equal(created.CreatedAt) || !got.UpdatedAt.Equal(created.UpdatedAt) {
			t.Errorf("times changed: got %+v, want %+v", got, created)
		}
	})

	t.Run("get by id with an unknown id is not found", func(t *testing.T) {
		repo := newRepo(t)

		for _, id := range []string{"99", "abc", ""} {
			_, err := repo.GetByID(id)
			if !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("id %q: got error %v, want ErrNotFound", id, err)
			}
		}
	})

	t.Run("list on an empty repository is empty, not nil", func(t *testing.T) {
		repo := newRepo(t)

		todos, err := repo.List(domain.ListFilter{})
		if err != nil {
			t.Fatal(err)
		}
		if todos == nil || len(todos) != 0 {
			t.Errorf("got %#v, want an empty non-nil slice", todos)
		}
	})

	t.Run("list is ordered by creation, even past id 9", func(t *testing.T) {
		repo := newRepo(t)
		for i := 0; i < 12; i++ {
			mustCreate(t, repo, "todo", domain.StatusPending)
		}

		todos, err := repo.List(domain.ListFilter{})
		if err != nil {
			t.Fatal(err)
		}
		if len(todos) != 12 {
			t.Fatalf("got %d todos, want 12", len(todos))
		}
		// ids are 1..12, so "2" must come before "10"
		if todos[1].ID != "2" || todos[9].ID != "10" || todos[11].ID != "12" {
			t.Errorf("wrong order: %s %s %s", todos[1].ID, todos[9].ID, todos[11].ID)
		}
	})

	t.Run("list filters", func(t *testing.T) {
		repo := newRepo(t)
		mustCreate(t, repo, "Buy Milk", domain.StatusPending)
		mustCreate(t, repo, "milk the cow", domain.StatusCompleted)
		mustCreate(t, repo, "100% done", domain.StatusPending)
		mustCreate(t, repo, "Pay rent", domain.StatusCompleted)

		completed := domain.StatusCompleted
		inProgress := domain.StatusInProgress

		tests := []struct {
			name   string
			filter domain.ListFilter
			want   []string
		}{
			{"no filter", domain.ListFilter{}, []string{"Buy Milk", "milk the cow", "100% done", "Pay rent"}},
			{"by status", domain.ListFilter{Status: &completed}, []string{"milk the cow", "Pay rent"}},
			{"status with no matches", domain.ListFilter{Status: &inProgress}, nil},
			{"search ignores case", domain.ListFilter{Search: "MILK"}, []string{"Buy Milk", "milk the cow"}},
			{"search and status", domain.ListFilter{Status: &completed, Search: "milk"}, []string{"milk the cow"}},
			{"percent sign is not a wildcard", domain.ListFilter{Search: "%"}, []string{"100% done"}},
			{"search with no matches", domain.ListFilter{Search: "zzz"}, nil},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				todos, err := repo.List(tt.filter)
				if err != nil {
					t.Fatal(err)
				}
				if len(todos) != len(tt.want) {
					t.Fatalf("got %d todos, want %d: %+v", len(todos), len(tt.want), todos)
				}
				for i, todo := range todos {
					if todo.Name != tt.want[i] {
						t.Errorf("position %d: got %q, want %q", i, todo.Name, tt.want[i])
					}
				}
			})
		}
	})

	t.Run("update changes only what is given", func(t *testing.T) {
		newName := "new name"
		completed := domain.StatusCompleted

		tests := []struct {
			name       string
			newName    *string
			newStatus  *domain.Status
			wantName   string
			wantStatus domain.Status
		}{
			{"only name", &newName, nil, "new name", domain.StatusPending},
			{"only status", nil, &completed, "old name", domain.StatusCompleted},
			{"both", &newName, &completed, "new name", domain.StatusCompleted},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				repo := newRepo(t)
				created := mustCreate(t, repo, "old name", domain.StatusPending)
				time.Sleep(5 * time.Millisecond) // so UpdatedAt is clearly later

				updated, err := repo.Update(created.ID, tt.newName, tt.newStatus)
				if err != nil {
					t.Fatal(err)
				}
				if updated.Name != tt.wantName || updated.Status != tt.wantStatus {
					t.Errorf("got %+v", updated)
				}

				saved, err := repo.GetByID(created.ID)
				if err != nil {
					t.Fatal(err)
				}
				if saved.Name != tt.wantName || saved.Status != tt.wantStatus {
					t.Errorf("saved todo is %+v", saved)
				}
				if !saved.CreatedAt.Equal(created.CreatedAt) {
					t.Error("CreatedAt must not change")
				}
				if !saved.UpdatedAt.After(created.UpdatedAt) {
					t.Error("UpdatedAt should move forward")
				}
			})
		}
	})

	t.Run("update with an unknown id is not found", func(t *testing.T) {
		repo := newRepo(t)
		name := "x"

		_, err := repo.Update("99", &name, nil)
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("got %v, want ErrNotFound", err)
		}
	})

	t.Run("delete removes the todo", func(t *testing.T) {
		repo := newRepo(t)
		created := mustCreate(t, repo, "buy milk", domain.StatusPending)

		if err := repo.Delete(created.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.GetByID(created.ID); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("after delete got %v, want ErrNotFound", err)
		}
		if err := repo.Delete(created.ID); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("second delete got %v, want ErrNotFound", err)
		}
	})

	t.Run("many requests at the same time", func(t *testing.T) {
		repo := newRepo(t)
		const count = 50

		var wg sync.WaitGroup
		for i := 0; i < count; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				now := time.Now().UTC()
				_, err := repo.Create(domain.Todo{Name: "todo", Status: domain.StatusPending, CreatedAt: now, UpdatedAt: now})
				if err != nil {
					t.Error(err)
				}
			}()
		}
		wg.Wait()

		todos, err := repo.List(domain.ListFilter{})
		if err != nil {
			t.Fatal(err)
		}
		if len(todos) != count {
			t.Errorf("got %d todos, want %d", len(todos), count)
		}
	})
}

func mustCreate(t *testing.T, repo TodoRepository, name string, status domain.Status) domain.Todo {
	t.Helper()

	now := time.Now().UTC()
	todo, err := repo.Create(domain.Todo{Name: name, Status: status, CreatedAt: now, UpdatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	return todo
}
