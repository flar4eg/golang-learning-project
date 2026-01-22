# 📋 Learning Roadmap: От нуля до готовности к собеседованиям

> Детальный план обучения Golang для backend разработчика

## 🎯 Общая информация

### Для кого этот roadmap?

**Целевая аудитория:**
- Backend разработчики с опытом .NET, PHP, Java, Python, Node.js
- Знакомы с ООП, паттернами проектирования, SQL
- Понимают основы HTTP, REST API, архитектуры приложений
- Хотят освоить Go и подготовиться к собеседованиям

**Предполагаемый уровень:**
- ✅ Знаете что такое HTTP методы (GET, POST, PUT, DELETE)
- ✅ Работали с реляционными БД (SQL)
- ✅ Понимаете MVC или подобную архитектуру
- ✅ Знакомы с Git и командной строкой
- ✅ Писали backend приложения на любом языке

### Цели обучения

После прохождения всех этапов вы сможете:

1. **Писать идиоматичный Go код** - следовать соглашениям сообщества
2. **Проектировать чистую архитектуру** - Clean Architecture, DDD, SOLID
3. **Создавать production-ready приложения** - с тестами, логированием, мониторингом
4. **Работать с базами данных** - PostgreSQL через GORM, миграции
5. **Строить микросервисы** - gRPC, WebSocket, event-driven архитектура
6. **Пройти техническое интервью** - ответить на вопросы по Go и архитектуре
7. **Демонстрировать портфолио** - 2-3 качественных проекта для работодателя

---

## 📊 Структура обучения

Программа разделена на **3 этапа** с постепенным усложнением:

| Этап | Тема | Длительность | Сложность | Предметная область |
|------|------|--------------|-----------|-------------------|
| **1** | REST API Foundation | 3-4 недели | 🟢 Базовый | Task Management System |
| **2** | Microservices & Real-time | 4-5 недель | 🟡 Продвинутый | E-commerce Platform |
| **3** | Pet Project | 2-3 недели | 🔴 Самостоятельный | По выбору |

**Общее время:** ~10-12 недель при 10-15 часах в неделю

---

## 🟢 Этап 1: REST API Foundation (3-4 недели)

### 📝 Описание

Создание полноценного REST API для Task Management System (упрощенный Jira/Trello). Монолитное приложение с чистой архитектурой, идеально подходящее для изучения основ Go и backend разработки.

### 🎯 Предметная область: Task Management System

**Почему эта domain:**
- ✅ Понятна каждому разработчику
- ✅ Демонстрирует основные CRUD операции
- ✅ Показывает отношения между entities (User → Project → Task)
- ✅ Легко объяснить на собеседовании
- ✅ Хорошая база для расширения функциональности

**Основные сущности:**
```
User (Пользователь)
├── Projects (Проекты)
    └── Tasks (Задачи)
        └── Tags (Теги) - many-to-many
```

**Функциональность:**
1. **Аутентификация** - регистрация, вход, JWT токены
2. **Управление проектами** - CRUD операции
3. **Управление задачами** - создание, обновление статуса, приоритет
4. **Теги** - категоризация задач
5. **Фильтрация и пагинация** - поиск задач по разным критериям
6. **Внешние API** - интеграция с OpenWeatherMap и Telegram

### 🛠 Технологический стек

```yaml
Core:
  - Go: 1.21+
  - PostgreSQL: 15+
  - Docker & Docker Compose

HTTP & Routing:
  - github.com/go-chi/chi/v5: HTTP router (легковесный, идиоматичный)
  - github.com/swaggo/swag: Генерация Swagger документации
  - github.com/go-playground/validator/v10: Валидация request'ов

Database:
  - gorm.io/gorm: ORM для работы с PostgreSQL
  - gorm.io/driver/postgres: PostgreSQL драйвер
  - github.com/golang-migrate/migrate: Миграции БД

Authentication & Security:
  - github.com/golang-jwt/jwt/v5: JWT токены
  - golang.org/x/crypto/bcrypt: Хеширование паролей

Configuration:
  - github.com/spf13/viper: Управление конфигурацией

Logging:
  - go.uber.org/zap: Структурированное логирование (production-ready)

Testing:
  - github.com/stretchr/testify: Assertions и mocks
  - github.com/testcontainers/testcontainers-go: Integration тесты с Docker

Development Tools:
  - github.com/golangci/golangci-lint: Линтинг кода
  - github.com/cosmtrek/air: Hot reload для разработки
  - Makefile: Автоматизация задач
```

