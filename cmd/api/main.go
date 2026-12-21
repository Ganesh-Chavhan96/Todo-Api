package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "modernc.org/sqlite"

	"todo-basic/internal/repository"
	"todo-basic/internal/service"
	"todo-basic/internal/transport"
)

func main() {
	db, err := sql.Open("sqlite", "todo.db")
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	// SQLite allows one writer at a time, so use a single connection
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		log.Fatalf("connect to database: %v", err)
	}

	// todoRepo := repository.NewMemoryRepository()
	todoRepo, err := repository.NewSQLRepository(db)
	if err != nil {
		log.Fatalf("set up database: %v", err)
	}
	todoService := service.NewTodoService(todoRepo)
	todoHandler := transport.NewHandler(todoService)

	mux := http.NewServeMux()
	todoHandler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errs := make(chan error, 1)

	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, os.Interrupt, syscall.SIGTERM)
		errs <- fmt.Errorf("%s", <-c)
	}()

	go func() {
		log.Printf("Todo API listening on %s", srv.Addr)
		errs <- srv.ListenAndServe()
	}()

	log.Println("stopping:", <-errs)

	// stop accepting new requests and let running ones finish
	srv.Shutdown(context.Background())
	log.Println("server stopped")
}
