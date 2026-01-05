package main

import (
	"log"
	"os"

	"github.com/francisco/demo-todo/internal/application/usecases"
	"github.com/francisco/demo-todo/internal/domain/todo"
	"github.com/francisco/demo-todo/internal/infrastructure/http"
	"github.com/francisco/demo-todo/internal/infrastructure/http/handlers"
	"github.com/francisco/demo-todo/internal/infrastructure/repository/memory"
	"github.com/francisco/demo-todo/internal/infrastructure/repository/mysql"
)

func main() {
	log.Println("Starting TODO REST API Service...")

	// Load configuration
	useMySQL := os.Getenv("USE_MYSQL") == "true"
	serverPort := getEnv("SERVER_PORT", "8080")

	// Initialize repository
	var repo todo.Repository

	if useMySQL {
		log.Println("Using MySQL repository")

		// Load MySQL configuration
		config := mysql.LoadConfigFromEnv()

		// Create database connection
		db, err := mysql.NewConnection(config)
		if err != nil {
			log.Fatalf("Failed to connect to database: %v", err)
		}
		defer db.Close()

		log.Println("Successfully connected to MySQL database")
		repo = mysql.NewTodoRepository(db)
	} else {
		log.Println("Using in-memory repository")
		repo = memory.NewTodoRepository()
	}

	// Initialize use cases with dependency injection
	createTodoUseCase := usecases.NewCreateTodoUseCase(repo)
	getTodosUseCase := usecases.NewGetTodosUseCase(repo)
	updateTodoUseCase := usecases.NewUpdateTodoUseCase(repo)
	completeTodoUseCase := usecases.NewCompleteTodoUseCase(repo)

	// Initialize HTTP handlers
	todoHandler := handlers.NewTodoHandler(
		createTodoUseCase,
		getTodosUseCase,
		updateTodoUseCase,
		completeTodoUseCase,
	)

	// Setup router and register routes
	router := http.NewRouter(todoHandler)
	router.RegisterRoutes()

	// Create and start HTTP server
	server := http.NewServer(router.Handler(), serverPort)

	log.Printf("Server listening on port %s", serverPort)
	log.Println("Available endpoints:")
	log.Println("  POST   /v1/todos")
	log.Println("  GET    /v1/todos?user_id={user_id}")
	log.Println("  PUT    /v1/todos/{id}")
	log.Println("  PATCH  /v1/todos/{id}/complete")
	log.Println("  GET    /health")

	if err := server.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
