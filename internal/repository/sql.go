package repository

import (
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"todo-basic/internal/domain"
)

type SQLRepository struct {
	db *sql.DB
}

func NewSQLRepository(db *sql.DB) (*SQLRepository, error) {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS todos (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			name       TEXT NOT NULL,
			status     TEXT NOT NULL,
			created_at DATETIME NOT NULL,
			updated_at DATETIME NOT NULL
		)`)
	if err != nil {
		return nil, err
	}
	return &SQLRepository{db: db}, nil
}

func (r *SQLRepository) Create(todo domain.Todo) (domain.Todo, error) {
	res, err := r.db.Exec(
		"INSERT INTO todos (name, status, created_at, updated_at) VALUES (?, ?, ?, ?)",
		todo.Name, todo.Status, todo.CreatedAt, todo.UpdatedAt,
	)
	if err != nil {
		return domain.Todo{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return domain.Todo{}, err
	}
	todo.ID = strconv.FormatInt(id, 10)
	return todo, nil
}

func (r *SQLRepository) GetByID(id string) (domain.Todo, error) {
	var todo domain.Todo
	err := r.db.QueryRow(
		"SELECT id, name, status, created_at, updated_at FROM todos WHERE id = ?",
		id,
	).Scan(&todo.ID, &todo.Name, &todo.Status, &todo.CreatedAt, &todo.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.Todo{}, domain.ErrNotFound
	}
	return todo, err
}

func (r *SQLRepository) List(filter domain.ListFilter) ([]domain.Todo, error) {
	query := "SELECT id, name, status, created_at, updated_at FROM todos"
	var conditions []string
	var args []any

	if filter.Status != nil {
		conditions = append(conditions, "status = ?")
		args = append(args, *filter.Status)
	}
	if filter.Search != "" {
		conditions = append(conditions, "name LIKE ?")
		args = append(args, "%"+strings.ToLower(filter.Search)+"%")
	}

	if filter.Cursor > 0 {
		conditions = append(conditions, "id > ?")
		args = append(args, filter.Cursor)
	}

	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}
	query += " ORDER BY id"

	if filter.Limit > 0 {
		query += " LIMIT ? OFFSET ?"
		args = append(args, filter.Limit, filter.Offset)
	}

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := []domain.Todo{}
	for rows.Next() {
		var todo domain.Todo
		err := rows.Scan(&todo.ID, &todo.Name, &todo.Status, &todo.CreatedAt, &todo.UpdatedAt)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	return todos, rows.Err()
}

func (r *SQLRepository) Update(id string, name *string, status *domain.Status) (domain.Todo, error) {
	todo, err := r.GetByID(id)
	if err != nil {
		return domain.Todo{}, err
	}

	if name != nil {
		todo.Name = *name
	}
	if status != nil {
		todo.Status = *status
	}
	todo.UpdatedAt = time.Now().UTC()

	_, err = r.db.Exec(
		"UPDATE todos SET name = ?, status = ?, updated_at = ? WHERE id = ?",
		todo.Name, todo.Status, todo.UpdatedAt, id,
	)
	if err != nil {
		return domain.Todo{}, err
	}

	return todo, nil
}

func (r *SQLRepository) Delete(id string) error {
	res, err := r.db.Exec("DELETE FROM todos WHERE id = ?", id)
	if err != nil {
		return err
	}

	deleted, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if deleted == 0 {
		return domain.ErrNotFound
	}
	return nil
}
