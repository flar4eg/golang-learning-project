# 🟡 Этап 2: E-commerce Microservices Platform

> Микросервисная система для электронной коммерции с gRPC, WebSocket и event-driven архитектурой

---

## 📖 О проекте

**E-commerce Microservices** - упрощенная платформа электронной коммерции, построенная на микросервисной архитектуре. Проект демонстрирует продвинутые концепции: gRPC коммуникация, real-time updates через WebSocket, event-driven architecture.

**Зачем этот проект:**
- ✅ Понять микросервисную архитектуру на практике
- ✅ Освоить gRPC и Protocol Buffers
- ✅ Изучить event-driven patterns (Pub/Sub)
- ✅ Реализовать real-time коммуникацию (WebSocket)
- ✅ Разобраться в distributed systems challenges
- ✅ Создать production-like проект для портфолио

---

## 🏗 Архитектура системы

```
                    ┌────────────────────┐
                    │   React Frontend   │
                    │   (Port 3000)      │
                    └──────────┬─────────┘
                               │ HTTP + WebSocket
                               ▼
                    ┌────────────────────┐
                    │   API Gateway      │
                    │   (Port 8080)      │
                    │  REST → gRPC       │
                    │  WebSocket Hub     │
                    └──────────┬─────────┘
                               │ gRPC
                ┌──────────────┼──────────────┐
                │              │              │
                ▼              ▼              ▼
         ┌──────────┐   ┌──────────┐  ┌──────────┐
         │  User    │   │ Product  │  │  Order   │
         │ Service  │   │ Service  │  │ Service  │
         │ (8081)   │   │ (8082)   │  │ (8083)   │
         └────┬─────┘   └────┬─────┘  └────┬─────┘
              │              │              │
              │              │              │ Publish Events
              │              │              ▼
              │              │         ┌──────────┐
              │              │         │  Redis   │
              │              │         │ Pub/Sub  │
              │              │         └────┬─────┘
              │              │              │ Subscribe
              ▼              ▼              ▼
         ┌──────────┐   ┌──────────┐  ┌──────────┐
         │ User DB  │   │Product DB│  │ Order DB │
         │(Postgres)│   │(Postgres)│  │(Postgres)│
         └──────────┘   └──────────┘  └──────────┘
                                            │
                                            ▼
                                      ┌──────────┐
                                      │Notifica- │
                                      │tion Svc  │
                                      │ (8084)   │
                                      └──────────┘
```

---

## 🎯 Сервисы

### 1. API Gateway (Port 8080)

**Ответственность:**
- REST API для frontend
- Маршрутизация к backend gRPC сервисам
- WebSocket connections для real-time updates
- Rate limiting
- JWT authentication

**Endpoints:**
```
POST   /api/v1/auth/login
GET    /api/v1/products
POST   /api/v1/orders
WS     /ws - WebSocket для real-time notifications
```

### 2. User Service (Port 8081)

**Ответственность:**
- Управление пользователями
- Authentication & Authorization
- User profiles

**gRPC Methods:**
```protobuf
service UserService {
  rpc GetUser(GetUserRequest) returns (UserResponse);
  rpc CreateUser(CreateUserRequest) returns (UserResponse);
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
}
```

**Database:** PostgreSQL (users table)

### 3. Product Service (Port 8082)

**Ответственность:**
- Каталог продуктов
- Категории
- Inventory management (упрощенный)
- Поиск и фильтрация

**gRPC Methods:**
```protobuf
service ProductService {
  rpc ListProducts(ListProductsRequest) returns (ListProductsResponse);
  rpc GetProduct(GetProductRequest) returns (ProductResponse);
  rpc UpdateInventory(UpdateInventoryRequest) returns (InventoryResponse);
}
```

**Database:** PostgreSQL (products, categories tables)

### 4. Order Service (Port 8083)

**Ответственность:**
- Создание заказов
- Order lifecycle: created → confirmed → shipped → delivered
- История заказов
- Publishes events при изменении статуса

**gRPC Methods:**
```protobuf
service OrderService {
  rpc CreateOrder(CreateOrderRequest) returns (OrderResponse);
  rpc GetOrder(GetOrderRequest) returns (OrderResponse);
  rpc UpdateOrderStatus(UpdateOrderStatusRequest) returns (OrderResponse);
  rpc ListUserOrders(ListUserOrdersRequest) returns (ListOrdersResponse);
}
```

**Database:** PostgreSQL (orders, order_items tables)

**Events:**
- `OrderCreated`
- `OrderStatusChanged`
- `OrderCancelled`

### 5. Notification Service (Port 8084)

