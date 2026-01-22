package domain

import (
	"errors"
	"strings"
	"time"
)

// User представляет доменную модель пользователя в системе.
// В DDD это Entity - объект с уникальным идентификатором и жизненным циклом.
// ВАЖНО: Domain layer НЕ должен зависеть от деталей инфраструктуры (GORM, HTTP, etc.)
type User struct {
	ID           string    // UUID пользователя
	Email        string    // Email (уникальный, используется для login)
	Name         string    // Имя пользователя
	PasswordHash string    // Bcrypt хеш пароля (НИКОГДА не храним plaintext!)
	CreatedAt    time.Time // Дата создания
	UpdatedAt    time.Time // Дата последнего обновления
}

// Validate проверяет бизнес-правила для User entity.
// В Go принято возвращать error вместо использования исключений.
//
// TODO: Реализуйте валидацию:
// - Email не должен быть пустым
// - Email должен содержать "@"
// - Name не должен быть пустым
// - Name должен быть минимум 2 символа
func (u *User) Validate() error {
	// TODO: Implement validation
	// Пример:
	// if u.Email == "" {
	//     return errors.New("email is required")
	// }
	// if !strings.Contains(u.Email, "@") {
	//     return errors.New("invalid email format")
	// }
	// ... остальные проверки

	return errors.New("not implemented")
}

// ChangePassword изменяет пароль пользователя.
// Это бизнес-операция - часть поведения User entity.
//
// TODO: Реализуйте изменение пароля:
// - Проверьте что newPasswordHash не пустой
// - Обновите PasswordHash
// - Обновите UpdatedAt
func (u *User) ChangePassword(newPasswordHash string) error {
	// TODO: Implement password change
	return errors.New("not implemented")
}

// UpdateProfile обновляет профиль пользователя.
//
// TODO: Реализуйте обновление профиля:
// - Обновите Name и Email
// - Валидируйте новые данные
// - Обновите UpdatedAt
func (u *User) UpdateProfile(name, email string) error {
	// TODO: Implement profile update
	return errors.New("not implemented")
}

// --- Domain Errors ---
// Доменные ошибки определяются в domain layer и используются по всему приложению

var (
	// ErrUserNotFound возвращается когда пользователь не найден
	ErrUserNotFound = errors.New("user not found")

	// ErrEmailAlreadyExists возвращается при попытке создать пользователя с существующим email
	ErrEmailAlreadyExists = errors.New("email already exists")

	// ErrInvalidCredentials возвращается при неверном email или пароле
	ErrInvalidCredentials = errors.New("invalid email or password")

	// ErrUnauthorized возвращается когда пользователь не аутентифицирован
	ErrUnauthorized = errors.New("unauthorized")

	// ErrForbidden возвращается когда пользователь не имеет прав на ресурс
	ErrForbidden = errors.New("forbidden")
)
