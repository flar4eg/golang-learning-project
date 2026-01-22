# 🚀 Getting Started - Stage 1

Добро пожаловать в Stage 1! Этот документ поможет вам начать разработку.

---

## 📋 Что уже создано

Starter kit включает:

### ✅ Инфраструктура
- `docker-compose.yml` - PostgreSQL контейнер
- `.env.example` - пример переменных окружения
- `Makefile` - команды для разработки
- `go.mod` - зависимости проекта

### ✅ Структура проекта
```
stage-1-rest-api/
├── cmd/api/main.go              - Entry point с TODO
├── internal/
│   ├── domain/                   - Domain layer
│   │   ├── user.go              - User entity (с TODO)
│   │   └── repository/          - Repository interfaces
│   ├── application/              - Application layer (пусто)
│   ├── infrastructure/           - Infrastructure layer
│   │   └── database/postgres.go - DB connection (с TODO)
│   ├── presentation/             - Presentation layer (пусто)
│   └── config/config.go         - Configuration (с TODO)
└── pkg/logger/logger.go         - Logger wrapper (базовая реализация)
```

### ⚠️ Что нужно реализовать

Файлы с `TODO` комментариями:
- `cmd/api/main.go` - основной файл приложения
- `internal/config/config.go` - загрузка конфигурации
- `internal/infrastructure/database/postgres.go` - подключение к БД
- `internal/domain/user.go` - методы User entity

---

## 🎯 Пошаговый план разработки

### Шаг 1: Setup окружения (5 минут)

```bash
# 1. Скопируйте .env.example в .env
cp .env.example .env

# 2. Запустите PostgreSQL
make docker-up

# 3. Установите зависимости
make deps
```

### Шаг 2: Реализуйте Config (15 минут)

Откройте `internal/config/config.go` и реализуйте функцию `Load()`:

**Что нужно сделать:**
1. Читайте переменные окружения
2. Постройте DatabaseURL
3. Валидируйте обязательные параметры

**Проверка:**
```bash
go run cmd/api/main.go
# Должна загрузиться конфигурация без ошибок
```

### Шаг 3: Реализуйте Database Connection (15 минут)

Откройте `internal/infrastructure/database/postgres.go`:

**Что нужно сделать:**
1. Реализуйте `NewPostgresConnection()` - подключение через GORM
2. Настройте connection pool
3. Проверьте подключение через Ping()

**Проверка:**
```bash
# Обновите main.go чтобы вызвать NewPostgresConnection
go run cmd/api/main.go
# Должно подключиться к PostgreSQL
```

### Шаг 4: Реализуйте User Domain Model (20 минут)

Откройте `internal/domain/user.go`:

**Что нужно сделать:**
1. Реализуйте метод `Validate()` - валидация email, name
2. Реализуйте метод `ChangePassword()`
3. Реализуйте метод `UpdateProfile()`

**Проверка:**
```bash
# Создайте файл internal/domain/user_test.go
# Напишите unit тесты для методов User
go test ./internal/domain/
```

### Шаг 5: Создайте GORM модель для User (15 минут)

Создайте файл `internal/infrastructure/database/models/user.go`:

```go
package models

import (
    "time"
)

type User struct {
    ID           string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
    Email        string    `gorm:"uniqueIndex;not null"`
    Name         string    `gorm:"not null"`
    PasswordHash string    `gorm:"not null"`
    CreatedAt    time.Time `gorm:"autoCreateTime"`
    UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

func (User) TableName() string {
    return "users"
}
```

**Обратите внимание:**
- Это отдельная модель от `domain.User`!
- GORM теги только здесь, не в domain layer
- Разделение позволяет domain быть независимым от GORM

### Шаг 6: Реализуйте UserRepository (30 минут)

Создайте файл `internal/infrastructure/repository/user_repository_impl.go`:

**Что нужно сделать:**
1. Создайте структуру `PostgresUserRepository`
2. Реализуйте все методы интерфейса `UserRepository`
3. Преобразуйте между `models.User` и `domain.User`

