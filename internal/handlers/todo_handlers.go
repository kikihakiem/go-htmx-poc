package handlers

import (
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/resal/go-htmx-todo/internal/repository"
	"github.com/resal/go-htmx-todo/templates"
)

// TodoHandler handles todo-related HTTP requests
type TodoHandler struct {
	repo repository.TodoRepository
}

// NewTodoHandler creates a new todo handler
func NewTodoHandler(repo repository.TodoRepository) *TodoHandler {
	return &TodoHandler{repo: repo}
}

// Index renders the main page with all todos
func (h *TodoHandler) Index(w http.ResponseWriter, r *http.Request) {
	todos, err := h.repo.GetAll()
	if err != nil {
		log.Printf("Error getting todos: %v", err)
		http.Error(w, "Error loading todos", http.StatusInternalServerError)
		return
	}

	component := templates.Index(todos)
	component.Render(r.Context(), w)
}

// Create creates a new todo
func (h *TodoHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	if title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	todo, err := h.repo.Create(title)
	if err != nil {
		log.Printf("Error creating todo: %v", err)
		http.Error(w, "Error creating todo", http.StatusInternalServerError)
		return
	}

	component := templates.TodoItem(*todo)
	component.Render(r.Context(), w)
}

// Toggle toggles the completed status of a todo
func (h *TodoHandler) Toggle(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/todos/", "/toggle")
	if err != nil {
		http.Error(w, "Invalid todo ID", http.StatusBadRequest)
		return
	}

	if err := h.repo.ToggleComplete(id); err != nil {
		log.Printf("Error toggling todo: %v", err)
		http.Error(w, "Error toggling todo", http.StatusInternalServerError)
		return
	}

	// Get the updated todo and return it
	todo, err := h.repo.GetByID(id)
	if err != nil {
		log.Printf("Error getting todo: %v", err)
		http.Error(w, "Error loading todo", http.StatusInternalServerError)
		return
	}

	component := templates.TodoItem(*todo)
	component.Render(r.Context(), w)
}

// Delete deletes a todo
func (h *TodoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := extractID(r.URL.Path, "/todos/", "")
	if err != nil {
		http.Error(w, "Invalid todo ID", http.StatusBadRequest)
		return
	}

	if err := h.repo.Delete(id); err != nil {
		log.Printf("Error deleting todo: %v", err)
		http.Error(w, "Error deleting todo", http.StatusInternalServerError)
		return
	}

	// Return empty response - HTMX will swap with nothing (remove the element)
	w.WriteHeader(http.StatusOK)
}

// extractID extracts the ID from a URL path
func extractID(path, prefix, suffix string) (int, error) {
	// Remove prefix
	path = strings.TrimPrefix(path, prefix)
	// Remove suffix if present
	if suffix != "" {
		path = strings.TrimSuffix(path, suffix)
	}
	// Parse the ID
	return strconv.Atoi(path)
}