**Ответственность:**
- Слушает события из Redis Pub/Sub
- Отправляет уведомления через WebSocket (через API Gateway)
- Email notifications (stub для обучения)

**Events Subscribed:**
- `OrderCreated` → "Ваш заказ создан"
- `OrderStatusChanged` → "Статус заказа изменен"

### 6. React Frontend (Port 3000)

**Функциональность:**
- Product catalog (список товаров)
- Product details
- Shopping cart (client-side state)
- Checkout flow
- Order history
- Real-time order status updates (WebSocket)

---

## 🛠 Технологический стек

### Core (from Stage 1)
- Go 1.21+
- PostgreSQL 15+ (отдельная БД для каждого сервиса)
- Docker & Docker Compose
- Chi router, GORM, JWT, Zap

### Microservices Communication
- **gRPC** (google.golang.org/grpc): Синхронная коммуникация
- **Protocol Buffers**: Схемы для gRPC
- **Redis Pub/Sub**: Асинхронные события

### Real-time
- **WebSocket** (gorilla/websocket): Push notifications к клиенту

### Frontend
- **React 18**: Простой UI
- **Fetch API**: HTTP запросы
- **WebSocket API**: Real-time updates

### Development Tools
- **buf** (github.com/bufbuild/buf): Protobuf code generation
- **evans** (github.com/ktr0731/evans): gRPC CLI client
- **Docker Compose**: Оркестрация сервисов

### Observability (Optional)
- **Jaeger**: Distributed tracing
- **Prometheus**: Metrics
- **Grafana**: Dashboards

---

## 📁 Структура проекта

```
stage-2-microservices/
│
├── api-gateway/                   # API Gateway service
│   ├── cmd/
│   ├── internal/
│   │   ├── handler/              # HTTP handlers
│   │   ├── grpc/                 # gRPC clients
│   │   └── websocket/            # WebSocket hub
│   └── Dockerfile
│
├── user-service/                  # User microservice
│   ├── cmd/
│   ├── internal/
│   │   ├── domain/
│   │   ├── application/
│   │   ├── infrastructure/
│   │   └── grpc/                 # gRPC server
│   ├── proto/                    # Protobuf definitions
│   │   └── user.proto
│   └── Dockerfile
│
├── product-service/               # Product microservice
│   ├── cmd/
│   ├── internal/
│   │   └── grpc/
│   ├── proto/
│   │   └── product.proto
│   └── Dockerfile
│
├── order-service/                 # Order microservice
│   ├── cmd/
│   ├── internal/
│   │   ├── grpc/
│   │   └── events/               # Event publishing
│   ├── proto/
│   │   └── order.proto
│   └── Dockerfile
│
├── notification-service/          # Notification microservice
│   ├── cmd/
│   ├── internal/
│   │   └── subscriber/           # Redis Pub/Sub subscriber
│   └── Dockerfile
│
├── frontend/                      # React frontend
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── services/             # API clients
│   │   └── hooks/                # WebSocket hook
│   ├── package.json
│   └── Dockerfile
│
├── proto/                         # Shared protobuf definitions
│   ├── user/
│   ├── product/
│   └── order/
│
├── docs/                          # Documentation
│   ├── architecture.md
│   └── service-communication.md
│
├── docker-compose.yml             # All services orchestration
├── buf.yaml                       # Buf configuration
├── Makefile                       # Build commands
└── README.md
```

---

## 🚀 Быстрый старт

### Prerequisites

- Go 1.21+
- Docker & Docker Compose
- Node.js 18+ (для frontend)
- buf CLI (для protobuf generation)

### 1. Install Buf

```bash
# macOS
brew install bufbuild/buf/buf

# Linux
curl -sSL "https://github.com/bufbuild/buf/releases/download/v1.28.1/buf-Linux-x86_64" \
  -o /usr/local/bin/buf && chmod +x /usr/local/bin/buf

# Windows
# Download from https://github.com/bufbuild/buf/releases
```

### 2. Generate Protobuf Code

```bash
make proto-gen
# Генерирует Go код из .proto файлов для всех сервисов
```

### 3. Start All Services

```bash
# Запуск всех сервисов через Docker Compose
docker-compose up -d

# Проверка статуса
docker-compose ps
```

**Запустятся:**
- PostgreSQL databases (3 инстанса)
- Redis
- User Service
- Product Service
- Order Service
- Notification Service
- API Gateway
- React Frontend

### 4. Verify Services

```bash
# Проверка gRPC сервисов через evans
evans --host localhost --port 8081 -r

# Проверка API Gateway
curl http://localhost:8080/health

# Открыть frontend
open http://localhost:3000
```

### 5. Test Flow