**Подсказка:** Смотрите примеры в `docs/patterns.md` (Repository Pattern)

**Проверка:**
```bash
# Напишите integration тесты
go test ./internal/infrastructure/repository/
```

### Шаг 7: Создайте UserService (30 минут)

Создайте файл `internal/application/service/user_service.go`:

**Что нужно сделать:**
1. Создайте `UserService` с зависимостью от `UserRepository`
2. Реализуйте метод `RegisterUser()` - регистрация с хешированием пароля
3. Реализуйте метод `Login()` - проверка credentials, генерация JWT
4. Реализуйте метод `GetUser()` - получение пользователя по ID

**Подсказка:** Используйте `bcrypt` для хеширования паролей

### Шаг 8: Создайте HTTP Handlers (45 минут)

Создайте файл `internal/presentation/http/handler/user_handler.go`:

**Что нужно сделать:**
1. Создайте `UserHandler` с зависимостью от `UserService`
2. Реализуйте `Register` handler - POST /api/v1/auth/register
3. Реализуйте `Login` handler - POST /api/v1/auth/login
4. Реализуйте `GetMe` handler - GET /api/v1/users/me

**Подсказка:** Смотрите примеры в документации Stage 1

### Шаг 9: Настройте Router (20 минут)

Обновите `cmd/api/main.go`:

**Что нужно сделать:**
1. Создайте Chi router
2. Добавьте middleware (Logger, CORS, Recoverer)
3. Зарегистрируйте routes
4. Запустите HTTP server

### Шаг 10: Тестирование (30 минут)

```bash
# Запустите приложение
go run cmd/api/main.go

# В другом терминале тестируйте API
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123","name":"Test User"}'
```

---

## 📚 Полезные ресурсы

### Документация проекта
- [../docs/patterns.md](../docs/patterns.md) - Go паттерны с примерами
- [../docs/go-cheatsheet.md](../docs/go-cheatsheet.md) - Go syntax reference
- [./docs/architecture.md](./docs/architecture.md) - Clean Architecture объяснение
- [./docs/api-design.md](./docs/api-design.md) - API endpoints specification

### Внешние ресурсы
- [GORM Documentation](https://gorm.io/docs/)
- [Chi Router](https://github.com/go-chi/chi)
- [Zap Logger](https://github.com/uber-go/zap)

---

## 🎓 Советы по обучению

### 1. Не копируйте код бездумно
- Читайте комментарии
- Понимайте ПОЧЕМУ, а не только КАК
- Экспериментируйте с кодом

### 2. Пишите тесты
- Unit tests для domain layer
- Integration tests для repositories
- Это лучший способ проверить понимание

### 3. Используйте документацию
- Читайте godoc для библиотек
- Смотрите примеры в официальных docs

### 4. Застряли? Действуйте так:
1. Прочитайте комментарии в коде еще раз
2. Посмотрите примеры в `docs/patterns.md`
3. Погуглите ошибку
4. Спросите у меня (Claude) - покажу решение или дам подсказку

---

## ✅ Checklist готовности к следующему этапу

После реализации всех TODO вы должны уметь:

- [ ] Объяснить Clean Architecture и зависимости между слоями
- [ ] Реализовать Repository Pattern
- [ ] Работать с GORM (queries, relationships)
- [ ] Обрабатывать ошибки правильно (wrapping, errors.Is)
- [ ] Создавать HTTP handlers с Chi router
- [ ] Использовать JWT для authentication
- [ ] Писать unit и integration тесты
- [ ] Работать с context.Context
- [ ] Использовать Docker Compose для development

---

## 🚀 Что дальше?

После завершения базового функционала:

1. **Добавьте проекты и задачи** - реализуйте остальные entities
2. **Добавьте middleware** - authentication, logging, CORS
3. **Добавьте Swagger** - документация API
4. **Добавьте миграции** - через golang-migrate
5. **Деплой** - Docker, Heroku, или другой хостинг

**Удачи! Начинайте с Шага 1 и двигайтесь последовательно! 🎉**
