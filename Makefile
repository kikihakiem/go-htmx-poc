.PHONY: help install build run clean setup-db

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-15s %s\n", $$1, $$2}'

install: ## Install Go dependencies
	@echo "Installing Go dependencies..."
	go mod download
	go install github.com/a-h/templ/cmd/templ@latest

build: ## Build Templ templates
	@echo "Generating Templ templates..."
	~/go/bin/templ generate

run: build ## Build and run the server
	@echo "Starting server..."
	go run cmd/server/main.go

setup-db: ## Setup database (requires psql)
	@echo "Setting up database..."
	@echo "This will create a database named 'todo_app'"
	createdb todo_app || true
	psql -d todo_app -f db/schema.sql
	@echo "Database setup complete!"

clean: ## Clean generated files
	@echo "Cleaning generated files..."
	rm -f templates/*_templ.go
	@echo "Clean complete!"