### 📚 API Endpoints (17 endpoints)

```
Authentication & Authorization:
  POST   /api/v1/auth/register           - Регистрация нового пользователя
  POST   /api/v1/auth/login              - Вход (получение JWT токена)
  POST   /api/v1/auth/refresh            - Обновление токена

User Management:
  GET    /api/v1/users/me                - Получить текущего пользователя
  PUT    /api/v1/users/me                - Обновить профиль
  PATCH  /api/v1/users/me/password       - Изменить пароль

Projects:
  GET    /api/v1/projects                - Список проектов (с пагинацией)
  POST   /api/v1/projects                - Создать проект
  GET    /api/v1/projects/:id            - Получить проект по ID
  PUT    /api/v1/projects/:id            - Обновить проект
  DELETE /api/v1/projects/:id            - Удалить проект

Tasks:
  GET    /api/v1/projects/:id/tasks      - Задачи проекта (фильтрация, сортировка)
  POST   /api/v1/projects/:id/tasks      - Создать задачу в проекте
  GET    /api/v1/tasks/:id               - Получить задачу по ID
  PUT    /api/v1/tasks/:id               - Обновить задачу полностью
  PATCH  /api/v1/tasks/:id/status        - Изменить только статус (partial update)
  DELETE /api/v1/tasks/:id               - Удалить задачу

Tags:
  GET    /api/v1/tags                    - Все теги пользователя
  POST   /api/v1/tasks/:id/tags          - Добавить тег к задаче
  DELETE /api/v1/tasks/:id/tags/:tagId   - Удалить тег из задачи
```

### 🔗 Внешние API для практики

**1. OpenWeatherMap API**
- **Цель:** Практика HTTP GET запросов
- **Использование:** Получать погоду для города (можно использовать в Task описании)
- **Что изучается:** http.Client, context с timeout, обработка JSON

**2. Telegram Bot API**
- **Цель:** Практика HTTP POST запросов
- **Использование:** Отправка уведомлений о создании/изменении задач
- **Что изучается:** Webhooks, асинхронные операции, goroutines

### 🎓 Концепции, которые изучаются

#### Go Fundamentals
- ✅ Базовый синтаксис (типы, переменные, функции)
- ✅ Структуры и методы
- ✅ Интерфейсы и полиморфизм
- ✅ Error handling (errors.New, errors.Is, errors.As, fmt.Errorf с %w)
- ✅ Пакеты и модули (go.mod, go.sum)
- ✅ JSON encoding/decoding
- ✅ Работа с time.Time

#### Concurrency (базовый уровень)
- ✅ Goroutines для асинхронных задач
- ✅ Context для timeout и cancellation
- ✅ sync.WaitGroup для ожидания goroutines
- ✅ Mutex для защиты shared state (если понадобится)

#### Clean Architecture
- ✅ **Domain Layer** - бизнес-логика, entities, репозитории (интерфейсы)
- ✅ **Application Layer** - use cases, сервисы, DTO
- ✅ **Infrastructure Layer** - реализация репозиториев, БД, внешние API
- ✅ **Presentation Layer** - HTTP handlers, middleware, роутинг
- ✅ Dependency Injection без фреймворков

#### Design Patterns
- ✅ **Repository Pattern** - абстракция доступа к данным
- ✅ **Dependency Injection** - через конструкторы
- ✅ **Middleware Pattern** - для логирования, аутентификации, CORS
- ✅ **DTO Pattern** - разделение API models и domain models

#### Database
- ✅ GORM basics - модели, связи (has many, many-to-many)
- ✅ Миграции через golang-migrate
- ✅ Connection pooling
- ✅ Транзакции
- ✅ Индексы для производительности

