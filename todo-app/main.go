package main

import (
    "log"
    "net/http"

    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
)

func main() {
    repo := NewTodoRepository("todos.db")
    handler := NewTodoHandler(repo)

    r := chi.NewRouter()
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)

    // Serve static files
    fileServer := http.FileServer(http.Dir("./static"))
    r.Handle("/*", fileServer)

    // API routes
    r.Mount("/todos", handler.Routes())

    log.Println("Server running at http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}