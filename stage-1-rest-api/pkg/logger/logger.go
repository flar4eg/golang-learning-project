package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// New создает новый zap.Logger с заданным уровнем логирования.
//
// Параметры:
// - level: "debug", "info", "warn", "error"
//
// TODO: Реализуйте создание logger:
// 1. Парсите level string в zapcore.Level
// 2. Создайте конфигурацию для development или production
// 3. Верните настроенный logger
//
// Пример реализации:
//
//	func New(level string) (*zap.Logger, error) {
//	    // Парсим level
//	    var zapLevel zapcore.Level
//	    if err := zapLevel.UnmarshalText([]byte(level)); err != nil {
//	        zapLevel = zapcore.InfoLevel // дефолтный level
//	    }
//
//	    // Development конфигурация (читаемые логи)
//	    config := zap.NewDevelopmentConfig()
//	    config.Level = zap.NewAtomicLevelAt(zapLevel)
//	    config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder // Цветные уровни
//
//	    // Или Production конфигурация (JSON логи)
//	    // config := zap.NewProductionConfig()
//	    // config.Level = zap.NewAtomicLevelAt(zapLevel)
//
//	    logger, err := config.Build()
//	    if err != nil {
//	        return nil, err
//	    }
//
//	    return logger, nil
//	}
func New(level string) (*zap.Logger, error) {
	// TODO: Implement logger creation
	// Временный fallback - создаем простой logger
	return zap.NewDevelopment()
}

// Примеры использования:
//
// logger, _ := logger.New("debug")
// defer logger.Sync()
//
// logger.Info("Server starting", zap.String("port", "8080"))
// logger.Error("Failed to connect", zap.Error(err))
// logger.Debug("Request received", zap.String("method", "GET"), zap.String("path", "/api/users"))
//
// // Structured logging - ВСЕГДА используйте zap.Field вместо fmt.Sprintf!
// // ❌ НЕ ДЕЛАЙТЕ ТАК:
// // logger.Info(fmt.Sprintf("User %s logged in", userID))
//
// // ✅ ДЕЛАЙТЕ ТАК:
// // logger.Info("User logged in", zap.String("user_id", userID))
