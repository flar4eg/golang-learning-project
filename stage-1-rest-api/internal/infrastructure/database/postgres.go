package database

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// NewPostgresConnection создает подключение к PostgreSQL через GORM.
//
// Параметры:
//   - dsn: Data Source Name (connection string)
//     Пример: "host=localhost port=5432 user=user password=pass dbname=db sslmode=disable"
//
// TODO: Реализуйте подключение к PostgreSQL:
// 1. Откройте соединение через gorm.Open()
// 2. Настройте connection pool (SetMaxIdleConns, SetMaxOpenConns, SetConnMaxLifetime)
// 3. Проверьте подключение через db.DB().Ping()
// 4. Настройте GORM logger (для development показывать SQL запросы)
//
// Пример реализации:
//
//	func NewPostgresConnection(dsn string) (*gorm.DB, error) {
//	    // Настройка GORM
//	    config := &gorm.Config{
//	        Logger: logger.Default.LogMode(logger.Info), // Показывать SQL в development
//	        NowFunc: func() time.Time {
//	            return time.Now().UTC()
//	        },
//	    }
//
//	    // Подключение
//	    db, err := gorm.Open(postgres.Open(dsn), config)
//	    if err != nil {
//	        return nil, fmt.Errorf("failed to connect to database: %w", err)
//	    }
//
//	    // Получаем *sql.DB для настройки connection pool
//	    sqlDB, err := db.DB()
//	    if err != nil {
//	        return nil, fmt.Errorf("failed to get database instance: %w", err)
//	    }
//
//	    // Настройка connection pool
//	    sqlDB.SetMaxIdleConns(10)           // Максимум idle connections
//	    sqlDB.SetMaxOpenConns(100)          // Максимум open connections
//	    sqlDB.SetConnMaxLifetime(time.Hour) // Максимальное время жизни соединения
//
//	    // Проверка подключения
//	    if err := sqlDB.Ping(); err != nil {
//	        return nil, fmt.Errorf("failed to ping database: %w", err)
//	    }
//
//	    return db, nil
//	}
func NewPostgresConnection(dsn string) (*gorm.DB, error) {
	// TODO: Implement database connection
	return nil, fmt.Errorf("not implemented")
}

// AutoMigrate выполняет автоматическую миграцию моделей.
// Используется для быстрого прототипирования.
//
// ВНИМАНИЕ: В production используйте golang-migrate вместо AutoMigrate!
//
// TODO: Реализуйте автомиграцию:
// Пример:
//
//	func AutoMigrate(db *gorm.DB) error {
//	    return db.AutoMigrate(
//	        &models.User{},
//	        &models.Project{},
//	        &models.Task{},
//	        &models.Tag{},
//	    )
//	}
func AutoMigrate(db *gorm.DB) error {
	// TODO: Implement auto migration
	return fmt.Errorf("not implemented")
}

// Close закрывает соединение с БД.
//
// TODO: Реализуйте закрытие соединения:
//
//	func Close(db *gorm.DB) error {
//	    sqlDB, err := db.DB()
//	    if err != nil {
//	        return err
//	    }
//	    return sqlDB.Close()
//	}
func Close(db *gorm.DB) error {
	// TODO: Implement connection closing
	return fmt.Errorf("not implemented")
}

// Примеры использования:
//
// // В main.go:
// db, err := database.NewPostgresConnection(config.DatabaseURL)
// if err != nil {
//     log.Fatal(err)
// }
// defer database.Close(db)
//
// // Автомиграция (только для development!)
// if config.AppEnv == "development" {
//     if err := database.AutoMigrate(db); err != nil {
//         log.Fatal(err)
//     }
// }