#### HTTP & REST
- ✅ Chi router - роутинг, subrouters, URL параметры
- ✅ Middleware - логирование, CORS, JWT authentication
- ✅ Request/Response handling
- ✅ Proper HTTP status codes
- ✅ Error responses в JSON формате
- ✅ Пагинация (limit, offset)
- ✅ Фильтрация и сортировка

#### Security
- ✅ JWT authentication (создание, валидация токенов)
- ✅ bcrypt для хеширования паролей
- ✅ CORS configuration
- ✅ Input validation
- ✅ SQL injection prevention (через GORM)

#### DevOps & Tools
- ✅ Docker multi-stage builds
- ✅ Docker Compose для локальной разработки
- ✅ Environment variables через Viper
- ✅ Structured logging с Zap
- ✅ Makefile для автоматизации

#### Testing
- ✅ Unit tests с testify
- ✅ Mocking через testify/mock
- ✅ Integration tests с testcontainers
- ✅ Table-driven tests (Go идиома)
- ✅ Test coverage

#### Documentation
- ✅ Swagger/OpenAPI через swaggo annotations
- ✅ Комментарии в коде (godoc формат)
- ✅ README с примерами использования

### 📖 Рекомендуемые ресурсы для Этапа 1

**Обязательно к изучению:**

1. **A Tour of Go** (tour.golang.org)
   - Интерактивный туториал - пройдите ДО начала кодинга
   - Охватывает весь базовый синтаксис

2. **Go by Example** (gobyexample.com)
   - Примеры кода для быстрого reference
   - Используйте как справочник

3. **Effective Go** (go.dev/doc/effective_go)
   - Официальный гайд по идиоматичному Go
   - Прочитайте разделы: Formatting, Commentary, Names, Control structures, Functions, Data, Methods, Interfaces, Errors

**Книги:**

4. **"The Go Programming Language"** - Alan Donovan, Brian Kernighan
   - Главы 1-7 (основы Go)
   - Золотой стандарт для изучения Go

5. **"Let's Go"** - Alex Edwards
   - Практическое руководство по созданию веб-приложений
   - Отлично подходит для Этапа 1

**Статьи (must-read):**

6. **"How to Structure a Go Project"** (множество источников)
   - Изучите standard project layout
   - Поймите разницу между pkg/, internal/, cmd/

7. **"Error handling in Go"** - официальный блог Go
   - Как правильно работать с ошибками
   - Wrapping errors с %w

8. **"Clean Architecture in Go"** - различные блоги
   - Примеры реализации на Go
   - Адаптация под Go идиомы

### ✅ Чек-лист готовности (Этап 1)

Вы готовы переходить к Этапу 2, когда можете:

**Go Basics:**
- [ ] Объяснить разницу между value и pointer receivers
- [ ] Написать функцию с несколькими return values
- [ ] Правильно обработать error (check, wrap, return)
- [ ] Создать и использовать interface
- [ ] Работать с slices и maps

**Architecture:**
- [ ] Нарисовать диаграмму Clean Architecture слоев
- [ ] Объяснить зависимости между слоями (Dependency Rule)
- [ ] Реализовать Repository Pattern
- [ ] Использовать Dependency Injection

**HTTP & REST:**
- [ ] Создать REST API с CRUD операциями
- [ ] Написать middleware для аутентификации
- [ ] Правильно использовать HTTP status codes
- [ ] Реализовать пагинацию

**Database:**
- [ ] Создать GORM модели с relationships
- [ ] Написать и применить миграции
- [ ] Использовать транзакции
- [ ] Понимать N+1 problem

**Security:**
- [ ] Реализовать JWT authentication flow
- [ ] Хешировать пароли с bcrypt
- [ ] Валидировать пользовательский input

**Testing:**
- [ ] Написать unit tests с mocks
- [ ] Создать integration test с testcontainers
- [ ] Достичь 70%+ coverage для бизнес-логики

**DevOps:**
- [ ] Запустить приложение через Docker Compose
- [ ] Настроить environment variables
- [ ] Подключить structured logging

---