**Через Frontend:**
1. Открыть http://localhost:3000
2. Login (или register)
3. Просмотр продуктов
4. Добавить в корзину
5. Checkout (создание заказа)
6. Наблюдать real-time уведомление о создании заказа

**Через API:**
```bash
# Login
TOKEN=$(curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password"}' \
  | jq -r '.data.access_token')

# Get products
curl http://localhost:8080/api/v1/products \
  -H "Authorization: Bearer $TOKEN"

# Create order
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": "1", "quantity": 2}
    ]
  }'
```

---

## 🧪 Development

### Running Individual Services

```bash
# User Service
cd user-service
go run cmd/main.go

# Product Service
cd product-service
go run cmd/main.go

# Order Service
cd order-service
go run cmd/main.go
```

### Testing gRPC with Evans

```bash
# Connect to User Service
evans --host localhost --port 8081 -r repl

# Call method
call GetUser

# Input
{"user_id": "123"}
```

### Viewing Redis Events

```bash
# Connect to Redis
docker-compose exec redis redis-cli

# Subscribe to events
SUBSCRIBE order.created order.status_changed
```

### Frontend Development

```bash
cd frontend
npm install
npm run dev
# Starts on http://localhost:5173 with hot reload
```

---

## 🎓 Что изучается в этом проекте

### Microservices Architecture
- [x] Разделение на сервисы по доменным границам
- [x] Database per service pattern
- [x] API Gateway pattern
- [x] Service-to-service communication
- [x] Eventual consistency

### gRPC & Protocol Buffers
- [x] .proto файлы и схемы
- [x] Code generation (protoc, buf)
- [x] gRPC server и client
- [x] Unary RPC
- [x] Error handling в gRPC
- [x] Interceptors (middleware для gRPC)

### Event-Driven Architecture
- [x] Publisher-Subscriber pattern
- [x] Redis Pub/Sub
- [x] Event schema design
- [x] At-least-once delivery
- [x] Idempotency

### Real-time Communication
- [x] WebSocket protocol
- [x] WebSocket Hub pattern
- [x] Connection management
- [x] Broadcasting messages

### Advanced Concurrency
- [x] Worker Pool для обработки событий
- [x] Fan-out, fan-in patterns
- [x] Pipeline pattern
- [x] Context cancellation

### Distributed Systems
- [x] Network failures и retries
- [x] Timeout strategies
- [x] Data consistency challenges
- [x] Service discovery (статическая конфигурация)

### Frontend Integration
- [x] React components
- [x] REST API integration
- [x] WebSocket client
- [x] State management (простой)

---

## 📖 Дополнительная документация

- **[Architecture](./docs/architecture.md)** - Детальная архитектура микросервисной системы
- **[Service Communication](./docs/service-communication.md)** - gRPC, Events, WebSocket patterns

---

## 🎯 Challenges & Exercises

### Базовые
- [ ] Добавить новый сервис (например, Payment Service)
- [ ] Реализовать новый gRPC method
- [ ] Добавить новый event type

### Продвинутые
- [ ] Implement Circuit Breaker pattern
- [ ] Add distributed tracing (Jaeger)
- [ ] Implement Saga pattern для distributed transactions
- [ ] Add service discovery (Consul)
- [ ] Implement rate limiting per user

### Expert
- [ ] Add Kubernetes deployment
- [ ] Implement event sourcing
- [ ] Add GraphQL gateway
- [ ] Implement CQRS pattern

---

## 🔍 Debugging Tips

### Viewing Logs

```bash
# Все сервисы
docker-compose logs -f

# Конкретный сервис
docker-compose logs -f user-service

# С timestamp
docker-compose logs -f --timestamps
```

### Common Issues

**Problem:** gRPC connection refused
```bash
# Check service is running
docker-compose ps

# Check logs
docker-compose logs user-service

# Verify port is exposed
netstat -an | grep 8081
```

**Problem:** WebSocket не подключается
```bash
# Check API Gateway logs
docker-compose logs api-gateway

# Verify WebSocket endpoint
wscat -c ws://localhost:8080/ws
```

---

## 📚 Next Steps

После завершения этого проекта:

1. **Deploy to Cloud**
   - Kubernetes deployment
   - Cloud-native services (AWS, GCP)

2. **Add Observability**
   - Distributed tracing (Jaeger)
   - Metrics (Prometheus + Grafana)
   - Centralized logging (ELK stack)

3. **Enhance Architecture**
   - Service mesh (Istio)
   - API versioning
   - Blue-green deployments

4. **Переход к [Этапу 3: Pet Project](../stage-3-pet-project/README.md)**

---

**Удачи в изучении микросервисов! 🚀**
