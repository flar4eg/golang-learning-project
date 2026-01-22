# 🟢 Этап 1: Task Management REST API

> Монолитное REST API приложение с Clean Architecture для управления задачами и проектами

---

## 📖 О проекте

**Task Management System** - REST API для управления проектами и задачами (упрощенный Jira/Trello). Это учебный проект для изучения основ Golang, Clean Architecture, и backend разработки.

**Зачем этот проект:**
- ✅ Понять идиоматичный Go код
- ✅ Изучить Clean Architecture на практике
- ✅ Освоить REST API design best practices
- ✅ Научиться работать с PostgreSQL через GORM
- ✅ Понять JWT authentication flow
- ✅ Написать comprehensive тесты
- ✅ Создать portfo lio проект для работодателя

---

## 🎯 Функциональность

### Core Features

**1. Authentication & Authorization**
- Регистрация пользователя
- Вход (получение JWT токена)
- Refresh token flow
- Password hashing с bcrypt

**2. Project Management**
- CRUD операции для проектов
- Пагинация, фильтрация, сортировка
- Только владелец может редактировать/удалять

**3. Task Management**
- CRUD операции для задач
- Статусы: TODO, IN_PROGRESS, DONE, ARCHIVED
- Приоритеты: LOW, MEDIUM, HIGH, URGENT
- Привязка к проекту
- Partial update (PATCH для статуса)

**4. Tags**
- Создание и управление тегами
- Добавление/удаление тегов из задач
- Many-to-many relationship

**5. External API Integration** (для практики)
- OpenWeatherMap API - получение погоды
- Telegram Bot API - отправка уведомлений

---

## 🛠 Технологический стек

### Core
- **Go**: 1.21+
- **PostgreSQL**: 15+
- **Docker & Docker Compose**: Для локальной разработки

### HTTP & API
- **Chi** (github.com/go-chi/chi/v5): HTTP router
- **Swaggo** (github.com/swaggo/swag): Swagger генерация
- **Validator** (github.com/go-playground/validator/v10): Request validation

### Database
- **GORM** (gorm.io/gorm): ORM для PostgreSQL
- **golang-migrate** (github.com/golang-migrate/migrate): Database migrations

### Authentication
- **JWT** (github.com/golang-jwt/jwt/v5): JSON Web Tokens
- **bcrypt** (golang.org/x/crypto/bcrypt): Password hashing

### Configuration
- **Viper** (github.com/spf13/viper): Configuration management

### Logging
- **Zap** (go.uber.org/zap): Structured logging

### Testing
- **Testify** (github.com/stretchr/testify): Assertions и mocks
- **Testcontainers** (github.com/testcontainers/testcontainers-go): Integration tests

### Development Tools
- **Air** (github.com/cosmtrek/air): Hot reload
- **golangci-lint**: Linting
- **Make**: Build automation

---

## 📁 Структура проекта