## 🟡 Этап 2: Microservices & Real-time (4-5 недель)

### 📝 Описание

Построение микросервисной архитектуры для упрощенной E-commerce Platform. Несколько независимых сервисов, общающихся через gRPC и события. Добавляется real-time коммуникация через WebSocket и простой React frontend.

### 🎯 Предметная область: E-commerce Platform (упрощенная)

**Почему эта domain:**
- ✅ Отражает реальные production системы
- ✅ Естественно разделяется на микросервисы
- ✅ Показывает разные типы коммуникации
- ✅ Частый кейс на system design интервью

**Архитектура сервисов:**

```
┌─────────────────────────────────────────────────────┐
│                   API Gateway                        │
│         (HTTP REST → gRPC, WebSocket Hub)           │
└──────────────┬──────────────────────────┬───────────┘
               │                          │
       ┌───────┴────────┐        ┌────────┴─────────┐
       │                │        │                  │
   ┌───▼────┐     ┌────▼───┐  ┌─▼─────┐    ┌──────▼──┐
   │ User   │     │Product │  │Order  │    │ Notifi- │
   │Service │     │Service │  │Service│    │ cation  │
   └────────┘     └────────┘  └───────┘    └─────────┘
       │              │           │              │
   ┌───▼────┐     ┌──▼─────┐ ┌──▼─────┐    ┌───▼────┐
   │User DB │     │Prod DB │ │Order DB│    │Redis   │
   │(Pg)    │     │(Pg)    │ │(Pg)    │    │Pub/Sub │
   └────────┘     └────────┘ └────────┘    └────────┘
```

**Сервисы:**

1. **API Gateway** (HTTP + WebSocket)
   - REST API для клиентов (React frontend)
   - Маршрутизация к backend сервисам
   - WebSocket для real-time уведомлений
   - Rate limiting, authentication

2. **User Service** (gRPC)
   - Управление пользователями
   - Аутентификация и авторизация
   - User profiles

3. **Product Service** (gRPC)
   - Каталог продуктов
   - Категории, поиск, фильтрация
   - Inventory management (упрощенный)

4. **Order Service** (gRPC)
   - Создание заказов
   - Order lifecycle (created → paid → shipped → delivered)
   - История заказов

5. **Notification Service** (event-driven)
   - Слушает события через Redis Pub/Sub
   - Отправляет уведомления (WebSocket, Email stub)
   - Event: OrderCreated, OrderStatusChanged

6. **React Frontend** (простой)
   - Product catalog
   - Shopping cart (client-side state)
   - Checkout flow
   - Real-time order status updates

### 🛠 Технологический стек

```yaml
Core (от Этапа 1):
  - Go 1.21+
  - PostgreSQL 15+ (database per service)
  - Docker & Docker Compose
  - Chi, GORM, JWT, Zap

Microservices Communication:
  - gRPC + Protocol Buffers: Синхронная коммуникация между сервисами
  - Redis Pub/Sub: Асинхронные события
  - WebSocket (gorilla/websocket): Real-time к клиенту

API Gateway:
  - REST API (Chi) для frontend
  - gRPC clients для backend сервисов
  - WebSocket hub для push notifications

Service Discovery (опционально):
  - Статическая конфигурация (для простоты)
  - Или Consul для продвинутого варианта

Frontend:
  - React 18+ (простой, без сложных state managers)
  - Fetch API для REST
  - WebSocket API для real-time

Observability:
  - Distributed tracing (Jaeger) - опционально
  - Prometheus metrics - опционально
  - Zap logging во всех сервисах

Development:
  - buf: Code generation для Protobuf
  - evans: gRPC CLI клиент для тестирования
  - Docker Compose: Оркестрация всех сервисов
```

### 🎓 Концепции, которые изучаются

#### Microservices Architecture
- ✅ Разделение на сервисы (domain boundaries)
- ✅ Database per service pattern
- ✅ API Gateway pattern
- ✅ Service-to-service communication
- ✅ Data consistency в распределенной системе (eventual consistency)

