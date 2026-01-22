package main

import (
	"fmt"
	"log"
	"os"

	_ "github.com/joho/godotenv/autoload" // Автоматически загружает .env файл
)

func main() {
	fmt.Println("🚀 Task Manager API Starting...")

	// TODO: Шаг 1 - Загрузить конфигурацию
	// Создайте файл internal/config/config.go
	// Используйте viper или структуру для хранения конфигурации
	// cfg := config.Load()

	// TODO: Шаг 2 - Инициализировать logger
	// Создайте файл pkg/logger/logger.go
	// Используйте zap.Logger для structured logging
	// logger := logger.New(cfg.LogLevel)
	// logger.Info("Starting application")

	// TODO: Шаг 3 - Подключиться к базе данных
	// Создайте файл internal/infrastructure/database/postgres.go
	// Используйте GORM для подключения к PostgreSQL
	// db, err := database.NewPostgresConnection(cfg.DatabaseURL)
	// if err != nil {
	//     logger.Fatal("Failed to connect to database", zap.Error(err))
	// }
	// logger.Info("Database connected successfully")

	// TODO: Шаг 4 - Инициализировать репозитории (Infrastructure Layer)
	// userRepo := repository.NewPostgresUserRepository(db)
	// projectRepo := repository.NewPostgresProjectRepository(db)
	// taskRepo := repository.NewPostgresTaskRepository(db)

	// TODO: Шаг 5 - Инициализировать сервисы (Application Layer)
	// userService := service.NewUserService(userRepo, logger)
	// projectService := service.NewProjectService(projectRepo, logger)
	// taskService := service.NewTaskService(taskRepo, projectRepo, logger)

	// TODO: Шаг 6 - Инициализировать HTTP handlers (Presentation Layer)
	// userHandler := handler.NewUserHandler(userService, logger)
	// projectHandler := handler.NewProjectHandler(projectService, logger)
	// taskHandler := handler.NewTaskHandler(taskService, logger)

	// TODO: Шаг 7 - Создать HTTP router с middleware
	// router := chi.NewRouter()
	// router.Use(middleware.Logger)
	// router.Use(middleware.Recoverer)
	// router.Use(cors.Handler(...))

	// TODO: Шаг 8 - Зарегистрировать routes
	// router.Post("/api/v1/auth/register", userHandler.Register)
	// router.Post("/api/v1/auth/login", userHandler.Login)
	// ... остальные routes

	// TODO: Шаг 9 - Запустить HTTP server
	// port := cfg.Port
	// logger.Info("Server starting", zap.String("port", port))
	// if err := http.ListenAndServe(":"+port, router); err != nil {
	//     logger.Fatal("Server failed to start", zap.Error(err))
	// }

	// Пока просто выводим сообщение
	port := getEnvOrDefault("APP_PORT", "8080")
	fmt.Printf("✅ Server would start on port %s\n", port)
	fmt.Println("📝 TODO: Implement all the steps above!")
	fmt.Println("💡 Start with creating internal/config/config.go")
}

// getEnvOrDefault получает переменную окружения или возвращает дефолтное значение
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
