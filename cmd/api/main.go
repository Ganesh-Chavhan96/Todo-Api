package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "modernc.org/sqlite"

	"todo-basic/internal/repository"
	"todo-basic/internal/service"
	"todo-basic/internal/transport"
)

func main() {
	db, err := sql.Open("sqlite", "todo.db")
	if err != nil {
		log.Fatal(err)
	}

	db.SetMaxOpenConns(1) // SQLite does not support multiple Write, so using a single connection

	// todoRepo := repository.NewMemoryRepository()
	todoRepo, err := repository.NewSQLRepository(db)
	if err != nil {
		log.Fatal(err)
	}

	todoService := service.NewTodoService(todoRepo)
	todoHandler := transport.NewHandler(todoService)

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Printf("Todo API listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
