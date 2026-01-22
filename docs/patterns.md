# 🎨 Go Паттерны проектирования

> Go-специфичные паттерны с подробными примерами кода и комментариями

---

## 📖 Содержание

1. [Repository Pattern](#-1-repository-pattern)
2. [Functional Options Pattern](#-2-functional-options-pattern)
3. [Middleware Pattern](#-3-middleware-pattern)
4. [Worker Pool Pattern](#-4-worker-pool-pattern)
5. [Pipeline Pattern](#-5-pipeline-pattern)
6. [Singleton Pattern](#-6-singleton-pattern-synconce)
7. [Factory Pattern](#-7-factory-pattern)
8. [Builder Pattern](#-8-builder-pattern)

---

## 🗄 1. Repository Pattern

**Назначение:** Абстрагировать логику доступа к данным от бизнес-логики.

**Когда использовать:**
- Нужно отделить domain layer от деталей хранилища
- Хотите легко менять источник данных (PostgreSQL → MongoDB)
- Требуется тестируемость с mock репозиториями

### Пример реализации

```go
package repository

import (
    "context"
    "errors"
)

// Доменная ошибка - определяется в domain layer
var (
    ErrNotFound      = errors.New("entity not found")
    ErrAlreadyExists = errors.New("entity already exists")
)

// User - доменная модель (domain/entity)
// Не зависит от деталей хранилища (без GORM тегов здесь!)
type User struct {
    ID       string
    Email    string
    Name     string
    Password string // хеш пароля
}

// UserRepository - интерфейс (определяется в domain layer)
// Описывает ЧТО можно делать с User, но не КАК это делается
// Преимущества:
// 1. Domain layer не зависит от инфраструктуры
// 2. Можем легко создать mock для тестов
// 3. Можем заменить PostgreSQL на MongoDB без изменения бизнес-логики
type UserRepository interface {
    // Create создает нового пользователя в хранилище
    // context.Context используется для передачи deadlines и cancellation signals
    Create(ctx context.Context, user *User) error

    // GetByID находит пользователя по ID
    // Возвращает ErrNotFound если пользователь не найден
    GetByID(ctx context.Context, id string) (*User, error)

    // GetByEmail находит пользователя по email (для login)
    GetByEmail(ctx context.Context, email string) (*User, error)

    // Update обновляет существующего пользователя
    Update(ctx context.Context, user *User) error

    // Delete удаляет пользователя
    Delete(ctx context.Context, id string) error

    // List возвращает список пользователей с пагинацией
    List(ctx context.Context, limit, offset int) ([]*User, error)
}

// --- Infrastructure Layer: Реализация через PostgreSQL + GORM ---

// userModel - модель для GORM (infrastructure layer)
// Отдельная структура для БД, чтобы не засорять domain model тегами GORM
type userModel struct {
    ID       string `gorm:"primaryKey;type:uuid;default:gen_random_uuid()"`
    Email    string `gorm:"uniqueIndex;not null"`
    Name     string `gorm:"not null"`
    Password string `gorm:"not null"`
}

// TableName задает имя таблицы для GORM
func (userModel) TableName() string {
    return "users"
}

// PostgresUserRepository - конкретная реализация для PostgreSQL
type PostgresUserRepository struct {
    db *gorm.DB
}

// NewPostgresUserRepository создает новый экземпляр репозитория
// Это Dependency Injection паттерн - передаем зависимости через конструктор
func NewPostgresUserRepository(db *gorm.DB) UserRepository {
    return &PostgresUserRepository{db: db}
}

// Create реализует UserRepository.Create
func (r *PostgresUserRepository) Create(ctx context.Context, user *User) error {
    // Преобразуем domain model в database model
    dbUser := &userModel{
        ID:       user.ID,
        Email:    user.Email,
        Name:     user.Name,
        Password: user.Password,
    }

    // WithContext передает context в GORM для cancellation
    result := r.db.WithContext(ctx).Create(dbUser)
    if result.Error != nil {
        // Проверяем duplicate key error (PostgreSQL)
        if strings.Contains(result.Error.Error(), "duplicate key") {
            return ErrAlreadyExists
        }
        // Оборачиваем ошибку с контекстом
        return fmt.Errorf("failed to create user: %w", result.Error)
    }

    return nil
}

// GetByID реализует UserRepository.GetByID
func (r *PostgresUserRepository) GetByID(ctx context.Context, id string) (*User, error) {
    var dbUser userModel

    result := r.db.WithContext(ctx).Where("id = ?", id).First(&dbUser)
    if result.Error != nil {
        if errors.Is(result.Error, gorm.ErrRecordNotFound) {
            return nil, ErrNotFound
        }
        return nil, fmt.Errorf("failed to get user: %w", result.Error)
    }

    // Преобразуем database model обратно в domain model
    return &User{
        ID:       dbUser.ID,
        Email:    dbUser.Email,
        Name:     dbUser.Name,
        Password: dbUser.Password,
    }, nil
}

// GetByEmail реализует UserRepository.GetByEmail
func (r *PostgresUserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
    var dbUser userModel

    result := r.db.WithContext(ctx).Where("email = ?", email).First(&dbUser)
    if result.Error != nil {
        if errors.Is(result.Error, gorm.ErrRecordNotFound) {
            return nil, ErrNotFound
        }
        return nil, fmt.Errorf("failed to get user by email: %w", result.Error)
    }

    return &User{
        ID:       dbUser.ID,
        Email:    dbUser.Email,
        Name:     dbUser.Name,
        Password: dbUser.Password,
    }, nil
}

// --- Application Layer: Использование репозитория ---

// UserService содержит бизнес-логику
type UserService struct {
    repo UserRepository // Зависит только от интерфейса!
}

func NewUserService(repo UserRepository) *UserService {
    return &UserService{repo: repo}
}

func (s *UserService) RegisterUser(ctx context.Context, email, name, password string) (*User, error) {
    // 1. Проверяем что пользователь с таким email не существует
    _, err := s.repo.GetByEmail(ctx, email)
    if err == nil {
        return nil, ErrAlreadyExists
    }
    if !errors.Is(err, ErrNotFound) {
        return nil, fmt.Errorf("failed to check existing user: %w", err)
    }

    // 2. Хешируем пароль
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    if err != nil {
        return nil, fmt.Errorf("failed to hash password: %w", err)
    }

    // 3. Создаем пользователя
    user := &User{
        ID:       uuid.New().String(),
        Email:    email,
        Name:     name,
        Password: string(hashedPassword),
    }

    if err := s.repo.Create(ctx, user); err != nil {
        return nil, fmt.Errorf("failed to create user: %w", err)
    }

    return user, nil
}

// --- Testing: Mock Repository ---

// MockUserRepository - mock для тестов
type MockUserRepository struct {
    CreateFunc    func(ctx context.Context, user *User) error
    GetByIDFunc   func(ctx context.Context, id string) (*User, error)
    GetByEmailFunc func(ctx context.Context, email string) (*User, error)
}

func (m *MockUserRepository) Create(ctx context.Context, user *User) error {
    return m.CreateFunc(ctx, user)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id string) (*User, error) {
    return m.GetByIDFunc(ctx, id)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
    return m.GetByEmailFunc(ctx, email)
}

// ... остальные методы

// Использование в тестах:
func TestUserService_RegisterUser(t *testing.T) {
    mockRepo := &MockUserRepository{
        GetByEmailFunc: func(ctx context.Context, email string) (*User, error) {
            return nil, ErrNotFound // Пользователь не найден
        },
        CreateFunc: func(ctx context.Context, user *User) error {
            return nil // Успешное создание
        },
    }

    service := NewUserService(mockRepo)

    user, err := service.RegisterUser(context.Background(), "test@example.com", "Test", "password")
    assert.NoError(t, err)
    assert.NotNil(t, user)
}
```

---

## ⚙️ 2. Functional Options Pattern

**Назначение:** Гибкая конфигурация структур с опциональными параметрами.

**Когда использовать:**
- Много опциональных параметров конфигурации
- Хотите избежать множества конструкторов
- Нужны дефолтные значения с возможностью переопределения

### Пример реализации

```go
package server

import (
    "time"
)

// Server - HTTP сервер с конфигурацией
type Server struct {
    host         string
    port         int
    timeout      time.Duration
    maxBodySize  int64
    enableCORS   bool
    corsOrigins  []string
}

// Option - функция, которая модифицирует Server
// Это ключевой элемент паттерна: функция принимает указатель на Server и изменяет его
type Option func(*Server)

// NewServer создает новый сервер с дефолтными значениями и применяет опции
func NewServer(host string, port int, opts ...Option) *Server {
    // Дефолтная конфигурация
    s := &Server{
        host:        host,
        port:        port,
        timeout:     30 * time.Second,     // дефолтный timeout
        maxBodySize: 1024 * 1024,          // 1MB
        enableCORS:  false,
        corsOrigins: []string{},
    }

    // Применяем опции (каждая опция может переопределить дефолты)
    for _, opt := range opts {
        opt(s) // Вызываем функцию, передавая указатель на сервер
    }

    return s
}

// --- Опции (functions) ---

// WithTimeout устанавливает timeout для запросов
func WithTimeout(timeout time.Duration) Option {
    // Возвращаем функцию Option
    return func(s *Server) {
        s.timeout = timeout
    }
}

// WithMaxBodySize устанавливает максимальный размер тела запроса
func WithMaxBodySize(size int64) Option {
    return func(s *Server) {
        s.maxBodySize = size
    }
}

// WithCORS включает CORS с указанными origins
func WithCORS(origins ...string) Option {
    return func(s *Server) {
        s.enableCORS = true
        s.corsOrigins = origins
    }
}

// --- Использование ---

func main() {
    // Минимальная конфигурация (только обязательные параметры)
    server1 := NewServer("localhost", 8080)

    // С кастомным timeout
    server2 := NewServer("localhost", 8080,
        WithTimeout(60 * time.Second),
    )

    // Полная кастомизация
    server3 := NewServer("localhost", 8080,
        WithTimeout(120 * time.Second),
        WithMaxBodySize(10 * 1024 * 1024), // 10MB
        WithCORS("https://example.com", "https://app.example.com"),
    )

    // Читаемо! Легко понять что делает каждая опция
    // Не нужно помнить порядок параметров
    // Легко добавить новые опции без breaking changes
}

// --- Продвинутый вариант: опции с валидацией ---

// WithValidatedTimeout - опция с валидацией
func WithValidatedTimeout(timeout time.Duration) Option {
    return func(s *Server) {
        if timeout < 1*time.Second {
            timeout = 1 * time.Second // минимальный timeout
        }
        if timeout > 5*time.Minute {
            timeout = 5 * time.Minute // максимальный timeout
        }
        s.timeout = timeout
    }
}

// --- Вариант с возвратом ошибки ---

// OptionWithError - опция, которая может вернуть ошибку
type OptionWithError func(*Server) error

func NewServerWithValidation(host string, port int, opts ...OptionWithError) (*Server, error) {
    s := &Server{
        host:        host,
        port:        port,
        timeout:     30 * time.Second,
        maxBodySize: 1024 * 1024,
    }

    for _, opt := range opts {
        if err := opt(s); err != nil {
            return nil, err
        }
    }

    return s, nil
}

func WithPortValidation(port int) OptionWithError {
    return func(s *Server) error {
        if port < 1 || port > 65535 {
            return fmt.Errorf("invalid port: %d", port)
        }
        s.port = port
        return nil
    }
}
```

**Преимущества:**
- ✅ Читаемый, самодокументируемый код
- ✅ Легко добавлять новые опции без breaking changes
- ✅ Дефолтные значения с возможностью переопределения
- ✅ Не нужно множество конструкторов

**Где используется:**
- gRPC: `grpc.Dial(target, grpc.WithInsecure(), grpc.WithTimeout(...))`
- Zap logger: `zap.NewProduction(zap.AddCaller(), zap.AddStacktrace(...))`

---

## 🔗 3. Middleware Pattern

**Назначение:** Обработка HTTP запросов в цепочке (логирование, аутентификация, CORS).

**Когда использовать:**
- Нужна cross-cutting функциональность (логирование, метрики)
- Аутентификация и авторизация
- CORS, compression, rate limiting

### Пример реализации

```go
package middleware

import (
    "log"
    "net/http"
    "time"
)

// Middleware - функция, которая оборачивает http.Handler
// Принимает handler и возвращает новый handler
// Это позволяет создавать цепочки обработчиков
type Middleware func(http.Handler) http.Handler

// --- Базовые middleware ---

// Logger - middleware для логирования запросов
func Logger(next http.Handler) http.Handler {
    // Возвращаем http.HandlerFunc (реализует http.Handler)
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()

        // Вызываем следующий handler в цепочке
        next.ServeHTTP(w, r)

        // Логируем после выполнения handler'а
        log.Printf(
            "%s %s %s",
            r.Method,
            r.RequestURI,
            time.Since(start),
        )
    })
}

// CORS - middleware для обработки CORS
func CORS(allowedOrigins []string) Middleware {
    // Возвращаем middleware function
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            origin := r.Header.Get("Origin")

            // Проверяем что origin в списке разрешенных
            allowed := false
            for _, o := range allowedOrigins {
                if o == origin || o == "*" {
                    allowed = true
                    break
                }
            }

            if allowed {
                w.Header().Set("Access-Control-Allow-Origin", origin)
                w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
                w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
            }

            // Обрабатываем preflight запросы
            if r.Method == "OPTIONS" {
                w.WriteHeader(http.StatusOK)
                return
            }

            next.ServeHTTP(w, r)
        })
    }
}

// --- Authentication middleware ---

// Auth - middleware для JWT аутентификации
func Auth(jwtSecret string) Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Извлекаем токен из заголовка Authorization
            authHeader := r.Header.Get("Authorization")
            if authHeader == "" {
                http.Error(w, "missing authorization header", http.StatusUnauthorized)
                return
            }

            // Проверяем формат: "Bearer <token>"
            parts := strings.Split(authHeader, " ")
            if len(parts) != 2 || parts[0] != "Bearer" {
                http.Error(w, "invalid authorization header", http.StatusUnauthorized)
                return
            }

            tokenString := parts[1]

            // Валидируем JWT токен
            token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
                return []byte(jwtSecret), nil
            })

            if err != nil || !token.Valid {
                http.Error(w, "invalid token", http.StatusUnauthorized)
                return
            }

            // Извлекаем claims и добавляем в context
            if claims, ok := token.Claims.(jwt.MapClaims); ok {
                userID := claims["user_id"].(string)
                // Добавляем userID в context для использования в handlers
                ctx := context.WithValue(r.Context(), "user_id", userID)
                r = r.WithContext(ctx)
            }

            // Вызываем следующий handler
            next.ServeHTTP(w, r)
        })
    }
}

// --- Response Writer wrapper для логирования status code ---

// responseWriter оборачивает http.ResponseWriter чтобы перехватить status code
type responseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.statusCode = code
    rw.ResponseWriter.WriteHeader(code)
}

// DetailedLogger - расширенное логирование с status code
func DetailedLogger(logger *zap.Logger) Middleware {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()

            // Оборачиваем ResponseWriter
            wrapped := &responseWriter{
                ResponseWriter: w,
                statusCode:     http.StatusOK, // дефолтный статус
            }

            next.ServeHTTP(wrapped, r)

            // Structured logging с Zap
            logger.Info("HTTP request",
                zap.String("method", r.Method),
                zap.String("path", r.URL.Path),
                zap.Int("status", wrapped.statusCode),
                zap.Duration("duration", time.Since(start)),
                zap.String("remote_addr", r.RemoteAddr),
            )
        })
    }
}

// --- Chain - композиция middleware ---

// Chain применяет middleware в указанном порядке
func Chain(middlewares ...Middleware) Middleware {
    return func(final http.Handler) http.Handler {
        // Применяем middleware в обратном порядке
        // чтобы первый middleware был внешним
        for i := len(middlewares) - 1; i >= 0; i-- {
            final = middlewares[i](final)
        }
        return final
    }
}

// --- Использование ---

func main() {
    mux := http.NewServeMux()

    // Обработчик
    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Извлекаем user_id из context (добавлен Auth middleware)
        userID := r.Context().Value("user_id").(string)
        fmt.Fprintf(w, "Hello, user %s", userID)
    })

    // Применяем middleware
    mux.Handle("/api/protected", Chain(
        Logger,                                    // 1. Логируем
        CORS([]string{"https://example.com"}),   // 2. CORS
        Auth("my-secret-key"),                   // 3. Аутентификация
    )(handler))

    // Публичный endpoint без аутентификации
    publicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "Public endpoint")
    })

    mux.Handle("/api/public", Chain(
        Logger,
        CORS([]string{"*"}),
    )(publicHandler))

    http.ListenAndServe(":8080", mux)
}
```

**Порядок выполнения:**
```
Request → Logger → CORS → Auth → Handler → Auth → CORS → Logger → Response
```

---

## 👷 4. Worker Pool Pattern

**Назначение:** Ограничение количества одновременно выполняемых задач.

**Когда использовать:**
- Обработка большого количества задач
- Ограничение нагрузки на систему
- Обработка файлов, API requests, database queries

### Пример реализации

```go
package workerpool

import (
    "context"
    "fmt"
    "sync"
)

// Task - задача для выполнения
type Task struct {
    ID   int
    Data interface{}
}

// Result - результат выполнения задачи
type Result struct {
    TaskID int
    Output interface{}
    Error  error
}

// WorkerPool - пул воркеров
type WorkerPool struct {
    numWorkers int
    tasks      chan Task
    results    chan Result
    wg         sync.WaitGroup
}

// NewWorkerPool создает новый worker pool
func NewWorkerPool(numWorkers int) *WorkerPool {
    return &WorkerPool{
        numWorkers: numWorkers,
        tasks:      make(chan Task, 100),   // Буферизованный канал для задач
        results:    make(chan Result, 100), // Буферизованный канал для результатов
    }
}

// Start запускает воркеры
func (wp *WorkerPool) Start(ctx context.Context) {
    // Запускаем numWorkers горутин
    for i := 0; i < wp.numWorkers; i++ {
        wp.wg.Add(1)
        go wp.worker(ctx, i)
    }
}

// worker - горутина, которая обрабатывает задачи
func (wp *WorkerPool) worker(ctx context.Context, id int) {
    defer wp.wg.Done()

    fmt.Printf("Worker %d started\n", id)

    // Цикл обработки задач
    for {
        select {
        case task, ok := <-wp.tasks:
            // Канал закрыт и пуст
            if !ok {
                fmt.Printf("Worker %d finished\n", id)
                return
            }

            // Обрабатываем задачу
            fmt.Printf("Worker %d processing task %d\n", id, task.ID)
            result := wp.processTask(task)
            wp.results <- result

        case <-ctx.Done():
            // Context отменен - завершаем работу
            fmt.Printf("Worker %d cancelled\n", id)
            return
        }
    }
}

// processTask - обработка задачи (пример)
func (wp *WorkerPool) processTask(task Task) Result {
    // Здесь ваша логика обработки
    // Например: запрос к API, обработка файла, query к БД

    // Симулируем работу
    time.Sleep(100 * time.Millisecond)

    // Возвращаем результат
    return Result{
        TaskID: task.ID,
        Output: fmt.Sprintf("Processed: %v", task.Data),
        Error:  nil,
    }
}

// Submit отправляет задачу в пул
func (wp *WorkerPool) Submit(task Task) {
    wp.tasks <- task
}

// Stop останавливает пул (graceful shutdown)
func (wp *WorkerPool) Stop() {
    // Закрываем канал задач (воркеры завершатся после обработки оставшихся задач)
    close(wp.tasks)

    // Ждем завершения всех воркеров
    wp.wg.Wait()

    // Закрываем канал результатов
    close(wp.results)
}

// Results возвращает канал результатов
func (wp *WorkerPool) Results() <-chan Result {
    return wp.results
}

// --- Использование ---

func main() {
    ctx := context.Background()

    // Создаем пул с 5 воркерами
    pool := NewWorkerPool(5)

    // Запускаем воркеры
    pool.Start(ctx)

    // Горутина для отправки задач
    go func() {
        for i := 0; i < 20; i++ {
            pool.Submit(Task{
                ID:   i,
                Data: fmt.Sprintf("Task %d", i),
            })
        }
        // После отправки всех задач останавливаем пул
        pool.Stop()
    }()

    // Обрабатываем результаты
    for result := range pool.Results() {
        if result.Error != nil {
            fmt.Printf("Task %d failed: %v\n", result.TaskID, result.Error)
        } else {
            fmt.Printf("Task %d completed: %v\n", result.TaskID, result.Output)
        }
    }

    fmt.Println("All tasks completed")
}

// --- Вариант с обработчиком задач ---

// WorkerFunc - функция для обработки задачи
type WorkerFunc func(task Task) Result

// AdvancedWorkerPool - пул с кастомным обработчиком
type AdvancedWorkerPool struct {
    numWorkers int
    workerFunc WorkerFunc
    tasks      chan Task
    results    chan Result
    wg         sync.WaitGroup
}

func NewAdvancedWorkerPool(numWorkers int, workerFunc WorkerFunc) *AdvancedWorkerPool {
    return &AdvancedWorkerPool{
        numWorkers: numWorkers,
        workerFunc: workerFunc,
        tasks:      make(chan Task, 100),
        results:    make(chan Result, 100),
    }
}

func (wp *AdvancedWorkerPool) worker(ctx context.Context) {
    defer wp.wg.Done()

    for {
        select {
        case task, ok := <-wp.tasks:
            if !ok {
                return
            }
            // Используем переданную функцию обработки
            result := wp.workerFunc(task)
            wp.results <- result

        case <-ctx.Done():
            return
        }
    }
}

// Пример использования с кастомным обработчиком:
func ExampleAdvancedPool() {
    // Определяем как обрабатывать задачи
    processFunc := func(task Task) Result {
        // Кастомная логика
        time.Sleep(50 * time.Millisecond)
        return Result{
            TaskID: task.ID,
            Output: strings.ToUpper(task.Data.(string)),
            Error:  nil,
        }
    }

    pool := NewAdvancedWorkerPool(3, processFunc)
    // ... использование как в примере выше
}
```

**Преимущества:**
- ✅ Контроль количества одновременных операций
- ✅ Graceful shutdown
- ✅ Обработка результатов в отдельном канале
- ✅ Cancellation через context

---

## 🔄 5. Pipeline Pattern

**Назначение:** Обработка данных через последовательность этапов.

**Когда использовать:**
- Многоэтапная обработка данных
- Stream processing
- ETL операции (Extract, Transform, Load)

### Пример реализации

```go
package pipeline

import (
    "context"
    "fmt"
)

// --- Stage Functions ---

// generator создает канал и отправляет в него числа
func generator(ctx context.Context, nums ...int) <-chan int {
    out := make(chan int)

    go func() {
        defer close(out) // Важно! Закрываем канал после завершения

        for _, n := range nums {
            select {
            case out <- n:     // Отправляем число
            case <-ctx.Done(): // Cancellation
                return
            }
        }
    }()

    return out
}

// square возводит числа в квадрат
func square(ctx context.Context, in <-chan int) <-chan int {
    out := make(chan int)

    go func() {
        defer close(out)

        for n := range in { // Читаем из входного канала
            select {
            case out <- n * n:
            case <-ctx.Done():
                return
            }
        }
    }()

    return out
}

// filter фильтрует четные числа
func filter(ctx context.Context, in <-chan int) <-chan int {
    out := make(chan int)

    go func() {
        defer close(out)

        for n := range in {
            if n%2 == 0 { // Пропускаем только четные
                select {
                case out <- n:
                case <-ctx.Done():
                    return
                }
            }
        }
    }()

    return out
}

// multiply умножает на константу
func multiply(ctx context.Context, in <-chan int, factor int) <-chan int {
    out := make(chan int)

    go func() {
        defer close(out)

        for n := range in {
            select {
            case out <- n * factor:
            case <-ctx.Done():
                return
            }
        }
    }()

    return out
}

// --- Fan-Out / Fan-In ---

// fanOut запускает несколько воркеров для обработки одного канала
func fanOut(ctx context.Context, in <-chan int, workers int, process func(int) int) []<-chan int {
    channels := make([]<-chan int, workers)

    for i := 0; i < workers; i++ {
        channels[i] = worker(ctx, in, process)
    }

    return channels
}

func worker(ctx context.Context, in <-chan int, process func(int) int) <-chan int {
    out := make(chan int)

    go func() {
        defer close(out)

        for n := range in {
            result := process(n)
            select {
            case out <- result:
            case <-ctx.Done():
                return
            }
        }
    }()

    return out
}

// fanIn объединяет несколько каналов в один
func fanIn(ctx context.Context, channels ...<-chan int) <-chan int {
    out := make(chan int)
    var wg sync.WaitGroup

    // Для каждого канала запускаем горутину
    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()

            for n := range c {
                select {
                case out <- n:
                case <-ctx.Done():
                    return
                }
            }
        }(ch)
    }

    // Закрываем выходной канал когда все горутины завершатся
    go func() {
        wg.Wait()
        close(out)
    }()

    return out
}

// --- Использование ---

func main() {
    ctx := context.Background()

    // Простой pipeline
    nums := generator(ctx, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10)
    squared := square(ctx, nums)
    filtered := filter(ctx, squared)
    result := multiply(ctx, filtered, 2)

    // Читаем результаты
    for n := range result {
        fmt.Println(n) // Выведет: 8, 32, 72, 128, 200
    }

    // Fan-Out / Fan-In pipeline
    nums2 := generator(ctx, 1, 2, 3, 4, 5, 6, 7, 8)

    // Запускаем 3 воркера для параллельной обработки
    workers := fanOut(ctx, nums2, 3, func(n int) int {
        time.Sleep(100 * time.Millisecond) // Симуляция тяжелой работы
        return n * n
    })

    // Объединяем результаты
    merged := fanIn(ctx, workers...)

    for n := range merged {
        fmt.Println(n)
    }
}

// --- Composable Pipeline Builder ---

// Pipeline - builder для композиции этапов
type Pipeline struct {
    stages []func(context.Context, <-chan int) <-chan int
}

func NewPipeline() *Pipeline {
    return &Pipeline{}
}

func (p *Pipeline) Add(stage func(context.Context, <-chan int) <-chan int) *Pipeline {
    p.stages = append(p.stages, stage)
    return p
}

func (p *Pipeline) Execute(ctx context.Context, input <-chan int) <-chan int {
    out := input
    for _, stage := range p.stages {
        out = stage(ctx, out)
    }
    return out
}

// Использование с builder:
func ExamplePipelineBuilder() {
    ctx := context.Background()
    nums := generator(ctx, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10)

    pipeline := NewPipeline().
        Add(square).
        Add(filter).
        Add(func(ctx context.Context, in <-chan int) <-chan int {
            return multiply(ctx, in, 2)
        })

    result := pipeline.Execute(ctx, nums)

    for n := range result {
        fmt.Println(n)
    }
}
```

**Ключевые концепции:**
- **Каналы** как pipes между этапами
- **Cancellation** через context
- **Fan-Out** для параллельной обработки
- **Fan-In** для объединения результатов

---

## 🔒 6. Singleton Pattern (sync.Once)

**Назначение:** Гарантировать единственный экземпляр структуры.

**Когда использовать:**
- Database connection pool
- Конфигурация приложения
- Логгер
- Cache

### Пример реализации

```go
package config

import (
    "sync"
)

// Config - конфигурация приложения
type Config struct {
    DatabaseURL string
    APIKey      string
    Port        int
}

var (
    instance *Config    // единственный экземпляр
    once     sync.Once // гарантирует однократное выполнение
)

// GetConfig возвращает singleton instance
func GetConfig() *Config {
    // once.Do выполнится только один раз, даже если вызвать из нескольких goroutines
    once.Do(func() {
        instance = &Config{
            DatabaseURL: loadFromEnv("DATABASE_URL"),
            APIKey:      loadFromEnv("API_KEY"),
            Port:        loadIntFromEnv("PORT", 8080),
        }
    })

    return instance
}

// --- Database Connection Pool Singleton ---

var (
    db     *gorm.DB
    dbOnce sync.Once
)

func GetDB() *gorm.DB {
    dbOnce.Do(func() {
        var err error
        db, err = gorm.Open(postgres.Open(GetConfig().DatabaseURL), &gorm.Config{})
        if err != nil {
            log.Fatal("Failed to connect to database:", err)
        }
    })

    return db
}

// --- Logger Singleton ---

var (
    logger     *zap.Logger
    loggerOnce sync.Once
)

func GetLogger() *zap.Logger {
    loggerOnce.Do(func() {
        var err error
        logger, err = zap.NewProduction()
        if err != nil {
            log.Fatal("Failed to create logger:", err)
        }
    })

    return logger
}
```

**Преимущества sync.Once:**
- ✅ Thread-safe (безопасно для конкурентного доступа)
- ✅ Ленивая инициализация
- ✅ Простота использования

---

## 🏭 7. Factory Pattern

**Назначение:** Создание объектов без указания конкретного класса.

```go
package notification

// Notifier - интерфейс для отправки уведомлений
type Notifier interface {
    Send(message string) error
}

// EmailNotifier - отправка email
type EmailNotifier struct {
    smtpServer string
}

func (e *EmailNotifier) Send(message string) error {
    // Отправка email
    return nil
}

// SMSNotifier - отправка SMS
type SMSNotifier struct {
    apiKey string
}

func (s *SMSNotifier) Send(message string) error {
    // Отправка SMS
    return nil
}

// PushNotifier - push уведомления
type PushNotifier struct {
    fcmToken string
}

func (p *PushNotifier) Send(message string) error {
    // Отправка push
    return nil
}

// NotifierFactory создает нужный тип Notifier
func NotifierFactory(notifierType string) (Notifier, error) {
    switch notifierType {
    case "email":
        return &EmailNotifier{smtpServer: "smtp.example.com"}, nil
    case "sms":
        return &SMSNotifier{apiKey: "api-key"}, nil
    case "push":
        return &PushNotifier{fcmToken: "fcm-token"}, nil
    default:
        return nil, fmt.Errorf("unknown notifier type: %s", notifierType)
    }
}

// Использование:
func ExampleFactory() {
    notifier, err := NotifierFactory("email")
    if err != nil {
        log.Fatal(err)
    }

    notifier.Send("Hello, World!")
}
```

---

## 🔨 8. Builder Pattern

**Назначение:** Пошаговое создание сложных объектов.

```go
package model

// User - сложная структура с множеством полей
type User struct {
    id        string
    email     string
    firstName string
    lastName  string
    age       int
    address   string
    phone     string
    verified  bool
}

// UserBuilder - builder для User
type UserBuilder struct {
    user *User
}

func NewUserBuilder() *UserBuilder {
    return &UserBuilder{
        user: &User{},
    }
}

func (b *UserBuilder) ID(id string) *UserBuilder {
    b.user.id = id
    return b
}

func (b *UserBuilder) Email(email string) *UserBuilder {
    b.user.email = email
    return b
}

func (b *UserBuilder) FirstName(firstName string) *UserBuilder {
    b.user.firstName = firstName
    return b
}

func (b *UserBuilder) LastName(lastName string) *UserBuilder {
    b.user.lastName = lastName
    return b
}

func (b *UserBuilder) Age(age int) *UserBuilder {
    b.user.age = age
    return b
}

func (b *UserBuilder) Address(address string) *UserBuilder {
    b.user.address = address
    return b
}

func (b *UserBuilder) Verified(verified bool) *UserBuilder {
    b.user.verified = verified
    return b
}

func (b *UserBuilder) Build() (*User, error) {
    // Валидация перед созданием
    if b.user.email == "" {
        return nil, errors.New("email is required")
    }
    return b.user, nil
}

// Использование:
user, err := NewUserBuilder().
    ID("123").
    Email("john@example.com").
    FirstName("John").
    LastName("Doe").
    Age(30).
    Verified(true).
    Build()
```

---

## 📚 Резюме

| Паттерн | Когда использовать | Ключевые концепции |
|---------|-------------------|-------------------|
| Repository | Абстракция данных | Interface, DI |
| Functional Options | Конфигурация | Variadic functions |
| Middleware | HTTP обработка | Function wrapping |
| Worker Pool | Параллельные задачи | Goroutines, channels |
| Pipeline | Stream processing | Channels, composition |
| Singleton | Единственный экземпляр | sync.Once |
| Factory | Создание объектов | Interface, switch |
| Builder | Сложная инициализация | Method chaining |

**Следующий шаг:** Изучите [вопросы для собеседований](./interview-questions.md)
