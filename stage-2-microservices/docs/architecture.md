# 🏗 Microservices Architecture

> Детальное описание микросервисной архитектуры E-commerce Platform

---

## 🎯 Architectural Patterns

### 1. Microservices Pattern

**Определение:** Разделение приложения на набор небольших, независимо развертываемых сервисов.

**Наше разделение:**
```
User Service    → User management, authentication
Product Service → Catalog, inventory
Order Service   → Order processing, lifecycle
Notification    → Event processing, notifications
API Gateway     → Entry point, routing
```

**Почему так разделили:**
- ✅ **Bounded Contexts** (DDD): каждый сервис - отдельный bounded context
- ✅ **Single Responsibility**: один сервис = одна область ответственности
- ✅ **Independent Deployment**: можем деплоить Order Service не трогая User Service
- ✅ **Technology Diversity**: каждый сервис может использовать свой стек (в будущем)

---

### 2. API Gateway Pattern

**Определение:** Единая точка входа для клиентов, которая маршрутизирует запросы к backend сервисам.

**Ответственность API Gateway:**
- HTTP REST API для frontend
- Маршрутизация к gRPC backend сервисам
- Authentication (проверка JWT)
- Rate limiting
- Request/Response transformation (REST ↔ gRPC)
- WebSocket connections

**Архитектура:**
```
           Frontend
               │
               ▼
        ┌─────────────┐
        │ API Gateway │
        │             │
        │ ┌─────────┐ │
        │ │REST API │ │
        │ └────┬────┘ │
        │      │      │
        │ ┌────▼────┐ │
        │ │  gRPC   │ │
        │ │ Clients │ │
        │ └────┬────┘ │
        └──────┼──────┘
               │ gRPC calls
       ┌───────┼───────┐
       ▼       ▼       ▼
    User   Product  Order
   Service Service Service
```

**Пример трансформации:**
```go
// HTTP Request от frontend
POST /api/v1/orders
{
  "items": [{"product_id": "1", "quantity": 2}]
}

// API Gateway трансформирует в gRPC request
orderClient.CreateOrder(ctx, &pb.CreateOrderRequest{
    UserId: userID,
    Items: []*pb.OrderItem{
        {ProductId: "1", Quantity: 2},
    },
})

// gRPC Response трансформируется обратно в HTTP JSON
{
  "success": true,
  "data": {
    "order_id": "...",
    "status": "created"
  }
}
```

**Преимущества:**
- ✅ Клиенты не знают о внутренней архитектуре
- ✅ Централизованная аутентификация
- ✅ Уменьшение количества round-trips (можно агрегировать запросы)

**Недостатки:**
- ❌ Single point of failure (требует high availability)
- ❌ Может стать bottleneck (требует масштабирования)

---

### 3. Database per Service

**Определение:** Каждый микросервис имеет свою собственную базу данных.

**Наша конфигурация:**
```
User Service    → user_db (PostgreSQL)
Product Service → product_db (PostgreSQL)
Order Service   → order_db (PostgreSQL)
```

**Почему отдельные БД:**
- ✅ **Loose Coupling**: сервисы не зависят от схемы БД других сервисов
- ✅ **Independent Scaling**: можем масштабировать БД независимо
- ✅ **Technology Choice**: можем использовать разные БД (PostgreSQL, MongoDB, etc.)

**Challenges:**
- ❌ **No Joins across services**: нельзя сделать JOIN между user и orders
- ❌ **Distributed Transactions**: сложность с ACID транзакциями
- ❌ **Data Duplication**: может потребоваться дублирование данных

**Решения:**
- **API Composition**: API Gateway делает несколько запросов и агрегирует
- **CQRS**: отдельная read database с денормализованными данными
- **Saga Pattern**: distributed transactions через серию локальных транзакций

