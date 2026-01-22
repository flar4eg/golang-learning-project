# 🏗 Architecture Documentation

> Детальное описание архитектуры Task Management REST API

---

## 📖 Содержание

1. [Clean Architecture Overview](#clean-architecture-overview)
2. [Слои приложения](#слои-приложения)
3. [Dependency Flow](#dependency-flow)
4. [Взаимодействие между слоями](#взаимодействие-между-слоями)
5. [Обоснование архитектурных решений](#обоснование-архитектурных-решений)

---

## 🎯 Clean Architecture Overview

Проект следует принципам **Clean Architecture** (Uncle Bob):

### Основные принципы

1. **Независимость от фреймворков** - бизнес-логика не зависит от HTTP, database, etc.
2. **Тестируемость** - бизнес-логика легко тестируется без UI, DB, web server
3. **Независимость от UI** - можно заменить REST на gRPC без изменения бизнес-логики
4. **Независимость от БД** - можно заменить PostgreSQL на MongoDB
5. **Независимость от внешних сервисов** - внешние API легко заменяются

### Dependency Rule

**Ключевое правило:** Зависимости направлены только внутрь (к domain layer)

```
┌──────────────────────────────────────────┐
│        Presentation Layer (HTTP)         │ ─┐
│  Handlers, Middleware, HTTP Server       │  │
└──────────────────────────────────────────┘  │
                    │                          │
                    ▼                          │
┌──────────────────────────────────────────┐  │
│       Application Layer (Services)       │  │  Зависимости
│   Use Cases, Business Logic              │  │  направлены
└──────────────────────────────────────────┘  │  ВНУТРЬ
                    │                          │
                    ▼                          │
┌──────────────────────────────────────────┐  │
│          Domain Layer (Core)             │  │
│  Entities, Value Objects, Interfaces     │ ◄┘
└──────────────────────────────────────────┘
                    ▲
                    │
┌──────────────────────────────────────────┐
│      Infrastructure Layer (DB)           │
│  Repository Implementations, External    │
└──────────────────────────────────────────┘
```

---

## 📦 Слои приложения

### 1. Domain Layer (внутренний круг)

**Расположение:** `internal/domain/`

**Ответственность:**
- Доменные модели (Entities, Value Objects)
- Бизнес-правила доменной логики
- Интерфейсы репозиториев

**НЕ зависит:** ни от чего! Чистая бизнес-логика.

**Пример:**

```go
// internal/domain/user.go

// User - доменная модель (Entity)
// Содержит только бизнес-логику, без деталей инфраструктуры
type User struct {
    ID           string
    Email        string
    Name         string
    PasswordHash string
    CreatedAt    time.Time
    UpdatedAt    time.Time
}

// Validate - бизнес-правило валидации
func (u *User) Validate() error {
    if u.Email == "" {
        return errors.New("email is required")
    }
    if !strings.Contains(u.Email, "@") {
        return errors.New("invalid email format")
    }
    return nil
}

// ChangePassword - бизнес-операция
func (u *User) ChangePassword(newPasswordHash string) error {
    if len(newPasswordHash) < 10 {
        return errors.New("password hash too short")
    }
    u.PasswordHash = newPasswordHash
    u.UpdatedAt = time.Now()
    return nil
}
```

```go
// internal/domain/repository/user_repository.go

// UserRepository - интерфейс (определяется в domain, реализуется в infrastructure)
// Это инверсия зависимостей: domain определяет ЧТО нужно, infrastructure реализует КАК
type UserRepository interface {
    Create(ctx context.Context, user *domain.User) error
    GetByID(ctx context.Context, id string) (*domain.User, error)
    GetByEmail(ctx context.Context, email string) (*domain.User, error)
    Update(ctx context.Context, user *domain.User) error
    Delete(ctx context.Context, id string) error
}
```

---

### 2. Application Layer (use cases)

**Расположение:** `internal/application/`

**Ответственность:**
- Бизнес-логика приложения (use cases)
- Оркестрация доменных объектов
- DTO (Data Transfer Objects) для transfer между слоями
- Application services

**Зависит от:** Domain Layer (interfaces)

**НЕ зависит от:** Presentation, Infrastructure

**Пример:**

```go
// internal/application/service/user_service.go

// UserService - сервис для управления пользователями
type UserService struct {
    userRepo   repository.UserRepository // зависимость от интерфейса!
    logger     *zap.Logger
    jwtService *JWTService
}

// NewUserService - конструктор (Dependency Injection)
func NewUserService(
    userRepo repository.UserRepository,
    logger *zap.Logger,
    jwtService *JWTService,
) *UserService {
    return &UserService{
        userRepo:   userRepo,
        logger:     logger,
        jwtService: jwtService,
    }
}

// RegisterUser - use case: регистрация пользователя
func (s *UserService) RegisterUser(ctx context.Context, dto dto.RegisterUserDTO) (*domain.User, error) {
    // 1. Валидация DTO
    if err := dto.Validate(); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }

    // 2. Проверка что email не занят
    existingUser, err := s.userRepo.GetByEmail(ctx, dto.Email)
    if err != nil && !errors.Is(err, domain.ErrNotFound) {
        return nil, fmt.Errorf("failed to check email: %w", err)
    }
    if existingUser != nil {
        return nil, domain.ErrEmailAlreadyExists
    }

    // 3. Хеширование пароля
    passwordHash, err := bcrypt.GenerateFromPassword([]byte(dto.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, fmt.Errorf("failed to hash password: %w", err)
    }

    // 4. Создание доменной entity
    user := &domain.User{
        ID:           uuid.New().String(),
        Email:        dto.Email,
        Name:         dto.Name,
        PasswordHash: string(passwordHash),
        CreatedAt:    time.Now(),
        UpdatedAt:    time.Now(),
    }

    // 5. Валидация доменных правил
    if err := user.Validate(); err != nil {
        return nil, fmt.Errorf("domain validation failed: %w", err)
    }

    // 6. Сохранение через репозиторий
    if err := s.userRepo.Create(ctx, user); err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }

    s.logger.Info("user registered", zap.String("user_id", user.ID))

    return user, nil
}
```

```go
// internal/application/dto/user_dto.go

// RegisterUserDTO - DTO для регистрации
type RegisterUserDTO struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
    Name     string `json:"name" validate:"required"`
}

// Validate - валидация DTO
func (dto *RegisterUserDTO) Validate() error {
    validate := validator.New()
    return validate.Struct(dto)
}
```

---

### 3. Infrastructure Layer (детали реализации)

**Расположение:** `internal/infrastructure/`

**Ответственность:**
- Реализация интерфейсов репозиториев
- Database access (GORM models, queries)
- External API clients
- File system operations

**Зависит от:** Domain Layer (реализует интерфейсы)

**Пример:**

```go
// internal/infrastructure/repository/user_repository_impl.go

// userModel - GORM модель (отдельная от domain.User!)
// Разделение позволяет domain быть независимым от GORM
type userModel struct {
    ID           string    `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
    Email        string    `gorm:"uniqueIndex;not null"`
    Name         string    `gorm:"not null"`
    PasswordHash string    `gorm:"not null"`
    CreatedAt    time.Time `gorm:"autoCreateTime"`
    UpdatedAt    time.Time `gorm:"autoUpdateTime"`
}

func (userModel) TableName() string {
    return "users"
}

// PostgresUserRepository - реализация UserRepository для PostgreSQL
type PostgresUserRepository struct {
    db *gorm.DB
}

// NewPostgresUserRepository - конструктор
func NewPostgresUserRepository(db *gorm.DB) repository.UserRepository {
    return &PostgresUserRepository{db: db}
}

// Create - реализация интерфейса
func (r *PostgresUserRepository) Create(ctx context.Context, user *domain.User) error {
    // Преобразуем domain.User → userModel
    dbUser := &userModel{
        ID:           user.ID,
        Email:        user.Email,
        Name:         user.Name,
        PasswordHash: user.PasswordHash,
    }

    result := r.db.WithContext(ctx).Create(dbUser)
    if result.Error != nil {
        if strings.Contains(result.Error.Error(), "duplicate key") {
            return domain.ErrEmailAlreadyExists
        }
        return fmt.Errorf("database error: %w", result.Error)
    }

    return nil
}

// GetByID - реализация интерфейса
func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (*domain.User, error) {
    var dbUser userModel

    result := r.db.WithContext(ctx).Where("id = ?", id).First(&dbUser)
    if result.Error != nil {
        if errors.Is(result.Error, gorm.ErrRecordNotFound) {
            return nil, domain.ErrNotFound
        }
        return nil, fmt.Errorf("database error: %w", result.Error)
    }

    // Преобразуем userModel → domain.User
    return &domain.User{
        ID:           dbUser.ID,
        Email:        dbUser.Email,
        Name:         dbUser.Name,
        PasswordHash: dbUser.PasswordHash,
        CreatedAt:    dbUser.CreatedAt,
        UpdatedAt:    dbUser.UpdatedAt,
    }, nil
}
```

**Почему отдельные модели?**
- ✅ Domain model не зависит от GORM tags
- ✅ Легко заменить GORM на другой ORM
- ✅ Domain model может иметь другую структуру чем таблица БД

---

### 4. Presentation Layer (HTTP API)

**Расположение:** `internal/presentation/http/`

**Ответственность:**
- HTTP handlers
- Request/Response mapping
- Middleware (auth, logging, CORS)
- Routing
- HTTP Server configuration

**Зависит от:** Application Layer (services)

**Пример:**

```go
// internal/presentation/http/handler/user_handler.go

// UserHandler - HTTP handler для user endpoints
type UserHandler struct {
    userService *service.UserService
    logger      *zap.Logger
}

func NewUserHandler(userService *service.UserService, logger *zap.Logger) *UserHandler {
    return &UserHandler{
        userService: userService,
        logger:      logger,
    }
}

// Register godoc
// @Summary Register new user
// @Description Create a new user account
// @Tags auth
// @Accept json
// @Produce json
// @Param input body dto.RegisterUserDTO true "User registration data"
// @Success 201 {object} response.UserResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /auth/register [post]
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
    // 1. Parse request body
    var dto dto.RegisterUserDTO
    if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
        response.Error(w, http.StatusBadRequest, "invalid request body")
        return
    }

    // 2. Call service layer
    user, err := h.userService.RegisterUser(r.Context(), dto)
    if err != nil {
        // Map domain errors to HTTP status codes
        switch {
        case errors.Is(err, domain.ErrEmailAlreadyExists):
            response.Error(w, http.StatusConflict, "email already exists")
        case strings.Contains(err.Error(), "validation"):
            response.Error(w, http.StatusBadRequest, err.Error())
        default:
            h.logger.Error("failed to register user", zap.Error(err))
            response.Error(w, http.StatusInternalServerError, "internal server error")
        }
        return
    }

    // 3. Return response
    response.Success(w, http.StatusCreated, response.UserResponse{
        ID:    user.ID,
        Email: user.Email,
        Name:  user.Name,
    })
}
```

```go
// internal/presentation/http/middleware/auth_middleware.go

// Auth - middleware для JWT аутентификации
func Auth(jwtSecret string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Извлекаем токен
            authHeader := r.Header.Get("Authorization")
            if authHeader == "" {
                response.Error(w, http.StatusUnauthorized, "missing authorization header")
                return
            }

            parts := strings.Split(authHeader, " ")
            if len(parts) != 2 || parts[0] != "Bearer" {
                response.Error(w, http.StatusUnauthorized, "invalid authorization header")
                return
            }

            // Валидируем токен
            token, err := jwt.Parse(parts[1], func(token *jwt.Token) (interface{}, error) {
                return []byte(jwtSecret), nil
            })

            if err != nil || !token.Valid {
                response.Error(w, http.StatusUnauthorized, "invalid token")
                return
            }

            // Добавляем user_id в context
            if claims, ok := token.Claims.(jwt.MapClaims); ok {
                userID := claims["user_id"].(string)
                ctx := context.WithValue(r.Context(), "user_id", userID)
                r = r.WithContext(ctx)
            }

            next.ServeHTTP(w, r)
        })
    }
}
```

---

## 🔄 Dependency Flow

### Правильный поток зависимостей

```
HTTP Request
     │
     ▼
