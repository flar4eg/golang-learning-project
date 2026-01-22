package repository

import (
	"context"

	"github.com/flar4eg/golang-learning-project/stage-1-rest-api/internal/domain"
)

// UserRepository определяет контракт для работы с User entities в хранилище.
//
// Это Repository Pattern - абстрагирует логику доступа к данным от бизнес-логики.
//
// КЛЮЧЕВЫЕ ПРЕИМУЩЕСТВА:
// 1. Тестируемость - можем легко создать mock для unit тестов
// 2. Гибкость - можем заменить PostgreSQL на MongoDB без изменения бизнес-логики
// 3. Clean Architecture - domain layer не зависит от деталей инфраструктуры
//
// ВАЖНО:
// - Интерфейс определяется в DOMAIN layer
// - Реализация будет в INFRASTRUCTURE layer
// - Application layer использует только интерфейс
//
// Это принцип Dependency Inversion (из SOLID):
// Высокоуровневые модули (domain) не зависят от низкоуровневых (infrastructure)
type UserRepository interface {
	// Create сохраняет нового пользователя в БД.
	//
	// context.Context используется для:
	// - Cancellation (отмена операции)
	// - Deadlines (таймауты)
	// - Request-scoped values
	//
	// ВСЕГДА передавайте context как первый параметр в функциях с I/O операциями!
	//
	// TODO: Реализуйте в internal/infrastructure/repository/user_repository_impl.go
	Create(ctx context.Context, user *domain.User) error

	// GetByID находит пользователя по ID.
	//
	// Возвращает:
	// - *domain.User и nil error если найден
	// - nil и domain.ErrUserNotFound если не найден
	// - nil и другую ошибку при проблемах с БД
	//
	// TODO: Реализуйте в infrastructure layer
	GetByID(ctx context.Context, id string) (*domain.User, error)

	// GetByEmail находит пользователя по email (для login).
	//
	// TODO: Реализуйте в infrastructure layer
	GetByEmail(ctx context.Context, email string) (*domain.User, error)

	// Update обновляет существующего пользователя.
	//
	// TODO: Реализуйте в infrastructure layer
	Update(ctx context.Context, user *domain.User) error

	// Delete удаляет пользователя по ID.
	//
	// Возвращает:
	// - nil если успешно удален
	// - domain.ErrUserNotFound если не найден
	// - другую ошибку при проблемах с БД
	//
	// TODO: Реализуйте в infrastructure layer
	Delete(ctx context.Context, id string) error

	// List возвращает список пользователей с пагинацией.
	//
	// Параметры:
	// - limit: максимальное количество записей
	// - offset: смещение (для пагинации)
	//
	// Пример: limit=20, offset=40 вернет записи с 41 по 60
	//
	// TODO: Реализуйте в infrastructure layer
	List(ctx context.Context, limit, offset int) ([]*domain.User, error)
}

// Примеры использования (в application layer):
//
// // Создание пользователя
// user := &domain.User{
//     ID:           uuid.New().String(),
//     Email:        "test@example.com",
//     Name:         "Test User",
//     PasswordHash: hashedPassword,
//     CreatedAt:    time.Now(),
//     UpdatedAt:    time.Now(),
// }
// err := userRepo.Create(ctx, user)
//
// // Поиск по ID
// user, err := userRepo.GetByID(ctx, "user-id-123")
// if errors.Is(err, domain.ErrUserNotFound) {
//     // Пользователь не найден
// }
//
// // Поиск по email (для login)
// user, err := userRepo.GetByEmail(ctx, "test@example.com")
