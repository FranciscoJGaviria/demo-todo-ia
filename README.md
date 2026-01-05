# TODO REST API Service

A RESTful API service for managing TODOs, built with Go following Domain-Driven Design (DDD), SOLID, KISS, DRY, and POO principles.

## Features

- ✅ **DDD Architecture**: Clean separation of domain, application, and infrastructure layers
- ✅ **SOLID Principles**: Well-designed, maintainable codebase
- ✅ **Dual Repository Support**: In-memory (development) and MySQL (production)
- ✅ **RESTful API**: Standard HTTP endpoints with proper status codes
- ✅ **Docker Compose**: MySQL database containerization
- ✅ **Comprehensive Testing**: >90% coverage in domain and application layers
- ✅ **Environment Configuration**: Secrets via environment variables
- ✅ **Graceful Shutdown**: Proper resource cleanup

## Quick Start

### Using In-Memory Repository

```bash
# Install dependencies
go mod download

# Run the application
go run cmd/api/main.go
```

The server will start on `http://localhost:8080` using an in-memory repository.

### Using MySQL Repository

```bash
# Start MySQL database
docker-compose up -d

# Run with MySQL
USE_MYSQL=true go run cmd/api/main.go
```

## API Endpoints

All endpoints are prefixed with `/v1/todos`:

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/v1/todos` | Create a new TODO |
| `GET` | `/v1/todos?user_id={user_id}` | Get all TODOs for a user |
| `PUT` | `/v1/todos/{id}` | Update a TODO |
| `PATCH` | `/v1/todos/{id}/complete` | Mark a TODO as complete |
| `GET` | `/health` | Health check |

### Examples

**Create a TODO:**
```bash
curl -X POST http://localhost:8080/v1/todos \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user-123",
    "title": "Buy groceries",
    "description": "Milk, eggs, and bread"
  }'
```

**Get TODOs by User:**
```bash
curl -X GET "http://localhost:8080/v1/todos?user_id=user-123"
```

**Update a TODO:**
```bash
curl -X PUT http://localhost:8080/v1/todos/{todo-id} \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Buy groceries and fruits",
    "status": "in_progress"
  }'
```

**Complete a TODO:**
```bash
curl -X PATCH http://localhost:8080/v1/todos/{todo-id}/complete
```

## Project Structure

```
demo-todo/
├── cmd/
│   └── api/
│       └── main.go                      # Application entry point
├── internal/
│   ├── domain/                          # Domain layer
│   │   ├── todo/                        # TODO aggregate
│   │   │   ├── todo.go                  # Aggregate root
│   │   │   ├── value_objects.go         # Value objects
│   │   │   └── repository.go            # Repository interface
│   │   └── user/
│   │       └── value_objects.go         # UserID value object
│   ├── application/                     # Application layer
│   │   ├── dto/                         # Data transfer objects
│   │   └── usecases/                    # Use cases
│   │       ├── create_todo.go
│   │       ├── get_todos.go
│   │       ├── update_todo.go
│   │       └── complete_todo.go
│   └── infrastructure/                  # Infrastructure layer
│       ├── repository/
│       │   ├── memory/                  # In-memory implementation
│       │   └── mysql/                   # MySQL implementation
│       └── http/
│           ├── handlers/                # HTTP handlers
│           ├── router.go                # Route registration
│           └── server.go                # HTTP server
├── docker-compose.yml                   # MySQL setup
├── .env.example                         # Environment template
└── go.mod
```

## Configuration

Copy `.env.example` to `.env` and configure:

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=root
DB_NAME=todo_db

# Server Configuration
SERVER_PORT=8080

# Repository Selection
USE_MYSQL=true  # false for in-memory
```

## Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test ./... -cover

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Test Coverage

- Domain layer: **93.8%**
- Application DTOs: **90.9%**
- Application use cases: **80.6%**
- User domain: **100%**
- Memory repository: **100%**

## Architecture

### Domain Layer
- **Value Objects**: `TodoID`, `UserID`, `Title`, `Description`, `Status`
- **Aggregate Root**: `Todo` with business logic
- **Repository Interface**: Defines persistence contracts

### Application Layer
- **Use Cases**: Business operations (Create, Get, Update, Complete)
- **DTOs**: Request/response objects for HTTP communication

### Infrastructure Layer
- **Repositories**: In-memory and MySQL implementations
- **HTTP Handlers**: REST API endpoints
- **Server**: HTTP server with graceful shutdown

### CMD Layer
- **Dependency Injection**: Manual DI following SOLID principles
- **Bootstrap**: Application initialization

## Business Rules

1. Title cannot be empty and max 200 characters
2. Description max 2000 characters
3. Cannot change status from completed to any other status
4. Cannot complete an already completed TODO
5. Every TODO must belong to a user

## Development

### Prerequisites
- Go 1.21+
- Docker & Docker Compose (for MySQL)

### Running Locally
```bash
# Install dependencies
go mod download

# Run tests
go test ./...

# Start the server
go run cmd/api/main.go
```

### With MySQL
```bash
# Start database
docker-compose up -d

# Run migrations (automatic on first start)
# Migrations are in internal/infrastructure/persistence/migrations/

# Run application
USE_MYSQL=true go run cmd/api/main.go
```

## License

This project is for demonstration purposes.
