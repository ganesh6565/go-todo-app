package main

import (
    "encoding/json"
    "net/http"
    "strconv"
    "strings"

    "github.com/go-chi/chi/v5"
)

type TodoHandler struct {
    repo *TodoRepository
}

func NewTodoHandler(repo *TodoRepository) *TodoHandler {
    return &TodoHandler{repo: repo}
}

func (h *TodoHandler) GetTodos(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    todos, err := h.repo.GetTodos()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(todos)
}

func (h *TodoHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
    var body struct {
        Title    string `json:"title"`
        Priority string `json:"priority"`
    }
    if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
        http.Error(w, "invalid request", http.StatusBadRequest)
        return
    }
    if strings.TrimSpace(body.Title) == "" {
        http.Error(w, "title required", http.StatusBadRequest)
        return
    }
    if err := h.repo.CreateTodo(body.Title, body.Priority); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusCreated)
}

func (h *TodoHandler) ToggleTodo(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return
    }

    if err := h.repo.ToggleTodo(id); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusOK)
}

func (h *TodoHandler) UpdateTitle(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return
    }

    var body struct{ Title string }
    if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
        http.Error(w, "invalid request", http.StatusBadRequest)
        return
    }
    if strings.TrimSpace(body.Title) == "" {
        http.Error(w, "title required", http.StatusBadRequest)
        return
    }

    if err := h.repo.UpdateTitle(id, body.Title); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusOK)
}

func (h *TodoHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
    idStr := chi.URLParam(r, "id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "invalid id", http.StatusBadRequest)
        return
    }

    if err := h.repo.DeleteTodo(id); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusOK)
}

func (h *TodoHandler) ClearCompleted(w http.ResponseWriter, r *http.Request) {
    if err := h.repo.ClearCompleted(); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusOK)
}

func (h *TodoHandler) Routes() chi.Router {
    r := chi.NewRouter()
    r.Get("/", h.GetTodos)
    r.Post("/", h.CreateTodo)
    r.Delete("/completed", h.ClearCompleted)
    r.Put("/{id}/toggle", h.ToggleTodo)
    r.Put("/{id}/text", h.UpdateTitle)
    r.Delete("/{id}", h.DeleteTodo)
    return r
}