**Пример проблемы и решения:**
```
Проблема: Frontend нужен список заказов с информацией о продуктах

❌ Нельзя сделать:
SELECT orders.*, products.*
FROM orders
JOIN products ON orders.product_id = products.id

✅ Решение 1: API Gateway делает 2 запроса
1. GetOrders() → Order Service
2. GetProducts(product_ids) → Product Service
3. Объединяет результаты

✅ Решение 2: Order Service хранит snapshot данных продукта
order_items {
    product_id
    product_name_snapshot
    price_snapshot
}
```

---

### 4. Event-Driven Architecture

**Определение:** Сервисы коммуницируют через асинхронные события.

**Наша реализация:** Redis Pub/Sub

**Event Flow:**
```
Order Service                Redis Pub/Sub           Notification Service
     │                            │                          │
     │ 1. Create Order            │                          │
     ├───────────────────────────►│                          │
     │ PUBLISH order.created      │                          │
     │ {order_id, user_id, ...}   │                          │
     │                            │                          │
     │                            │ 2. Deliver event         │
     │                            ├─────────────────────────►│
     │                            │                          │
     │                            │                          │ 3. Process
     │                            │                          ├─────►
     │                            │                          │ Send notification
     │                            │                          │ to user via WebSocket
```

**Event Schema:**
```json
{
  "event_type": "order.created",
  "event_id": "uuid",
  "timestamp": "2024-01-15T10:30:00Z",
  "data": {
    "order_id": "...",
    "user_id": "...",
    "total_amount": 99.99,
    "items": [...]
  }
}
```

**Типы событий:**
- `order.created` - заказ создан
- `order.status_changed` - статус изменен (confirmed, shipped, delivered)
- `order.cancelled` - заказ отменен
- `inventory.updated` - inventory изменился

**Преимущества:**
- ✅ **Loose Coupling**: Order Service не знает кто слушает события
- ✅ **Scalability**: легко добавить новых подписчиков
- ✅ **Resilience**: если Notification Service down, события не потеряются (при правильной настройке)

**Challenges:**
- ❌ **Eventual Consistency**: данные обновляются асинхронно
- ❌ **Message Ordering**: порядок событий может нарушиться
- ❌ **Duplicate Events**: нужна идемпотентность

**Idempotency Pattern:**
```go
// Notification Service обрабатывает событие идемпотентно
func (s *NotificationService) HandleOrderCreated(event Event) error {
    // Проверяем что событие не обработано
    if s.isProcessed(event.EventID) {
        log.Info("Event already processed", zap.String("event_id", event.EventID))
        return nil // skip
    }

    // Обрабатываем событие
    if err := s.sendNotification(event); err != nil {
        return err
    }

    // Отмечаем как обработанное
    s.markAsProcessed(event.EventID)
    return nil
}
```

---

### 5. WebSocket for Real-time Updates

**Определение:** Bidirectional communication для push notifications.

**Архитектура:**
```
Frontend (Browser)
     │ WebSocket connection
     ▼
API Gateway (WebSocket Hub)
     │ user_id → connection mapping
     │
     ▼
Notification Service
     │ Publishes to WebSocket Hub
     ▼
API Gateway sends to user's connection
```

**WebSocket Hub Pattern:**
```go
// WebSocket Hub управляет connections
type Hub struct {
    clients    map[string]*Client // user_id -> Client
    broadcast  chan Message       // канал для broadcast
    register   chan *Client       // регистрация клиента
    unregister chan *Client       // отключение клиента
    mu         sync.RWMutex
}

// Run - основной цикл Hub
func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client.UserID] = client
            h.mu.Unlock()

        case client := <-h.unregister:
            h.mu.Lock()
            delete(h.clients, client.UserID)
            h.mu.Unlock()
            close(client.send)

        case message := <-h.broadcast:
            // Отправляем сообщение конкретному пользователю
            h.mu.RLock()
            client, exists := h.clients[message.UserID]
            h.mu.RUnlock()

            if exists {
                select {
                case client.send <- message.Data:
                default:
                    // Client buffer full, disconnect
                    h.unregister <- client
                }
            }
        }
    }
}
```

