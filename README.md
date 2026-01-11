# Go + Templ + HTMX Todo App

A learning-focused proof of concept todo application built with **Go**, **Templ**, **HTMX**, and **Tailwind CSS**, backed by **PostgreSQL**.

## Tech Stack

- **Backend**: Go (standard library HTTP server)
- **Templates**: [Templ](https://templ.guide/) - Type-safe Go templating
- **Frontend Interactivity**: [HTMX](https://htmx.org/) - Dynamic HTML without writing JavaScript
- **Styling**: [Tailwind CSS](https://tailwindcss.com/) via CDN
- **Database**: PostgreSQL

## Features

- ✅ Create todos
- ✅ View all todos
- ✅ Toggle todo completion
- ✅ Delete todos
- ✅ Persistent storage in PostgreSQL
- ✅ No page reloads (HTMX powered)
- ✅ Clean, modern UI with Tailwind CSS

## Prerequisites

- Go 1.21 or higher
- PostgreSQL (running locally)
- Make (optional, for convenience commands)

## Project Structure

```
go-htmx-poc/
├── cmd/server/          # Application entry point
│   └── main.go
├── internal/
│   ├── database/        # Database connection
│   ├── handlers/        # HTTP handlers
│   ├── models/          # Data models
│   └── repository/      # Database operations
├── templates/           # Templ templates
│   ├── layout.templ
│   ├── index.templ
│   ├── todo_form.templ
│   └── todo_item.templ
├── db/                  # Database schema
│   └── schema.sql
└── Makefile            # Build automation
```

## Setup & Installation

### 1. Install Dependencies

```bash
make install
```

This installs:
- Go module dependencies
- Templ CLI tool

### 2. Setup Database

Create the PostgreSQL database and tables:

```bash
make setup-db
```

Or manually:

```bash
createdb todo_app
psql -d todo_app -f db/schema.sql
```

### 3. Configure Database (Optional)

By default, the app connects to PostgreSQL with:
- Host: `localhost`
- Port: `5432`
- User: `postgres`
- Password: `postgres`
- Database: `todo_app`

To override, set environment variables:

```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=your_password
export DB_NAME=todo_app
```

## Running the Application

### Quick Start

```bash
make run
```

This will:
1. Generate Templ templates
2. Start the server on `http://localhost:8080`

### Manual Run

```bash
# Generate templates
~/go/bin/templ generate

# Run the server
go run cmd/server/main.go
```

### Custom Port

```bash
PORT=3000 go run cmd/server/main.go
```

## Usage

1. Open your browser to `http://localhost:8080`
2. Type a todo in the input field and click "Add Todo"
3. Click the checkbox to toggle completion
4. Click "Delete" to remove a todo

**All actions happen without page reloads thanks to HTMX!**

## Development

### Clean Generated Files

```bash
make clean
```

### Build Binary

```bash
go build -o bin/server ./cmd/server
./bin/server
```

## How It Works

### HTMX Integration

The app uses HTMX attributes for dynamic behavior:

- **Create**: `hx-post="/todos"` - Submits form and prepends new todo
- **Toggle**: `hx-patch="/todos/{id}/toggle"` - Updates checkbox state
- **Delete**: `hx-delete="/todos/{id}"` - Removes todo from DOM

### Templ Templates

Templ provides type-safe HTML templating in Go. Templates are compiled to Go code at build time, ensuring type safety and excellent performance.

### Tailwind CSS

Using Tailwind via CDN for simplicity. All styling uses Tailwind utility classes - no custom CSS needed!

## Learning Resources

- **Go**: https://go.dev/doc/tutorial/
- **Templ**: https://templ.guide/
- **HTMX**: https://htmx.org/docs/
- **Tailwind CSS**: https://tailwindcss.com/docs

## License

MIT
