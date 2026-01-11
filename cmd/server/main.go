package main

import (
	"log"
	"net/http"
	"os"

	"github.com/resal/go-htmx-todo/internal/database"
	"github.com/resal/go-htmx-todo/internal/handlers"
	"github.com/resal/go-htmx-todo/internal/repository"
)

func main() {
	// Database configuration
	dbConfig := database.NewConfig()

	// Connect to database
	db, err := database.Connect(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize repository and handlers
	todoRepo := repository.NewTodoRepository(db)
	todoHandler := handlers.NewTodoHandler(todoRepo)

	// Setup routes
	mux := http.NewServeMux()

	// Static files
	fs := http.FileServer(http.Dir("static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	// Page routes
	mux.HandleFunc("/", todoHandler.Index)

	// API routes
	mux.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			todoHandler.Create(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	mux.HandleFunc("/todos/", func(w http.ResponseWriter, r *http.Request) {
		// Check if it's a toggle request
		if r.Method == http.MethodPatch && len(r.URL.Path) > 7 {
			if r.URL.Path[len(r.URL.Path)-7:] == "/toggle" {
				todoHandler.Toggle(w, r)
				return
			}
		}

		// Otherwise it's a delete request
		if r.Method == http.MethodDelete {
			todoHandler.Delete(w, r)
			return
		}

		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