```
stage-1-rest-api/
│
├── cmd/
│   └── api/
│       └── main.go                 # Entry point
│
├── internal/                       # Private application code
│   ├── domain/                     # Domain Layer (entities, interfaces)
│   │   ├── user.go
│   │   ├── project.go
│   │   ├── task.go
│   │   ├── tag.go
│   │   └── repository/
│   │       ├── user_repository.go
│   │       ├── project_repository.go
│   │       └── task_repository.go
│   │
│   ├── application/                # Application Layer (use cases, services)
│   │   ├── dto/                    # Data Transfer Objects
│   │   │   ├── user_dto.go
│   │   │   ├── project_dto.go
│   │   │   └── task_dto.go
│   │   └── service/
│   │       ├── user_service.go
│   │       ├── auth_service.go
│   │       ├── project_service.go
│   │       └── task_service.go
│   │
│   ├── infrastructure/             # Infrastructure Layer (DB, external APIs)
│   │   ├── database/
│   │   │   ├── postgres.go         # DB connection
│   │   │   └── migrations/         # SQL migrations
│   │   ├── repository/             # Repository implementations
│   │   │   ├── user_repository_impl.go
│   │   │   ├── project_repository_impl.go
│   │   │   └── task_repository_impl.go
│   │   └── external/
│   │       ├── weather_client.go   # OpenWeatherMap API
│   │       └── telegram_client.go  # Telegram Bot API
│   │
│   ├── presentation/               # Presentation Layer (HTTP handlers)
│   │   ├── http/
│   │   │   ├── handler/
│   │   │   │   ├── auth_handler.go
│   │   │   │   ├── user_handler.go
│   │   │   │   ├── project_handler.go
│   │   │   │   └── task_handler.go
│   │   │   ├── middleware/
│   │   │   │   ├── auth_middleware.go
│   │   │   │   ├── cors_middleware.go
│   │   │   │   └── logger_middleware.go
│   │   │   ├── router.go
│   │   │   └── server.go
│   │   └── response/
│   │       ├── response.go         # Standard response format
│   │       └── error.go            # Error responses
│   │
│   └── config/
│       └── config.go               # Application configuration
│
├── pkg/                            # Public libraries (reusable)
│   ├── logger/
│   │   └── logger.go
│   └── validator/
│       └── validator.go
│
├── tests/                          # Tests
│   ├── integration/
│   │   ├── auth_test.go
│   │   ├── project_test.go
│   │   └── task_test.go
│   └── unit/
│       ├── service/
│       └── repository/
│
├── docs/                           # Documentation
│   ├── architecture.md             # Architecture overview
│   ├── api-design.md               # API design decisions
│   └── lessons-learned.md          # Notes during development
│
├── scripts/                        # Helper scripts
│   └── seed.sh                     # Database seeding
│
├── migrations/                     # Database migrations
│   ├── 000001_create_users_table.up.sql
│   ├── 000001_create_users_table.down.sql
│   ├── 000002_create_projects_table.up.sql
│   └── ...
│
├── .env.example                    # Environment variables example
├── .gitignore
├── .golangci.yml                   # Linter configuration
├── docker-compose.yml              # Docker setup
├── Dockerfile                      # Multi-stage Dockerfile
├── Makefile                        # Build commands
├── go.mod
├── go.sum
└── README.md                       # This file
```

---

## 📚 API Endpoints

### Authentication

```
POST   /api/v1/auth/register       - Регистрация нового пользователя
POST   /api/v1/auth/login          - Вход (получить JWT токен)
POST   /api/v1/auth/refresh        - Обновить токен
```

### Users

```
GET    /api/v1/users/me            - Получить текущего пользователя
PUT    /api/v1/users/me            - Обновить профиль
PATCH  /api/v1/users/me/password   - Изменить пароль
```

### Projects

```
GET    /api/v1/projects            - Список проектов (пагинация, фильтрация)
POST   /api/v1/projects            - Создать проект
GET    /api/v1/projects/:id        - Получить проект по ID
PUT    /api/v1/projects/:id        - Обновить проект
DELETE /api/v1/projects/:id        - Удалить проект
```

### Tasks

```
GET    /api/v1/projects/:id/tasks  - Задачи проекта
POST   /api/v1/projects/:id/tasks  - Создать задачу в проекте
GET    /api/v1/tasks/:id           - Получить задачу по ID
PUT    /api/v1/tasks/:id           - Обновить задачу
PATCH  /api/v1/tasks/:id/status    - Изменить статус задачи
DELETE /api/v1/tasks/:id           - Удалить задачу
```

### Tags

```
GET    /api/v1/tags                - Все теги пользователя
POST   /api/v1/tasks/:id/tags      - Добавить тег к задаче
DELETE /api/v1/tasks/:id/tags/:tagId - Удалить тег из задачи
```

**Полная документация:** После запуска проекта доступна по адресу http://localhost:8080/swagger/index.html

---

## 🚀 Быстрый старт

**📖 Читайте [GETTING_STARTED.md](./GETTING_STARTED.md) для детального пошагового руководства!**

### Prerequisites