**Message Format:**
```json
{
  "type": "order_status_changed",
  "data": {
    "order_id": "...",
    "new_status": "shipped",
    "message": "Ваш заказ отправлен!"
  }
}
```

---

## 🔄 Service Communication Patterns

### 1. Синхронная коммуникация (gRPC)

**Когда использовать:**
- ✅ Нужен немедленный ответ
- ✅ Request-Response pattern
- ✅ Client нужно знать успешность операции сразу

**Пример:** API Gateway → User Service (ValidateToken)

```go
// API Gateway
resp, err := userClient.ValidateToken(ctx, &pb.ValidateTokenRequest{
    Token: token,
})
if err != nil {
    return nil, fmt.Errorf("invalid token: %w", err)
}
userID := resp.UserId
```

**Trade-offs:**
- ✅ Простота (понятный flow)
- ✅ Немедленная обратная связь
- ❌ Tight coupling (User Service должен быть доступен)
- ❌ Cascade failures (если User Service down, API Gateway тоже не работает)

### 2. Асинхронная коммуникация (Events)

**Когда использовать:**
- ✅ Fire-and-forget operations
- ✅ Notification о событиях
- ✅ Не критично получить немедленный ответ

**Пример:** Order Service → Notification Service (OrderCreated)

```go
// Order Service
event := Event{
    EventType: "order.created",
    EventID:   uuid.New().String(),
    Timestamp: time.Now(),
    Data: map[string]interface{}{
        "order_id": order.ID,
        "user_id":  order.UserID,
    },
}

// Publish event
s.eventPublisher.Publish("order.created", event)
// Order Service продолжает работу, не ждет обработки события
```

**Trade-offs:**
- ✅ Loose coupling
- ✅ Resilience (если subscriber down, событие не теряется)
- ✅ Scalability (легко добавить subscribers)
- ❌ Eventual consistency
- ❌ Сложность debugging (harder to trace)

---

## 📊 Data Consistency

### Проблема: Distributed Transactions

**Scenario:** Создание заказа требует:
1. Создать запись в Order DB
2. Уменьшить inventory в Product Service
3. Создать платеж

**❌ Нельзя использовать ACID транзакцию** (разные БД!)

### Решение 1: Saga Pattern (Choreography)

**Идея:** Каждый сервис выполняет локальную транзакцию и публикует событие.

```
1. Order Service
   - Create order (status: pending)
   - PUBLISH order.created

2. Product Service (subscriber)
   - Receive order.created
   - Reserve inventory
   - PUBLISH inventory.reserved

3. Payment Service (subscriber)
   - Receive inventory.reserved
   - Process payment
   - PUBLISH payment.processed

4. Order Service (subscriber)
   - Receive payment.processed
   - Update order status: confirmed
   - PUBLISH order.confirmed
```

**Compensating Transactions** (если что-то пошло не так):
```
If payment fails:
1. Payment Service PUBLISH payment.failed
2. Product Service releases inventory
3. Order Service cancels order
```

### Решение 2: Two-Phase Commit (не рекомендуется)

**Проблемы:**
- ❌ Blocking protocol (locks resources)
- ❌ Coordinator становится single point of failure
- ❌ Not suitable for microservices

---

## 🎯 Architectural Decisions

### Почему gRPC для inter-service communication?

**Преимущества:**
- ✅ **Performance**: Binary protocol (Protobuf)
- ✅ **Strong Typing**: Protobuf schemas
- ✅ **Code Generation**: Автогенерация client/server кода
- ✅ **Streaming**: Support для streaming (если нужно в будущем)

**Vs REST:**
- REST проще для debugging (curl, browser)
- REST лучше для public API
- gRPC лучше для internal service-to-service

### Почему Redis Pub/Sub для событий?

