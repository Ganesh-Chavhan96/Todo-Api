package repository

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"todo-basic/internal/domain"
)

type SQLRepository struct {
	db *sql.DB
}

// var _ TodoRepository = (*SQLRepository)(nil)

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
		`INSERT INTO todos (name, status, created_at, updated_at) VALUES (?, ?, ?, ?)`,
		todo.Name, todo.Status, todo.CreatedAt, todo.UpdatedAt,
	)
	if err != nil {
		return domain.Todo{}, err
	}

	// the database chose the id, so read it back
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
		`SELECT id, name, status, created_at, updated_at FROM todos WHERE id = ?`, id,
	).Scan(&todo.ID, &todo.Name, &todo.Status, &todo.CreatedAt, &todo.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.Todo{}, domain.ErrNotFound
	}
	return todo, err
}

// List applies the filters in SQL. "? IS NULL" makes the status filter optional,
// and instr(...) > 0 means "the name contains the search text".
func (r *SQLRepository) List(filter domain.ListFilter) ([]domain.Todo, error) {
	rows, err := r.db.Query(`
		SELECT id, name, status, created_at, updated_at
		FROM todos
		WHERE (? IS NULL OR status = ?)
		  AND instr(lower(name), lower(?)) > 0
		ORDER BY id`,
		filter.Status, filter.Status, filter.Search,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close() // gives the connection back when we are done

	todos := []domain.Todo{}
	for rows.Next() {
		var todo domain.Todo
		err := rows.Scan(&todo.ID, &todo.Name, &todo.Status, &todo.CreatedAt, &todo.UpdatedAt)
		if err != nil {
			return nil, err
		}
		todos = append(todos, todo)
	}

	// rows.Next() also stops on an error, so check for one here
	return todos, rows.Err()
}

func (r *SQLRepository) Update(id string, name *string, status *domain.Status) (domain.Todo, error) {
	var todo domain.Todo
	err := r.db.QueryRow(`
		UPDATE todos
		SET name = COALESCE(?, name), status = COALESCE(?, status), updated_at = ?
		WHERE id = ?
		RETURNING id, name, status, created_at, updated_at`,
		name, status, time.Now().UTC(), id,
	).Scan(&todo.ID, &todo.Name, &todo.Status, &todo.CreatedAt, &todo.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.Todo{}, domain.ErrNotFound
	}
	return todo, err
}

func (r *SQLRepository) Delete(id string) error {
	res, err := r.db.Exec(`DELETE FROM todos WHERE id = ?`, id)
	if err != nil {
		return err
	}

	// 0 rows deleted means there was no todo with that id
	deleted, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if deleted == 0 {
		return domain.ErrNotFound
	}
	return nil
}
