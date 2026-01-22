package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config содержит всю конфигурацию приложения.
// Значения загружаются из environment variables.
type Config struct {
	// Application settings
	AppName string
	AppEnv  string // development, production
	Port    string

	// Database settings
	DatabaseURL string // Полный connection string для PostgreSQL

	// JWT settings
	JWTSecret          string
	JWTExpirationHours int

	// Logging
	LogLevel string // debug, info, warn, error

	// External APIs (optional)
	OpenWeatherAPIKey string
	TelegramBotToken  string
}

// Load загружает конфигурацию из environment variables.
//
// TODO: Реализуйте загрузку конфигурации:
// 1. Читайте переменные окружения через os.Getenv()
// 2. Используйте дефолтные значения если переменная не установлена
// 3. Валидируйте обязательные параметры
// 4. Постройте DatabaseURL из отдельных компонентов
//
// Пример реализации:
//
//	func Load() (*Config, error) {
//	    cfg := &Config{
//	        AppName:  getEnv("APP_NAME", "task-manager"),
//	        AppEnv:   getEnv("APP_ENV", "development"),
//	        Port:     getEnv("APP_PORT", "8080"),
//	        LogLevel: getEnv("LOG_LEVEL", "debug"),
//	    }
//
//	    // Построить DatabaseURL
//	    dbHost := getEnv("DB_HOST", "localhost")
//	    dbPort := getEnv("DB_PORT", "5432")
//	    dbUser := getEnv("DB_USER", "taskmanager")
//	    dbPassword := getEnv("DB_PASSWORD", "taskmanager_password")
//	    dbName := getEnv("DB_NAME", "taskmanager_db")
//	    dbSSLMode := getEnv("DB_SSLMODE", "disable")
//
//	    cfg.DatabaseURL = fmt.Sprintf(
//	        "host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
//	        dbHost, dbPort, dbUser, dbPassword, dbName, dbSSLMode,
//	    )
//
//	    // JWT settings
//	    cfg.JWTSecret = getEnv("JWT_SECRET", "change-me-in-production")
//	    if cfg.AppEnv == "production" && cfg.JWTSecret == "change-me-in-production" {
//	        return nil, errors.New("JWT_SECRET must be set in production")
//	    }
//
//	    expirationHours, err := strconv.Atoi(getEnv("JWT_EXPIRATION_HOURS", "24"))
//	    if err != nil {
//	        return nil, fmt.Errorf("invalid JWT_EXPIRATION_HOURS: %w", err)
//	    }
//	    cfg.JWTExpirationHours = expirationHours
//
//	    // Optional external APIs
//	    cfg.OpenWeatherAPIKey = getEnv("OPENWEATHER_API_KEY", "")
//	    cfg.TelegramBotToken = getEnv("TELEGRAM_BOT_TOKEN", "")
//
//	    return cfg, nil
//	}
func Load() (*Config, error) {
	// TODO: Implement config loading
	return nil, fmt.Errorf("not implemented")
}

// getEnv получает переменную окружения или возвращает дефолтное значение.
// Вспомогательная функция для удобства.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt получает переменную окружения как int или возвращает дефолтное значение.
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

// Validate проверяет что конфигурация валидна.
//
// TODO: Добавьте валидацию:
// - Port должен быть числом от 1 до 65535
// - DatabaseURL не должен быть пустым
// - JWTSecret не должен быть пустым в production
// - LogLevel должен быть одним из: debug, info, warn, error
func (c *Config) Validate() error {
	// TODO: Implement validation
	return fmt.Errorf("not implemented")
}