┌─────────────────┐
│  HTTP Handler   │  ─────┐
└─────────────────┘       │
     │                    │ Dependency Injection
     ▼                    │ (через конструкторы)
┌─────────────────┐       │
│    Service      │  ◄────┘
└─────────────────┘
     │
     ▼
┌─────────────────┐
│  Repository     │ ──────► Domain Interface
│ Implementation  │
└─────────────────┘
     │
     ▼
  Database
```

### Инициализация (main.go)

```go
// cmd/api/main.go

func main() {
    // 1. Load configuration
    cfg := config.Load()

    // 2. Initialize infrastructure
    db := database.NewPostgresConnection(cfg.DatabaseURL)
    logger := logger.New(cfg.LogLevel)

    // 3. Initialize repositories (infrastructure → domain interfaces)
    userRepo := repository.NewPostgresUserRepository(db)
    projectRepo := repository.NewPostgresProjectRepository(db)
    taskRepo := repository.NewPostgresTaskRepository(db)

    // 4. Initialize services (application layer)
    jwtService := service.NewJWTService(cfg.JWTSecret)
    userService := service.NewUserService(userRepo, logger, jwtService)
    projectService := service.NewProjectService(projectRepo, logger)
    taskService := service.NewTaskService(taskRepo, projectRepo, logger)

    // 5. Initialize handlers (presentation layer)
    userHandler := handler.NewUserHandler(userService, logger)
    projectHandler := handler.NewProjectHandler(projectService, logger)
    taskHandler := handler.NewTaskHandler(taskService, logger)

    // 6. Setup router
    router := http.NewRouter(
        userHandler,
        projectHandler,
        taskHandler,
        cfg.JWTSecret,
        logger,
    )

    // 7. Start server
    server := http.NewServer(cfg.Port, router)
    server.Start()
}
```

---

## 🔀 Взаимодействие между слоями

### Пример: Создание задачи

**1. HTTP Request:**
```json
POST /api/v1/projects/123/tasks
Authorization: Bearer <token>
{
  "title": "Implement feature X",
  "description": "...",
  "priority": "HIGH"
}
```

**2. Presentation Layer (Handler):**
```go
func (h *TaskHandler) Create(w http.ResponseWriter, r *http.Request) {
    // Parse DTO
    var dto dto.CreateTaskDTO
    json.NewDecoder(r.Body).Decode(&dto)

    // Get user_id from context (added by auth middleware)
    userID := r.Context().Value("user_id").(string)

    // Get project_id from URL
    projectID := chi.URLParam(r, "id")

    // Call service
    task, err := h.taskService.CreateTask(r.Context(), userID, projectID, dto)
    // ...
}
```

**3. Application Layer (Service):**
```go
func (s *TaskService) CreateTask(ctx context.Context, userID, projectID string, dto dto.CreateTaskDTO) (*domain.Task, error) {
    // 1. Проверяем что проект существует и принадлежит пользователю
    project, err := s.projectRepo.GetByID(ctx, projectID)
    if err != nil {
        return nil, err
    }
    if project.OwnerID != userID {
        return nil, domain.ErrForbidden
    }

    // 2. Создаем domain entity
    task := &domain.Task{
        ID:          uuid.New().String(),
        ProjectID:   projectID,
        Title:       dto.Title,
        Description: dto.Description,
        Priority:    dto.Priority,
        Status:      domain.TaskStatusTODO,
        CreatedAt:   time.Now(),
    }

    // 3. Валидация доменных правил
    if err := task.Validate(); err != nil {
        return nil, err
    }

    // 4. Сохранение
    if err := s.taskRepo.Create(ctx, task); err != nil {
        return nil, err
    }

    return task, nil
}
```

**4. Infrastructure Layer (Repository):**
```go
func (r *PostgresTaskRepository) Create(ctx context.Context, task *domain.Task) error {
    dbTask := &taskModel{
        ID:          task.ID,
        ProjectID:   task.ProjectID,
        Title:       task.Title,
        Description: task.Description,
        Priority:    string(task.Priority),
        Status:      string(task.Status),
    }

    return r.db.WithContext(ctx).Create(dbTask).Error
}
```

**5. Response:**
```json
{
  "success": true,
  "data": {
    "id": "...",
    "project_id": "123",
    "title": "Implement feature X",
    "priority": "HIGH",
    "status": "TODO"
  }
}
```

---

## 🎯 Обоснование архитектурных решений

### Почему Clean Architecture?

**Преимущества:**
- ✅ **Тестируемость:** Можем тестировать бизнес-логику без БД, HTTP
- ✅ **Гибкость:** Легко заменить PostgreSQL на MongoDB, REST на gRPC
- ✅ **Понятность:** Четкое разделение ответственности
- ✅ **Масштабируемость:** Легко добавлять новые фичи

**Недостатки:**
- ❌ Больше boilerplate кода
- ❌ Больше файлов и абстракций
- ❌ Может быть overkill для маленьких проектов

**Когда использовать:**
- ✅ Проект будет расти
- ✅ Команда больше 1-2 человек
- ✅ Важна долгосрочная поддержка
- ✅ Нужна высокая тестируемость

### Почему отдельные DTO?

**Разделение domain models и DTOs:**

```go
// Domain Model - бизнес-логика
type User struct {
    ID           string
    Email        string
    PasswordHash string // НЕ должен быть в API response!
    // ... business methods
}