**Преимущества:**
- ✅ **Простота**: Легко настроить и использовать
- ✅ **Performance**: In-memory, быстрый
- ✅ **Подходит для learning**: Хорошо для учебного проекта

**Limitations:**
- ❌ **No persistence**: События не сохраняются (если subscriber offline)
- ❌ **No guaranteed delivery**: At-most-once delivery

**Production альтернативы:**
- **RabbitMQ**: Guaranteed delivery, queues
- **Apache Kafka**: High throughput, persistence, replay
- **NATS**: Lightweight, cloud-native

### Почему Database per Service?

**Выбор:** Строгое разделение (каждый сервис = своя БД)

**Альтернативы:**
- **Shared Database**: Все сервисы → одна БД (tight coupling, NOT microservices!)
- **Database per Domain**: Несколько сервисов могут share БД (hybrid approach)

---

## 📈 Scalability Strategy

### Horizontal Scaling

**Какие сервисы можно масштабировать horizontally:**

```
API Gateway     [Instance 1] [Instance 2] [Instance 3]
                      ↓           ↓           ↓
                   Load Balancer (NGINX)

Product Service [Instance 1] [Instance 2]
                      ↓           ↓
                Product DB (read replicas)
```

**Stateless Services:**
- ✅ User Service - stateless (можем запустить N копий)
- ✅ Product Service - stateless
- ✅ Order Service - stateless

**Stateful Services:**
- ⚠️ API Gateway (WebSocket Hub) - stateful (connections pinned to instance)
  - Решение: Sticky sessions или shared state (Redis)

### Database Scaling

```
Product DB (Master)
    │
    ├─► Read Replica 1
    ├─► Read Replica 2
    └─► Read Replica 3

// Application читает из replicas
productRepo.GetProduct(id) → Read Replica

// Application пишет в master
productRepo.UpdateInventory(id, qty) → Master
```

---

## 🛡 Resilience Patterns

### Circuit Breaker

**Проблема:** Если User Service down, API Gateway продолжает пытаться вызвать его (cascade failure).

**Решение:** Circuit Breaker pattern

```go
type CircuitBreaker struct {
    maxFailures  int
    timeout      time.Duration
    state        State // Closed, Open, HalfOpen
    failures     int
    lastAttempt  time.Time
}

func (cb *CircuitBreaker) Call(fn func() error) error {
    if cb.state == Open {
        if time.Since(cb.lastAttempt) > cb.timeout {
            cb.state = HalfOpen
        } else {
            return errors.New("circuit breaker open")
        }
    }

    err := fn()
    if err != nil {
        cb.failures++
        if cb.failures >= cb.maxFailures {
            cb.state = Open
            cb.lastAttempt = time.Now()
        }
        return err
    }

    // Success - reset
    cb.failures = 0
    cb.state = Closed
    return nil
}
```

### Retry with Exponential Backoff

```go
func RetryWithBackoff(fn func() error, maxRetries int) error {
    var err error
    for i := 0; i < maxRetries; i++ {
        err = fn()
        if err == nil {
            return nil
        }

        // Exponential backoff: 1s, 2s, 4s, 8s...
        backoff := time.Duration(1<<i) * time.Second
        time.Sleep(backoff)
    }
    return err
}
```

### Timeout

```go
// ВСЕГДА используйте context с timeout для gRPC calls
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

resp, err := userClient.ValidateToken(ctx, req)
if err != nil {
    if errors.Is(err, context.DeadlineExceeded) {
        // Timeout occurred
        return errors.New("user service timeout")
    }
    return err
}
```

---

## 📚 Further Reading

- [Microservices Patterns - Chris Richardson](https://microservices.io/patterns/index.html)
- [Building Microservices - Sam Newman](https://samnewman.io/books/building_microservices/)
- [gRPC Best Practices](https://grpc.io/docs/guides/performance/)

---

**Помните:** Микросервисы - это trade-off. Они решают проблемы масштабируемости и организации команд, но добавляют сложность (networking, distributed data, eventual consistency).