#### gRPC & Protobuf
- ✅ Protobuf схемы (.proto файлы)
- ✅ Code generation (protoc)
- ✅ gRPC server и client
- ✅ Unary RPC (request-response)
- ✅ Error handling в gRPC (status codes)
- ✅ Interceptors (middleware для gRPC)
- ✅ Context propagation между сервисами

#### Event-Driven Architecture
- ✅ Publisher-Subscriber pattern
- ✅ Redis Pub/Sub для событий
- ✅ Event schema design
- ✅ At-least-once delivery
- ✅ Idempotency (обработка дубликатов событий)

#### Real-time Communication
- ✅ WebSocket протокол
- ✅ WebSocket Hub pattern
- ✅ Connection management (disconnect handling)
- ✅ Broadcasting messages к множеству клиентов
- ✅ Authentication для WebSocket

#### Advanced Concurrency
- ✅ Worker Pool pattern для фоновых задач
- ✅ Fan-out, fan-in patterns
- ✅ Pipeline pattern для обработки событий
- ✅ Context cancellation для graceful shutdown
- ✅ Rate limiting с помощью channels

#### Distributed Systems Challenges
- ✅ Network failures и retries
- ✅ Timeout strategies
- ✅ Circuit Breaker pattern (опционально)
- ✅ Saga pattern для distributed transactions (концептуально)

#### Frontend Integration
- ✅ CORS configuration для разных origins
- ✅ REST API design для frontend
- ✅ WebSocket API для push notifications
- ✅ Error handling на клиенте

### 📖 Рекомендуемые ресурсы для Этапа 2

**Книги:**

1. **"Building Microservices"** - Sam Newman
   - Главы про service boundaries, communication patterns
   - Классика по микросервисам

2. **"Go Concurrency Patterns"** - Rob Pike (видео + статьи)
   - Pipelines, cancellation, fan-out/fan-in
   - Обязательно к просмотру

**Документация:**

3. **gRPC Official Documentation** (grpc.io)
   - Go Quick Start
   - Basics tutorial
   - Best practices

4. **Protocol Buffers Guide** (protobuf.dev)
   - Language guide (proto3)
   - Style guide

**Статьи:**

5. **"Microservices Patterns"** - Chris Richardson (microservices.io)
   - API Gateway, Database per service, Event sourcing
   - Отличный reference по паттернам

6. **"WebSocket in Go"** - различные туториалы
   - Gorilla WebSocket library
   - Connection management

7. **"Go Concurrency Patterns: Pipelines and cancellation"** - Go blog
   - Продвинутые паттерны конкурентности

### ✅ Чек-лист готовности (Этап 2)

Вы готовы к Этапу 3 (или к собеседованиям!), когда можете:

**Microservices:**
- [ ] Объяснить почему разделили систему на сервисы именно так
- [ ] Нарисовать архитектурную диаграмму системы
- [ ] Обосновать выбор синхронной vs асинхронной коммуникации
- [ ] Объяснить trade-offs database per service

**gRPC:**
- [ ] Написать .proto файл и сгенерировать код
- [ ] Создать gRPC server и client
- [ ] Реализовать interceptor для логирования
- [ ] Обработать gRPC errors правильно

**Events:**
- [ ] Реализовать publisher и subscriber
- [ ] Спроектировать event schema
- [ ] Объяснить eventual consistency

**WebSocket:**
- [ ] Создать WebSocket server
- [ ] Управлять connections (connect, disconnect)
- [ ] Broadcast messages к группе клиентов
- [ ] Аутентифицировать WebSocket connections

**Concurrency:**
- [ ] Реализовать Worker Pool
- [ ] Использовать select для множественных channels
- [ ] Правильно использовать context для cancellation
- [ ] Избегать race conditions

**System Design:**
- [ ] Спроектировать микросервисную систему с нуля
- [ ] Обосновать архитектурные решения
- [ ] Обсудить масштабирование каждого сервиса
- [ ] Идентифицировать потенциальные bottlenecks

---

## 🔴 Этап 3: Pet Project (2-3 недели)

### 📝 Описание

Самостоятельный проект на выбранную тему. Применение всех изученных концепций. Этот проект станет главным в вашем портфолио.