// DTO - для API
type UserResponse struct {
    ID    string `json:"id"`
    Email string `json:"email"`
    Name  string `json:"name"`
    // Без PasswordHash!
}
```

**Преимущества:**
- ✅ Domain model может меняться независимо от API contract
- ✅ Скрываем чувствительные поля (пароли, internal IDs)
- ✅ API может иметь другую структуру чем domain

### Почему отдельные GORM models?

**Разделение domain.User и userModel (GORM):**

**Преимущества:**
- ✅ Domain не зависит от GORM
- ✅ Легко заменить ORM
- ✅ Domain может иметь методы, которых нет в БД модели

**Недостатки:**
- ❌ Нужно преобразовывать между моделями
- ❌ Дублирование полей

**Альтернатива:** Использовать одну модель (проще, но tight coupling)

---

## 📚 Дополнительные материалы

- [Clean Architecture - Uncle Bob](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Clean Architecture in Go](https://github.com/bxcodec/go-clean-arch)
- [DDD, Hexagonal, Onion, Clean, CQRS, … How I put it all together](https://herbertograca.com/2017/11/16/explicit-architecture-01-ddd-hexagonal-onion-clean-cqrs-how-i-put-it-all-together/)

---

**Помните:** Архитектура - это trade-offs! Clean Architecture подходит для учебных и средних/больших проектов, но может быть избыточной для маленьких проектов или прототипов.
