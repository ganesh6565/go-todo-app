package main

import (
    "database/sql"
    "log"
    _ "modernc.org/sqlite"
)

type Todo struct {
    ID        int    `json:"id"`
    Title     string `json:"title"`
    Completed bool   `json:"completed"`
    Priority  string `json:"priority"`
}

type TodoRepository struct {
    db *sql.DB
}

func NewTodoRepository(dataSourceName string) *TodoRepository {
    db, err := sql.Open("sqlite", dataSourceName)
    if err != nil {
        log.Fatal(err)
    }

    _, err = db.Exec(`CREATE TABLE IF NOT EXISTS todos (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        title TEXT NOT NULL,
        completed BOOLEAN DEFAULT FALSE
    )`)
    if err != nil {
        log.Fatal(err)
    }

    // Safely add the priority column if it doesn't exist (ignore error if it does)
    _, _ = db.Exec("ALTER TABLE todos ADD COLUMN priority TEXT DEFAULT 'medium'")

    return &TodoRepository{db: db}
}

func (r *TodoRepository) GetTodos() ([]Todo, error) {
    rows, err := r.db.Query("SELECT id, title, completed, COALESCE(priority, 'medium') FROM todos ORDER BY id DESC")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var todos []Todo
    for rows.Next() {
        var t Todo
        rows.Scan(&t.ID, &t.Title, &t.Completed, &t.Priority)
        todos = append(todos, t)
    }
    return todos, nil
}

func (r *TodoRepository) CreateTodo(title string, priority string) error {
    if priority == "" {
        priority = "medium"
    }
    _, err := r.db.Exec("INSERT INTO todos (title, priority) VALUES (?, ?)", title, priority)
    return err
}

func (r *TodoRepository) ToggleTodo(id int) error {
    _, err := r.db.Exec("UPDATE todos SET completed = 1 - completed WHERE id = ?", id)
    return err
}

func (r *TodoRepository) UpdateTitle(id int, title string) error {
    _, err := r.db.Exec("UPDATE todos SET title = ? WHERE id = ?", title, id)
    return err
}

func (r *TodoRepository) DeleteTodo(id int) error {
    _, err := r.db.Exec("DELETE FROM todos WHERE id = ?", id)
    return err
}

func (r *TodoRepository) ClearCompleted() error {
    _, err := r.db.Exec("DELETE FROM todos WHERE completed = 1")
    return err
}