### 🎯 Возможные темы (выберите одну)

**1. Real-time Collaboration Tool**
- Collaborative text editor (упрощенный Google Docs)
- WebSocket для real-time sync
- Operational Transform или CRDT (упрощенно)

**2. Social Media Backend**
- Users, Posts, Comments, Likes
- Feed generation
- Notification system
- File upload (S3 compatible storage)

**3. Booking System**
- Hotel/Restaurant/Service booking
- Calendar management
- Payment integration (mock)
- Booking lifecycle

**4. Analytics Platform**
- Event tracking API
- Time-series data (можно использовать TimescaleDB)
- Dashboards (aggregations)
- Real-time metrics

**5. Chat Application**
- Real-time messaging
- Channels/Rooms
- Message history
- File sharing

### 📚 Требования к проекту

**Обязательно:**
- [ ] Clean Architecture
- [ ] Comprehensive tests (unit + integration)
- [ ] Docker deployment
- [ ] CI/CD pipeline (GitHub Actions)
- [ ] Swagger documentation
- [ ] README с описанием архитектуры

**Дополнительно (на выбор 2-3):**
- [ ] gRPC в дополнение к REST
- [ ] Real-time features (WebSocket)
- [ ] Caching (Redis)
- [ ] Background jobs (worker pool)
- [ ] File upload/storage
- [ ] Full-text search (PostgreSQL или Elasticsearch)
- [ ] Rate limiting
- [ ] Observability (metrics, tracing)

### 🎯 Цель Этапа 3

- Продемонстрировать самостоятельность в проектировании
- Создать showcase проект для резюме
- Закрепить все изученное
- Подготовить материал для обсуждения на интервью

---

## 📊 Сводная таблица концепций

| Концепция | Этап 1 | Этап 2 | Этап 3 |
|-----------|--------|--------|--------|
| **Go Basics** | ✅ Полностью | ➡️ Применение | ➡️ Применение |
| **Clean Architecture** | ✅ Изучение | ➡️ Применение | ➡️ Самостоятельно |
| **REST API** | ✅ Полностью | ➡️ Gateway | ➡️ По необходимости |
| **gRPC** | ❌ | ✅ Полностью | ➡️ По необходимости |
| **Database (SQL)** | ✅ GORM basics | ➡️ Multiple DBs | ➡️ Продвинутое |
| **Authentication** | ✅ JWT | ➡️ Cross-service | ➡️ OAuth (опц.) |
| **Concurrency** | ⚠️ Базовое | ✅ Продвинутое | ➡️ Оптимизация |
| **Testing** | ✅ Unit + Integration | ➡️ E2E | ➡️ Comprehensive |
| **Docker** | ✅ Basics | ✅ Multi-service | ➡️ Production-ready |
| **WebSocket** | ❌ | ✅ Полностью | ➡️ По необходимости |
| **Events** | ❌ | ✅ Redis Pub/Sub | ➡️ Продвинутое |
| **Frontend** | ❌ | ⚠️ Простой React | ➡️ По необходимости |

**Легенда:**
- ✅ Изучаем полностью
- ➡️ Применяем на практике
- ⚠️ Частично
- ❌ Не включено

---

## 🎯 Timeline и планирование

### Недельный план (пример для Этапа 1)

**Неделя 1: Go Basics + Architecture**
- Дни 1-2: A Tour of Go, базовый синтаксис
- Дни 3-4: Изучение Clean Architecture концепций
- Дни 5-7: Проектирование Task Management System

**Неделя 2: Database + Domain Layer**
- Дни 1-2: GORM, модели, миграции
- Дни 3-4: Repository Pattern, Domain entities
- Дни 5-7: Unit tests для domain layer

**Неделя 3: HTTP + Application Layer**
- Дни 1-2: Chi router, handlers
- Дни 3-4: JWT authentication
- Дни 5-7: Middleware, error handling

**Неделя 4: Integration + DevOps**
- Дни 1-2: Integration tests
- Дни 3-4: Docker, docker-compose
- Дни 5-7: Swagger, финальная полировка

