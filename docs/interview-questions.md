# 🎤 Вопросы для подготовки к собеседованиям

> Comprehensive список вопросов с подробными ответами для техн ических интервью

---

## 📋 Содержание

1. [Go Language](#-go-language)
2. [Concurrency](#-concurrency)
3. [Clean Architecture & DDD](#-clean-architecture--ddd)
4. [Database & SQL](#-database--sql)
5. [System Design](#-system-design)
6. [HTTP & REST API](#-http--rest-api)
7. [Microservices](#-microservices)
8. [Testing](#-testing)
9. [DevOps & Deployment](#-devops--deployment)
10. [Behavioral Questions](#-behavioral-questions)

---

## 🔤 Go Language

### 1. Чем отличается slice от array?

**Ответ:**

- **Array** - фиксированный размер, value type
  ```go
  var arr [5]int // размер - часть типа
  ```
- **Slice** - динамический размер, reference type (указывает на underlying array)
  ```go
  var slice []int // размер не указан
  ```

**Ключевые различия:**
- Array передается по значению (копируется)
- Slice передается по ссылке (передается header: pointer, length, capacity)
- Нельзя изменить размер array, но можно у slice (через append)

**Пример:**
```go
// Array
arr1 := [3]int{1, 2, 3}
arr2 := arr1    // копируется весь массив
arr2[0] = 999
fmt.Println(arr1[0]) // 1 (не изменился)

// Slice
slice1 := []int{1, 2, 3}
slice2 := slice1 // копируется только header (pointer, len, cap)
slice2[0] = 999
fmt.Println(slice1[0]) // 999 (изменился!)
```

---

### 2. Что такое rune и когда его использовать?

**Ответ:**

`rune` - это алиас для `int32`, представляет Unicode code point.

**Когда использовать:**
- При работе с Unicode символами (emoji, кириллица, иероглифы)
- Когда нужно итерироваться по символам, а не по байтам

**Пример:**
```go
s := "Привет" // 12 байт (кириллица - 2 байта на символ)

// Итерация по байтам
fmt.Println(len(s)) // 12

// Итерация по runes (символам)
for i, r := range s {
    fmt.Printf("%d: %c\n", i, r)
}
// Output:
// 0: П
// 2: р
// 4: и
// 6: в
// 8: е
// 10: т
```

---

### 3. В чем разница между `new` и `make`?

**Ответ:**

- **`new(T)`** - выделяет память, возвращает `*T` (указатель), заполняет zero values
  - Используется для любых типов
  - Не инициализирует структуру

- **`make(T, args)`** - создает и инициализирует slices, maps, channels
  - Возвращает `T`, а не `*T`
  - Только для: slice, map, channel

**Пример:**
```go
// new - возвращает указатель на zero value
p := new(int)    // p - *int, *p = 0
s := new([]int)  // s - *[]int, *s = nil (не можем использовать!)

// make - инициализирует и возвращает готовую структуру
slice := make([]int, 5)    // slice длиной 5, можно использовать сразу
m := make(map[string]int)  // пустая map, можно добавлять элементы
ch := make(chan int)       // канал готов к использованию
```

---

### 4. Чем отличается value receiver от pointer receiver?

**Ответ:**

```go
type Counter struct {
    count int
}

// Value receiver - получает копию
func (c Counter) IncrementByValue() {
    c.count++ // изменяет КОПИЮ, не оригинал
}

// Pointer receiver - получает указатель
func (c *Counter) IncrementByPointer() {
    c.count++ // изменяет оригинал
}
```

**Когда использовать pointer receiver:**
- ✅ Метод изменяет структуру
- ✅ Структура большая (избегаем копирования)
- ✅ Если хотя бы один метод использует pointer receiver, используйте везде (консистентность)

**Когда использовать value receiver:**
- ✅ Метод не изменяет структуру
- ✅ Структура маленькая (int, string, etc.)
- ✅ Хотите immutability

---

### 5. Как работает defer?

**Ответ:**

`defer` откладывает выполнение функции до момента выхода из окружающей функции.

**Ключевые особенности:**
1. Выполняется в LIFO порядке (последний defer выполняется первым)
2. Аргументы вычисляются сразу, выполнение откладывается
3. Выполняется даже при panic

**Пример:**
```go
func example() {
    defer fmt.Println("1")
    defer fmt.Println("2")
    defer fmt.Println("3")
    fmt.Println("function body")
}
// Output:
// function body
// 3
// 2
// 1

// Аргументы вычисляются сразу:
func example2() {
    x := 10
    defer fmt.Println(x) // x = 10 (вычисляется сейчас)
    x = 20
}
// Output: 10 (не 20!)

// Типичное использование:
func readFile(filename string) error {
    file, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer file.Close() // Закроется автоматически

    // Работа с файлом...
    return nil
}
```

---

### 6. Что такое interface{} (empty interface)?

**Ответ:**

`interface{}` (или `any` в Go 1.18+) - интерфейс без методов, может хранить значение любого типа.

**Использование:**
```go
var i interface{}

i = 42
i = "hello"
i = struct{ Name string }{"Alice"}

// Type assertion
str := i.(string) // panic если i не string!
str, ok := i.(string) // безопасный вариант (ok = false если не string)

// Type switch
switch v := i.(type) {
case int:
    fmt.Println("Integer:", v)
case string:
    fmt.Println("String:", v)
default:
    fmt.Println("Unknown type")
}
```

**Когда НЕ использовать:**
- ❌ Когда можно использовать generic types (Go 1.18+)
- ❌ Когда знаете конкретный тип
- ❌ Для type-safe API

---

### 7. Как правильно обрабатывать ошибки в Go?

**Ответ:**

**Базовая обработка:**
```go
result, err := someFunction()
if err != nil {
    return err // или обработать
}
```

**Создание ошибок:**
```go
// Простая ошибка
err := errors.New("something went wrong")

// Форматированная ошибка
err := fmt.Errorf("user %s not found", username)

// Wrapping (Go 1.13+)
err := fmt.Errorf("failed to read file: %w", originalErr)
```

**Проверка типа ошибки:**
```go
// errors.Is - проверка на конкретную ошибку
if errors.Is(err, ErrNotFound) {
    // обработка not found
}

// errors.As - извлечение конкретного типа
var validationErr *ValidationError
if errors.As(err, &validationErr) {
    fmt.Println("Field:", validationErr.Field)
}
```

**Best practices:**
- ✅ Всегда проверяйте ошибки
- ✅ Оборачивайте ошибки с контекстом (`%w`)
- ✅ Возвращайте ошибки как последнее значение
- ✅ Не игнорируйте ошибки (не используйте `_`)

---

## 🚀 Concurrency

### 1. В чем разница между concurrency и parallelism?

**Ответ:**

- **Concurrency** (конкурентность) - композиция независимо выполняемых задач
  - "Dealing with lots of things at once"
  - Может работать на одном ядре (time-sharing)

- **Parallelism** (параллелизм) - одновременное выполнение задач
  - "Doing lots of things at once"
  - Требует несколько ядер

**Пример:**
```go
// Concurrent, но не обязательно parallel
go task1()
go task2()
// Goroutines могут выполняться на одном ядре по очереди

// Настройка параллелизма
runtime.GOMAXPROCS(4) // использовать 4 ядра
```

---

### 2. Как работают channels? Чем отличается буферизованный от небуферизованного?

**Ответ:**

**Небуферизованный channel:**
- Отправка блокируется до получения
- Получение блокируется до отправки
- Синхронизация (отправитель и получатель встречаются)

```go
ch := make(chan int) // небуферизованный

go func() {
    ch <- 42 // блокируется до получения
}()

value := <-ch // получаем 42
```

**Буферизованный channel:**
- Отправка блокируется только когда буфер полон
- Получение блокируется только когда буфер пуст

```go
ch := make(chan int, 3) // буфер на 3 элемента

ch <- 1 // не блокируется
ch <- 2 // не блокируется
ch <- 3 // не блокируется
ch <- 4 // БЛОКИРУЕТСЯ (буфер полон)

value := <-ch // получаем 1, освобождаем место
ch <- 4       // теперь можем отправить
```

**Когда использовать:**
- Небуферизованный - когда нужна синхронизация
- Буферизованный - когда известно количество элементов или нужна асинхронность

---

### 3. Что такое race condition и как его избежать?

**Ответ:**

**Race condition** - ситуация когда несколько goroutines одновременно читают и пишут в одну переменную.

**Пример проблемы:**
```go
var counter int

for i := 0; i < 1000; i++ {
    go func() {
        counter++ // НЕ thread-safe!
    }()
}

time.Sleep(1 * time.Second)
fmt.Println(counter) // Не обязательно 1000!
```

**Решения:**

**1. Mutex:**
```go
var (
    counter int
    mu      sync.Mutex
)

func increment() {
    mu.Lock()
    defer mu.Unlock()
    counter++
}
```

**2. Atomic operations:**
```go
var counter int64

func increment() {
    atomic.AddInt64(&counter, 1)
}
```

**3. Channels:**
```go
counterChan := make(chan int)

go func() {
    count := 0
    for range counterChan {
        count++
    }
}()

// Отправка вместо прямого изменения
counterChan <- 1
```

**Обнаружение:**
```bash
go run -race main.go # запуск с race detector
```

---

### 4. Объясните select statement

**Ответ:**

`select` позволяет ожидать несколько channel операций одновременно.

**Пример:**
```go
select {
case msg := <-ch1:
    fmt.Println("Received from ch1:", msg)
case msg := <-ch2:
    fmt.Println("Received from ch2:", msg)
case ch3 <- value:
    fmt.Println("Sent to ch3")
case <-time.After(1 * time.Second):
    fmt.Println("Timeout")
default:
    fmt.Println("No communication ready")
}
```

**Особенности:**
- Если несколько case готовы, выбирается случайно
- `default` выполняется если ни один case не готов
- Без `default` блокируется до готовности case

**Типичные паттерны:**
```go
// Timeout
select {
case result := <-ch:
    // обработка результата
case <-time.After(5 * time.Second):
    return errors.New("timeout")
}

// Cancellation
select {
case result := <-resultCh:
    return result
case <-ctx.Done():
    return ctx.Err()
}
```

---

### 5. Что такое Context и зачем он нужен?

**Ответ:**

`context.Context` используется для передачи deadlines, cancellation signals, и request-scoped values.

**Основные типы:**
```go
// Базовый context (никогда не отменяется)
ctx := context.Background()
ctx := context.TODO() // когда не знаете какой использовать

// Context с cancellation
ctx, cancel := context.WithCancel(parent)
defer cancel() // важно вызвать!

// Context с timeout
ctx, cancel := context.WithTimeout(parent, 5*time.Second)
defer cancel()

// Context с deadline
ctx, cancel := context.WithDeadline(parent, time.Now().Add(10*time.Second))
defer cancel()

// Context с value
ctx := context.WithValue(parent, "user_id", "123")
```

**Использование:**
```go
func processRequest(ctx context.Context) error {
    // Проверка cancellation
    select {
    case <-ctx.Done():
        return ctx.Err() // context.Canceled или context.DeadlineExceeded
    default:
    }

    // Передача в другие функции
    result, err := database.Query(ctx, "SELECT ...")
    if err != nil {
        return err
    }

    return nil
}

// Вызов с timeout
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

err := processRequest(ctx)
```

**Best practices:**
- ✅ Передавайте context как первый параметр
- ✅ Не храните context в структурах
- ✅ Всегда вызывайте cancel функцию
- ✅ Context должен быть передан через всю call chain

---

## 🏗 Clean Architecture & DDD

### 1. Объясните Clean Architecture. Какие слои и зависимости между ними?

**Ответ:**

**4 слоя (от внешнего к внутреннему):**

1. **Presentation Layer** (Infrastructure)
   - HTTP handlers, gRPC servers
   - CLI interfaces
   - Зависит от: Application Layer

2. **Application Layer** (Use Cases)
   - Бизнес-логика приложения
   - Services, Use Cases
   - Зависит от: Domain Layer

3. **Domain Layer** (Entities)
   - Доменные модели (Entities, Value Objects)
   - Бизнес-правила
   - НЕ зависит ни от чего!

4. **Infrastructure Layer**
   - Реализация репозиториев
   - Database, External APIs
   - Зависит от: Domain Layer (через интерфейсы)

**Dependency Rule:**
```
Presentation → Application → Domain ← Infrastructure
```

Внешние слои зависят от внутренних, но НЕ наоборот!

**Пример:**
```go
// Domain Layer - интерфейс
type UserRepository interface {
    Create(ctx context.Context, user *User) error
}

// Infrastructure Layer - реализация
type PostgresUserRepository struct { ... }

// Application Layer - использование
type UserService struct {
    repo UserRepository // зависит от интерфейса, не от реализации!
}
```

---

### 2. Что такое Repository Pattern и зачем он нужен?

**Ответ:**

**Repository Pattern** абстрагирует доступ к данным от бизнес-логики.

**Преимущества:**
- ✅ Domain layer не зависит от деталей БД
- ✅ Легко тестировать (можно создать mock)
- ✅ Легко заменить источник данных (PostgreSQL → MongoDB)
- ✅ Переиспользование query логики

**Структура:**
```go
// Интерфейс в domain layer
type UserRepository interface {
    GetByID(ctx context.Context, id string) (*User, error)
    Create(ctx context.Context, user *User) error
}

// Реализация в infrastructure layer
type PostgresUserRepository struct {
    db *gorm.DB
}

// Service использует интерфейс
type UserService struct {
    repo UserRepository
}
```

---

### 3. Чем отличается Entity от Value Object?

**Ответ:**

**Entity:**
- Имеет уникальный ID
- Имеет жизненный цикл
- Equality по ID

```go
type User struct {
    ID    string // уникальный идентификатор
    Email string
    Name  string
}

// Два User с одинаковым ID - это один и тот же пользователь
```

**Value Object:**
- НЕ имеет ID
- Immutable (неизменяемый)
- Equality по значениям всех полей

```go
type Money struct {
    Amount   float64
    Currency string
}

// Два Money{100, "USD"} - это одно и то же значение
// Не важно кто создал, важны значения
```

---

### 4. Что такое Dependency Injection и как его реализовать в Go?

**Ответ:**

**DI** - передача зависимостей извне, а не создание внутри.

**Плохо (tight coupling):**
```go
type UserService struct {}

func NewUserService() *UserService {
    // Создаем зависимость внутри!
    repo := NewPostgresUserRepository()
    return &UserService{repo: repo}
}
```

**Хорошо (Dependency Injection):**
```go
type UserService struct {
    repo UserRepository // зависит от интерфейса
}

// Зависимости передаются через конструктор
func NewUserService(repo UserRepository) *UserService {
    return &UserService{repo: repo}
}

// Использование:
repo := NewPostgresUserRepository(db)
service := NewUserService(repo) // inject dependency
```

**Преимущества:**
- ✅ Тестируемость (можем передать mock)
- ✅ Гибкость (легко заменить реализацию)
- ✅ Явные зависимости

---

## 🗄 Database & SQL

### 1. Что такое N+1 problem и как его решить?

**Ответ:**

**Проблема:** Выполнение 1 запроса для получения списка + N запросов для связанных данных.

**Пример проблемы:**
```go
// 1 запрос: получить всех пользователей
users, _ := db.Find(&users).Error

// N запросов: для каждого пользователя получить посты
for _, user := range users {
    db.Where("user_id = ?", user.ID).Find(&user.Posts) // N запросов!
}
// Итого: 1 + N запросов (если 100 пользователей = 101 запрос!)
```

**Решение: Eager Loading (GORM Preload):**
```go
// 2 запроса вместо N+1
db.Preload("Posts").Find(&users)
// 1 запрос для users
// 1 запрос для всех posts (с WHERE user_id IN (...))
```

**Решение: JOIN:**
```go
db.Joins("LEFT JOIN posts ON posts.user_id = users.id").Find(&users)
// 1 запрос с JOIN
```

---

### 2. Когда использовать транзакции?

**Ответ:**

**Используйте транзакции когда:**
- ✅ Несколько операций должны выполниться атомарно (все или ничего)
- ✅ Нужна консистентность данных
- ✅ Перевод денег, создание заказа с несколькими записями

**Пример:**
```go
// Перевод денег между счетами
err := db.Transaction(func(tx *gorm.DB) error {
    // Списываем с первого счета
    if err := tx.Model(&Account{}).
        Where("id = ?", fromID).
        Update("balance", gorm.Expr("balance - ?", amount)).Error; err != nil {
        return err // rollback
    }

    // Зачисляем на второй счет
    if err := tx.Model(&Account{}).
        Where("id = ?", toID).
        Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
        return err // rollback
    }

    return nil // commit
})
```

---

### 3. Что такое индексы и когда их использовать?

**Ответ:**

**Индекс** - структура данных, ускоряющая поиск по столбцу.

**Когда использовать:**
- ✅ Столбец часто используется в WHERE
- ✅ Столбец используется в JOIN
- ✅ Столбец используется для сортировки (ORDER BY)
- ✅ Уникальные значения (UNIQUE index)

**Когда НЕ использовать:**
- ❌ Столбец редко используется в запросах
- ❌ Маленькая таблица
- ❌ Столбец часто обновляется (индекс замедляет UPDATE/INSERT)

**Пример:**
```go
type User struct {
    ID    string `gorm:"primaryKey"`
    Email string `gorm:"uniqueIndex"` // уникальный индекс
    Name  string `gorm:"index"`       // обычный индекс
}
```

---

## 🌐 System Design

### 1. Как бы вы спроектировали систему для URL shortener (bit.ly)?

**Ответ:**

**Требования:**
- Сократить длинный URL → короткий код (abc123)
- Redirect с короткого на длинный

**API:**
```
POST /api/shorten
{
  "url": "https://very-long-url.com/..."
}
→ { "short_code": "abc123" }

GET /{short_code}
→ 302 Redirect to original URL
```

**Database Schema:**
```sql
CREATE TABLE urls (
    short_code VARCHAR(10) PRIMARY KEY,
    original_url TEXT NOT NULL,
    created_at TIMESTAMP,
    clicks INT DEFAULT 0
);

CREATE INDEX idx_original_url ON urls(original_url);
```

**Генерация short_code:**
- Base62 encoding (a-z, A-Z, 0-9) = 62^6 = 56 billion комбинаций
- Hash function (MD5) + взять первые 6 символов
- Проверка на collision

**Масштабирование:**
- Caching (Redis) для популярных URL
- Database sharding по short_code
- CDN для редиректов

---

### 2. Как обеспечить high availability системы?

**Ответ:**

**1. Redundancy (избыточность):**
- Несколько экземпляров каждого сервиса
- Load balancer распределяет нагрузку
- Auto-scaling при увеличении нагрузки

**2. Database:**
- Master-Slave replication
- Multi-AZ deployment
- Automatic failover

**3. Monitoring & Alerts:**
- Health checks
- Metrics (CPU, memory, latency)
- Alerts при проблемах

**4. Graceful degradation:**
- Circuit breaker pattern
- Fallback responses
- Queue для retry

---

## 📊 HTTP & REST API

### 1. Какие HTTP статус коды использовать?

**Ответ:**

**2xx Success:**
- `200 OK` - успешный GET/PUT/PATCH
- `201 Created` - успешный POST (создание ресурса)
- `204 No Content` - успешный DELETE

**4xx Client Error:**
- `400 Bad Request` - невалидный request
- `401 Unauthorized` - не аутентифицирован
- `403 Forbidden` - аутентифицирован, но нет прав
- `404 Not Found` - ресурс не найден
- `409 Conflict` - конфликт (например, email уже существует)
- `422 Unprocessable Entity` - validation error

**5xx Server Error:**
- `500 Internal Server Error` - ошибка сервера
- `503 Service Unavailable` - сервис временно недоступен

---

### 2. Как реализовать пагинацию?

**Ответ:**

**Limit/Offset:**
```
GET /api/users?limit=20&offset=40
```

```go
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
    limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
    offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

    if limit == 0 {
        limit = 20 // default
    }

    var users []User
    db.Limit(limit).Offset(offset).Find(&users)

    // Response с мета-информацией
    response := map[string]interface{}{
        "data": users,
        "meta": map[string]int{
            "limit":  limit,
            "offset": offset,
            "total":  totalCount,
        },
    }

    json.NewEncoder(w).Encode(response)
}
```

---

## 🔧 Microservices

### 1. Когда использовать gRPC вместо REST?

**Ответ:**

**gRPC когда:**
- ✅ Service-to-service communication (internal)
- ✅ Нужна производительность (binary protocol)
- ✅ Streaming (server, client, bidirectional)
- ✅ Strong typing (Protocol Buffers)

**REST когда:**
- ✅ Public API (браузеры, мобильные приложения)
- ✅ Нужна простота и читаемость
- ✅ Caching через HTTP
- ✅ Широкая поддержка

---

## ✅ Testing

### 1. Как тестировать функции с database?

**Ответ:**

**1. Unit tests с mocks:**
```go
// Mock repository
mockRepo := &MockUserRepository{
    GetByIDFunc: func(ctx context.Context, id string) (*User, error) {
        return &User{ID: id, Email: "test@example.com"}, nil
    },
}

service := NewUserService(mockRepo)
user, err := service.GetUser(ctx, "123")
assert.NoError(t, err)
assert.Equal(t, "test@example.com", user.Email)
```

**2. Integration tests с testcontainers:**
```go
func TestIntegration(t *testing.T) {
    // Запускаем PostgreSQL в Docker
    container, _ := testcontainers.GenericContainer(...)
    defer container.Terminate(ctx)

    // Подключаемся к тестовой БД
    db, _ := gorm.Open(postgres.Open(connString))

    // Тестируем реальный репозиторий
    repo := NewPostgresUserRepository(db)
    // ...
}
```

---

## 🎭 Behavioral Questions

### 1. Расскажите о проекте, которым гордитесь

**Структура ответа (STAR):**
- **Situation:** Контекст (что за проект, какая была задача)
- **Task:** Ваша роль и ответственность
- **Action:** Что вы сделали
- **Result:** Результат и выводы

**Пример:**
"В рамках обучения Go я разработал Task Management System - REST API с чистой архитектурой. Это монолитное приложение с PostgreSQL, использующее Chi router, GORM, JWT authentication. Я реализовал все слои Clean Architecture, написал comprehensive тесты (unit + integration), настроил Docker Compose для локальной разработки. Проект помог мне глубоко понять Go идиомы, concurrency patterns, и архитектурные принципы."

---

### 2. Опишите сложную техническую проблему, которую решили

**Пример:**
"При разработке микросервисной системы столкнулся с проблемой N+1 queries при загрузке связанных данных. Изначально делали отдельный gRPC call для каждого связанного объекта, что приводило к большому количеству network requests. Решил проблему через batch loading - накапливаем IDs и делаем один gRPC call с batch запросом. Снизили количество requests в 10 раз и улучшили latency."

---

## 📚 Как использовать эти вопросы

**Подготовка:**
1. Прочитайте все вопросы
2. Попробуйте ответить самостоятельно (не глядя на ответы)
3. Сравните с ответами
4. Практикуйте ответы вслух

**Во время интервью:**
- Не бойтесь переспросить, если вопрос непонятен
- Думайте вслух - показывайте процесс мышления
- Приводите примеры из реальных проектов (ваших этапов!)
- Если не знаете ответа - честно скажите, предложите как бы искали информацию

**Помните:** На интервью оценивается не только знание ответов, но и способность рассуждать, решать проблемы, и коммуницировать!

**Удачи на интервью! 🚀**