- **Go 1.21+**: [Download](https://go.dev/dl/)
- **Docker & Docker Compose**: [Download](https://www.docker.com/products/docker-desktop)
- **Make** (опционально): Для запуска команд из Makefile

### Quick Setup

```bash
# 1. Перейдите в папку проекта
cd stage-1-rest-api

# 2. Скопируйте .env.example в .env
cp .env.example .env

# 3. Запустите PostgreSQL
make docker-up

# 4. Установите зависимости
make deps

# 5. Следуйте инструкциям в GETTING_STARTED.md
```

**⚠️ Обратите внимание:** Starter kit содержит структуру проекта и файлы с TODO комментариями. Вам нужно реализовать логику, следуя инструкциям в [GETTING_STARTED.md](./GETTING_STARTED.md).

### 3. Start Dependencies

```bash
# Запускаем PostgreSQL через Docker Compose
docker-compose up -d postgres

# Проверяем что PostgreSQL запущен
docker-compose ps
```

### 4. Run Migrations

```bash
# Применяем миграции
make migrate-up

# Или вручную:
migrate -path migrations -database "postgresql://user:password@localhost:5432/taskmanager?sslmode=disable" up
```

### 5. Run Application

```bash
# С hot reload (для разработки)
make dev

# Или обычный запуск
make run

# Или напрямую
go run cmd/api/main.go
```

Приложение запустится на `http://localhost:8080`

### 6. Test API

```bash
# Регистрация
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123",
    "name": "Test User"
  }'

# Вход
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'

# Используйте полученный токен для дальнейших запросов
```

### 7. Swagger Documentation

Открой те в браузере: http://localhost:8080/swagger/index.html

---

## 🧪 Testing

### Run All Tests

```bash
make test
```

### Run with Coverage

```bash
make test-coverage
```

### Run with Race Detector

```bash
make test-race
```

### Run Integration Tests

```bash
# Требуется запущенная PostgreSQL (testcontainers запустит автоматически)
make test-integration
```

---

## 🛠 Development

### Hot Reload

```bash
make dev
# Использует Air для автоматической перезагрузки при изменении кода
```

### Linting

```bash
make lint
```

### Format Code

```bash
make fmt
```

### Generate Swagger Docs

```bash
make swagger
```

### Database Operations

```bash
# Применить миграции
make migrate-up

# Откатить последнюю миграцию
make migrate-down

# Пересоздать БД
make db-reset
```

---

## 🎓 Что изучается в этом проекте

### Go Fundamentals
- [x] Базовый синтаксис, типы, функции
- [x] Структуры, методы, интерфейсы
- [x] Error handling (errors.Is, errors.As, wrapping)
- [x] Пакеты и модули
- [x] Context propagation

### Clean Architecture
- [x] 4 слоя: Domain, Application, Infrastructure, Presentation
- [x] Dependency Rule (внешние → внутренние)
- [x] Separation of concerns
- [x] Dependency Injection

### Design Patterns
- [x] Repository Pattern
- [x] Service Layer Pattern
- [x] DTO Pattern
- [x] Middleware Pattern
- [x] Dependency Injection

### HTTP & REST API
- [x] Chi router: routing, middleware, subrouters
- [x] Request/Response handling
- [x] Proper HTTP status codes
- [x] Error responses в JSON
- [x] Пагинация, фильтрация, сортировка

### Database
- [x] GORM: модели, relationships, queries
- [x] Migrations
- [x] Connection pooling
- [x] Транзакции
- [x] Индексы

### Security
- [x] JWT authentication flow
- [x] bcrypt password hashing
- [x] Input validation
- [x] CORS configuration
- [x] SQL injection prevention

### Testing
- [x] Unit tests с mocks (testify/mock)
- [x] Integration tests (testcontainers)
- [x] Table-driven tests
- [x] Test coverage

### DevOps
- [x] Docker multi-stage builds
- [x] Docker Compose
- [x] Environment variables (Viper)
- [x] Structured logging (Zap)
- [x] Makefile automation

---

## 📖 Дополнительная документация

- **[Architecture](./docs/architecture.md)** - Детальное описание архитектуры
- **[API Design](./docs/api-design.md)** - API design decisions и примеры
- **[Lessons Learned](./docs/lessons-learned.md)** - Заметки и находки в процессе разработки

---

## 🎯 Следующие шаги

После завершения этого проекта переходите к:

**[Этап 2: Microservices](../stage-2-microservices/README.md)** - Микросервисная архитектура, gRPC, WebSocket

---

## 📝 Заметки

**Для обучения:**
- Весь код содержит подробные комментарии, объясняющие WHY, а не только WHAT
- Используйте `docs/lessons-learned.md` для записи находок
- Экспериментируйте! Добавляйте новые фичи, меняйте архитектуру

**Для портфолио:**
- Деплойте на Heroku/Railway/DigitalOcean
- Добавьте CI/CD pipeline (GitHub Actions)
- Расширяйте функциональность (комментарии к задачам, file attachments, activity log)

**Удачи в разработке! 🚀**