### Общий timeline

```
Месяц 1: Этап 1 - REST API Foundation
├─ Неделя 1: Основы Go + Архитектура
├─ Неделя 2: Database + Domain
├─ Неделя 3: HTTP + Application
└─ Неделя 4: Tests + DevOps

Месяц 2-3: Этап 2 - Microservices
├─ Неделя 5-6: gRPC сервисы
├─ Неделя 7: Event-driven + WebSocket
├─ Неделя 8: Frontend integration
└─ Неделя 9: Testing + Deployment

Месяц 3: Этап 3 - Pet Project
├─ Неделя 10-11: Разработка
└─ Неделя 12: Тесты + Документация + Деплой
```

---

## 🎤 Подготовка к собеседованию

### Типовые вопросы, на которые вы сможете ответить

**Go Language:**
- Объясните goroutines и каналы
- В чем разница между буферизованным и небуферизованным каналом?
- Как работает scheduler в Go?
- Что такое interface в Go? Пример использования
- Как правильно обрабатывать ошибки в Go?
- Что такое defer, panic, recover?
- Объясните value vs pointer receivers

**Architecture:**
- Объясните Clean Architecture
- Как реализовать Dependency Injection в Go?
- Что такое Repository Pattern?
- SOLID принципы - примеры в Go
- Как структурировать Go проект?

**Microservices:**
- Когда стоит использовать микросервисы?
- gRPC vs REST - когда что использовать?
- Как обеспечить консистентность данных в микросервисах?
- Что такое API Gateway?
- Как обрабатывать failures в распределенной системе?

**Database:**
- N+1 problem - что это и как решить?
- Когда использовать транзакции?
- Как спроектировать схему БД для [предметной области]?
- Индексы - когда и зачем?

**System Design:**
- Спроектируйте систему для [кейс]
- Как бы вы масштабировали [сервис]?
- Как обеспечить high availability?

### Behavioral вопросы

- Расскажите о проекте, которым гордитесь (Ваши Этапы 1-3!)
- Как вы изучали Go? (Этот roadmap!)
- Опишите сложную техническую проблему, которую решили
- Как вы подходите к проектированию новой фичи?

### Практические задания (live coding)

**Базовые:**
- Реализовать функцию для [задача]
- Написать unit test с mock
- Исправить баг в коде

**Архитектурные:**
- Спроектировать REST API для [домена]
- Разделить монолит на микросервисы
- Объяснить архитектуру вашего проекта

---

## 📈 Как отслеживать прогресс

### Еженедельная ретроспектива

Каждую неделю задавайте себе вопросы:

1. **Что изучил?** - список концепций
2. **Что реализовал?** - фичи, код
3. **Что было сложно?** - проблемы и решения
4. **Что нужно повторить?** - gaps в знаниях
5. **План на следующую неделю** - конкретные задачи

### Ведение `lessons-learned.md`

В каждом проекте есть файл `docs/lessons-learned.md` - используйте его для:
- Записи интересных находок
- Документирования проблем и решений
- Коллекции best practices
- Рефлексии над архитектурными решениями

Это станет отличным материалом для подготовки к интервью!

### Код-ревью самого себя

Используйте [docs/code-review-checklist.md](./docs/code-review-checklist.md) для самопроверки кода.

---

## 🚀 Следующие шаги

1. ✅ Изучите [RESOURCES.md](./RESOURCES.md) - список всех ресурсов
2. ✅ Пройдите "A Tour of Go" - tour.golang.org
3. ✅ Прочитайте "Effective Go" - основные разделы
4. ✅ Начните [Этап 1: REST API](./stage-1-rest-api/README.md)

**Удачи в обучении! Главное - постоянство и практика! 🎉**

---

## 📞 Вопросы и поддержка

Если возникли вопросы:
- Гуглите ошибки - это навык, который нужно развивать
- Читайте официальную документацию Go
- Спрашивайте в Go сообществах (Reddit r/golang, Gophers Slack)
- Анализируйте open-source проекты на GitHub

**Помните:** каждая ошибка - это возможность научиться чему-то новому!
