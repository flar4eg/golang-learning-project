# 🔗 Service Communication Patterns

> Детальное описание коммуникации между микросервисами

---

## 📋 Типы коммуникации

### 1. gRPC (Синхронная)
- **Когда:** Request-Response, нужен немедленный ответ
- **Пример:** API Gateway → User Service

### 2. Redis Pub/Sub (Асинхронная)
- **Когда:** Fire-and-forget, notifications
- **Пример:** Order Service → Notification Service

### 3. WebSocket (Real-time Push)
- **Когда:** Server-to-client push notifications
- **Пример:** API Gateway → Frontend

---

## 🚀 gRPC Communication

### Protocol Buffers (Protobuf)

**Определение:** Язык для описания структуры данных (schema).

**Пример: user.proto**
```protobuf
syntax = "proto3";

package user;

option go_package = "github.com/yourorg/ecommerce/proto/user";

// User Service - gRPC service definition
service UserService {
  // Get user by ID
  rpc GetUser(GetUserRequest) returns (UserResponse);

  // Validate JWT token
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);

  // Create new user
  rpc CreateUser(CreateUserRequest) returns (UserResponse);
}

// Request messages
message GetUserRequest {
  string user_id = 1;
}

message ValidateTokenRequest {
  string token = 1;
}

message CreateUserRequest {
  string email = 1;
  string password = 2;
  string name = 3;
}

// Response messages
message UserResponse {
  string user_id = 1;
  string email = 2;
  string name = 3;
  string created_at = 4;
}

message ValidateTokenResponse {
  bool valid = 1;
  string user_id = 2;
  string error_message = 3;
}
```

**Code Generation:**
```bash
# С использованием buf
buf generate

# Или protoc напрямую
protoc --go_out=. --go-grpc_out=. proto/user/user.proto
```

**Generated код:**
- `user.pb.go` - message types
- `user_grpc.pb.go` - service interface и client

---

### gRPC Server Implementation

**User Service:**
```go
// internal/grpc/server.go

// Server implements UserServiceServer interface
type Server struct {
    pb.UnimplementedUserServiceServer
    userService *service.UserService
    logger      *zap.Logger
}

func NewServer(userService *service.UserService, logger *zap.Logger) *Server {
    return &Server{
        userService: userService,
        logger:      logger,
    }
}

// GetUser implements UserServiceServer.GetUser
func (s *Server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {
    // Validate request
    if req.UserId == "" {
        return nil, status.Error(codes.InvalidArgument, "user_id is required")
    }

    // Call application layer
    user, err := s.userService.GetUser(ctx, req.UserId)
    if err != nil {
        // Map domain errors to gRPC status codes
        if errors.Is(err, domain.ErrNotFound) {
            return nil, status.Error(codes.NotFound, "user not found")
        }
        s.logger.Error("failed to get user", zap.Error(err))
        return nil, status.Error(codes.Internal, "internal server error")
    }

    // Convert domain model to protobuf message
    return &pb.UserResponse{
        UserId:    user.ID,
        Email:     user.Email,
        Name:      user.Name,
        CreatedAt: user.CreatedAt.Format(time.RFC3339),
    }, nil
}

// ValidateToken implements UserServiceServer.ValidateToken
func (s *Server) ValidateToken(ctx context.Context, req *pb.ValidateTokenRequest) (*pb.ValidateTokenResponse, error) {
    userID, err := s.userService.ValidateToken(ctx, req.Token)
    if err != nil {
        return &pb.ValidateTokenResponse{
            Valid:        false,
            ErrorMessage: err.Error(),
        }, nil // Не возвращаем gRPC error, а структурированный ответ
    }

    return &pb.ValidateTokenResponse{
        Valid:  true,
        UserId: userID,
    }, nil
}

// Start gRPC server
func Start(port int, server *Server, logger *zap.Logger) error {
    lis, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
    if err != nil {
        return fmt.Errorf("failed to listen: %w", err)
    }

    grpcServer := grpc.NewServer(
        grpc.UnaryInterceptor(loggingInterceptor(logger)),
    )

    pb.RegisterUserServiceServer(grpcServer, server)

    logger.Info("gRPC server starting", zap.Int("port", port))

    return grpcServer.Serve(lis)
}
```

---

### gRPC Client Implementation

**API Gateway:**
```go
// internal/grpc/user_client.go

type UserClient struct {
    client pb.UserServiceClient
    conn   *grpc.ClientConn
    logger *zap.Logger
}

func NewUserClient(address string, logger *zap.Logger) (*UserClient, error) {
    // Establish connection
    conn, err := grpc.Dial(
        address,
        grpc.WithTransportCredentials(insecure.NewCredentials()),
        grpc.WithUnaryInterceptor(clientLoggingInterceptor(logger)),
    )
    if err != nil {
        return nil, fmt.Errorf("failed to connect to user service: %w", err)
    }

    client := pb.NewUserServiceClient(conn)

    return &UserClient{
        client: client,
        conn:   conn,
        logger: logger,
    }, nil
}

// Close connection
func (c *UserClient) Close() error {
    return c.conn.Close()
}

// GetUser calls User Service
func (c *UserClient) GetUser(ctx context.Context, userID string) (*pb.UserResponse, error) {
    // Add timeout to context
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    resp, err := c.client.GetUser(ctx, &pb.GetUserRequest{
        UserId: userID,
    })

    if err != nil {
        // Check for specific gRPC errors
        st, ok := status.FromError(err)
        if ok {
            switch st.Code() {
            case codes.NotFound:
                return nil, ErrUserNotFound
            case codes.InvalidArgument:
                return nil, ErrInvalidArgument
            case codes.DeadlineExceeded:
                c.logger.Error("user service timeout")
                return nil, ErrTimeout
            default:
                c.logger.Error("user service error", zap.Error(err))
                return nil, err
            }
        }
        return nil, err
    }

    return resp, nil
}

// ValidateToken validates JWT token
func (c *UserClient) ValidateToken(ctx context.Context, token string) (string, error) {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()

    resp, err := c.client.ValidateToken(ctx, &pb.ValidateTokenRequest{
        Token: token,
    })

    if err != nil {
        return "", err
    }

    if !resp.Valid {
        return "", errors.New(resp.ErrorMessage)
    }

    return resp.UserId, nil
}
```

**Использование в HTTP Handler:**
```go
// API Gateway handler
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
    // 1. Validate JWT через User Service (gRPC)
    token := extractToken(r)
    userID, err := h.userClient.ValidateToken(r.Context(), token)
    if err != nil {
        http.Error(w, "unauthorized", http.StatusUnauthorized)
        return
    }

    // 2. Parse request
    var req CreateOrderRequest
    json.NewDecoder(r.Body).Decode(&req)

    // 3. Call Order Service (gRPC)
    orderResp, err := h.orderClient.CreateOrder(r.Context(), &pb.CreateOrderRequest{
        UserId: userID,
        Items:  convertItems(req.Items),
    })

    if err != nil {
        http.Error(w, "failed to create order", http.StatusInternalServerError)
        return
    }

    // 4. Return JSON response
    json.NewEncoder(w).Encode(orderResp)
}
```

---

### gRPC Interceptors (Middleware)

**Server Interceptor (Logging):**
```go
func loggingInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
    return func(
        ctx context.Context,
        req interface{},
        info *grpc.UnaryServerInfo,
        handler grpc.UnaryHandler,
    ) (interface{}, error) {
        start := time.Now()

        // Call handler
        resp, err := handler(ctx, req)

        // Log after completion
        duration := time.Since(start)

        if err != nil {
            logger.Error("gRPC call failed",
                zap.String("method", info.FullMethod),
                zap.Duration("duration", duration),
                zap.Error(err),
            )
        } else {
            logger.Info("gRPC call succeeded",
                zap.String("method", info.FullMethod),
                zap.Duration("duration", duration),
            )
        }

        return resp, err
    }
}
```

**Client Interceptor (Retry):**
```go
func retryInterceptor(maxRetries int) grpc.UnaryClientInterceptor {
    return func(
        ctx context.Context,
        method string,
        req, reply interface{},
        cc *grpc.ClientConn,
        invoker grpc.UnaryInvoker,
        opts ...grpc.CallOption,
    ) error {
        var err error
        for i := 0; i < maxRetries; i++ {
            err = invoker(ctx, method, req, reply, cc, opts...)
            if err == nil {
                return nil
            }

            // Check if retryable
            st, ok := status.FromError(err)
            if ok && (st.Code() == codes.Unavailable || st.Code() == codes.DeadlineExceeded) {
                // Exponential backoff
                backoff := time.Duration(1<<i) * time.Second
                time.Sleep(backoff)
                continue
            }

            // Non-retryable error
            return err
        }
        return err
    }
}
```

---

### gRPC Error Handling

**gRPC Status Codes:**
```go
import "google.golang.org/grpc/codes"
import "google.golang.org/grpc/status"

// Mapping domain errors to gRPC codes
switch {
case errors.Is(err, domain.ErrNotFound):
    return nil, status.Error(codes.NotFound, "resource not found")

case errors.Is(err, domain.ErrInvalidInput):
    return nil, status.Error(codes.InvalidArgument, err.Error())

case errors.Is(err, domain.ErrUnauthorized):
    return nil, status.Error(codes.Unauthenticated, "not authenticated")

case errors.Is(err, domain.ErrForbidden):
    return nil, status.Error(codes.PermissionDenied, "permission denied")

case errors.Is(err, domain.ErrConflict):
    return nil, status.Error(codes.AlreadyExists, "already exists")

default:
    logger.Error("internal error", zap.Error(err))
    return nil, status.Error(codes.Internal, "internal server error")
}
```

---

## 📡 Redis Pub/Sub (Events)

### Event Publisher

**Order Service:**
```go
// internal/events/publisher.go

type EventPublisher struct {
    redisClient *redis.Client
    logger      *zap.Logger
}

func NewEventPublisher(redisClient *redis.Client, logger *zap.Logger) *EventPublisher {
    return &EventPublisher{
        redisClient: redisClient,
        logger:      logger,
    }
}

// Event structure
type Event struct {
    EventType string                 `json:"event_type"`
    EventID   string                 `json:"event_id"`
    Timestamp time.Time              `json:"timestamp"`
    Data      map[string]interface{} `json:"data"`
}

// Publish event to Redis channel
func (p *EventPublisher) Publish(channel string, event Event) error {
    // Serialize event to JSON
    eventJSON, err := json.Marshal(event)
    if err != nil {
        return fmt.Errorf("failed to marshal event: %w", err)
    }

    // Publish to Redis
    err = p.redisClient.Publish(context.Background(), channel, eventJSON).Err()
    if err != nil {
        p.logger.Error("failed to publish event",
            zap.String("channel", channel),
            zap.Error(err),
        )
        return fmt.Errorf("failed to publish event: %w", err)
    }

    p.logger.Info("event published",
        zap.String("channel", channel),
        zap.String("event_type", event.EventType),
        zap.String("event_id", event.EventID),
    )

    return nil
}

// Usage in Order Service
func (s *OrderService) CreateOrder(ctx context.Context, dto CreateOrderDTO) (*Order, error) {
    // Create order
    order := /* ... */
    if err := s.orderRepo.Create(ctx, order); err != nil {
        return nil, err
    }

    // Publish event (асинхронно, не блокируем создание заказа)
    event := Event{
        EventType: "order.created",
        EventID:   uuid.New().String(),
        Timestamp: time.Now(),
        Data: map[string]interface{}{
            "order_id":     order.ID,
            "user_id":      order.UserID,
            "total_amount": order.TotalAmount,
            "items":        order.Items,
        },
    }

    // Publish в отдельной goroutine
    go func() {
        if err := s.eventPublisher.Publish("order.created", event); err != nil {
            s.logger.Error("failed to publish order.created event", zap.Error(err))
        }
    }()

    return order, nil
}
```

---

### Event Subscriber

**Notification Service:**
```go
// internal/subscriber/subscriber.go

type EventSubscriber struct {
    redisClient   *redis.Client
    logger        *zap.Logger
    wsHub         *websocket.Hub
    handlers      map[string]EventHandler
}

type EventHandler func(Event) error

func NewEventSubscriber(redisClient *redis.Client, logger *zap.Logger, wsHub *websocket.Hub) *EventSubscriber {
    return &EventSubscriber{
        redisClient: redisClient,
        logger:      logger,
        wsHub:       wsHub,
        handlers:    make(map[string]EventHandler),
    }
}

// Register handler for event type
func (s *EventSubscriber) RegisterHandler(eventType string, handler EventHandler) {
    s.handlers[eventType] = handler
}

// Start subscribing to channels
func (s *EventSubscriber) Start(ctx context.Context, channels ...string) error {
    pubsub := s.redisClient.Subscribe(ctx, channels...)
    defer pubsub.Close()

    s.logger.Info("started subscribing", zap.Strings("channels", channels))

    // Receive messages
    ch := pubsub.Channel()

    for {
        select {
        case msg := <-ch:
            s.handleMessage(msg)

        case <-ctx.Done():
            s.logger.Info("subscription cancelled")
            return nil
        }
    }
}

func (s *EventSubscriber) handleMessage(msg *redis.Message) {
    var event Event
    if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
        s.logger.Error("failed to unmarshal event", zap.Error(err))
        return
    }

    // Check if already processed (idempotency)
    if s.isProcessed(event.EventID) {
        s.logger.Info("event already processed", zap.String("event_id", event.EventID))
        return
    }

    // Find handler
    handler, exists := s.handlers[event.EventType]
    if !exists {
        s.logger.Warn("no handler for event type", zap.String("event_type", event.EventType))
        return
    }

    // Process event
    if err := handler(event); err != nil {
        s.logger.Error("failed to handle event",
            zap.String("event_type", event.EventType),
            zap.Error(err),
        )
        return
    }

    // Mark as processed
    s.markAsProcessed(event.EventID)

    s.logger.Info("event processed successfully",
        zap.String("event_type", event.EventType),
        zap.String("event_id", event.EventID),
    )
}

// Idempotency tracking (simple implementation with Redis)
func (s *EventSubscriber) isProcessed(eventID string) bool {
    key := fmt.Sprintf("processed_event:%s", eventID)
    exists, _ := s.redisClient.Exists(context.Background(), key).Result()
    return exists > 0
}

func (s *EventSubscriber) markAsProcessed(eventID string) {
    key := fmt.Sprintf("processed_event:%s", eventID)
    // TTL 7 days
    s.redisClient.Set(context.Background(), key, "1", 7*24*time.Hour)
}

// main.go
func main() {
    // ...
    subscriber := NewEventSubscriber(redisClient, logger, wsHub)

    // Register handlers
    subscriber.RegisterHandler("order.created", func(event Event) error {
        return handleOrderCreated(event, wsHub)
    })

    subscriber.RegisterHandler("order.status_changed", func(event Event) error {
        return handleOrderStatusChanged(event, wsHub)
    })

    // Start subscribing
    go subscriber.Start(context.Background(), "order.created", "order.status_changed")

    // ...
}

func handleOrderCreated(event Event, wsHub *websocket.Hub) error {
    // Extract data
    userID := event.Data["user_id"].(string)
    orderID := event.Data["order_id"].(string)

    // Send WebSocket notification
    message := websocket.Message{
        Type: "order_created",
        Data: map[string]interface{}{
            "order_id": orderID,
            "message":  "Ваш заказ создан!",
        },
    }

    wsHub.SendToUser(userID, message)

    // Could also send email (stub)
    log.Info("would send email notification", zap.String("user_id", userID))

    return nil
}
```

---

## 🌐 WebSocket Communication

### WebSocket Hub (API Gateway)

```go
// internal/websocket/hub.go

type Hub struct {
    clients    map[string]*Client // user_id -> Client
    broadcast  chan Message
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}

type Client struct {
    UserID string
    conn   *websocket.Conn
    send   chan []byte
    hub    *Hub
}

type Message struct {
    Type string                 `json:"type"`
    Data map[string]interface{} `json:"data"`
}

func NewHub() *Hub {
    return &Hub{
        clients:    make(map[string]*Client),
        broadcast:  make(chan Message, 256),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}

// Run hub main loop
func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client.UserID] = client
            h.mu.Unlock()
            log.Info("client connected", zap.String("user_id", client.UserID))

        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client.UserID]; ok {
                delete(h.clients, client.UserID)
                close(client.send)
            }
            h.mu.Unlock()
            log.Info("client disconnected", zap.String("user_id", client.UserID))

        case message := <-h.broadcast:
            // Send to all clients (broadcast)
            h.mu.RLock()
            for _, client := range h.clients {
                select {
                case client.send <- mustMarshal(message):
                default:
                    // Client buffer full, disconnect
                    close(client.send)
                    delete(h.clients, client.UserID)
                }
            }
            h.mu.RUnlock()
        }
    }
}

// SendToUser sends message to specific user
func (h *Hub) SendToUser(userID string, message Message) {
    h.mu.RLock()
    client, exists := h.clients[userID]
    h.mu.RUnlock()

    if exists {
        data := mustMarshal(message)
        select {
        case client.send <- data:
            // Message sent
        default:
            // Buffer full, disconnect client
            h.unregister <- client
        }
    }
}

// Client read pump
func (c *Client) readPump() {
    defer func() {
        c.hub.unregister <- c
        c.conn.Close()
    }()

    for {
        _, message, err := c.conn.ReadMessage()
        if err != nil {
            break
        }

        // Handle incoming messages (ping/pong, etc.)
        log.Debug("received message", zap.ByteString("message", message))
    }
}

// Client write pump
func (c *Client) writePump() {
    defer c.conn.Close()

    for message := range c.send {
        if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
            break
        }
    }
}
```

**WebSocket Handler:**
```go
// Handle WebSocket connections
func (h *Handler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
    // Upgrade HTTP connection to WebSocket
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Error("failed to upgrade connection", zap.Error(err))
        return
    }

    // Extract user_id from token
    token := r.URL.Query().Get("token")
    userID, err := h.validateToken(token)
    if err != nil {
        conn.Close()
        return
    }

    // Create client
    client := &Client{
        UserID: userID,
        conn:   conn,
        send:   make(chan []byte, 256),
        hub:    h.hub,
    }

    // Register client
    h.hub.register <- client

    // Start goroutines
    go client.writePump()
    go client.readPump()
}
```

---

### Frontend WebSocket Client

```javascript
// services/websocket.js

class WebSocketClient {
  constructor(url, token) {
    this.url = url;
    this.token = token;
    this.ws = null;
    this.handlers = new Map();
  }

  connect() {
    this.ws = new WebSocket(`${this.url}?token=${this.token}`);

    this.ws.onopen = () => {
      console.log('WebSocket connected');
    };

    this.ws.onmessage = (event) => {
      const message = JSON.parse(event.data);
      this.handleMessage(message);
    };

    this.ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    this.ws.onclose = () => {
      console.log('WebSocket disconnected');
      // Reconnect after 5 seconds
      setTimeout(() => this.connect(), 5000);
    };
  }

  handleMessage(message) {
    const handler = this.handlers.get(message.type);
    if (handler) {
      handler(message.data);
    }
  }

  on(type, handler) {
    this.handlers.set(type, handler);
  }

  disconnect() {
    if (this.ws) {
      this.ws.close();
    }
  }
}

// Usage in React
function App() {
  const [notifications, setNotifications] = useState([]);

  useEffect(() => {
    const token = localStorage.getItem('token');
    const ws = new WebSocketClient('ws://localhost:8080/ws', token);

    ws.on('order_created', (data) => {
      setNotifications(prev => [...prev, {
        type: 'success',
        message: data.message
      }]);
    });

    ws.on('order_status_changed', (data) => {
      setNotifications(prev => [...prev, {
        type: 'info',
        message: data.message
      }]);
    });

    ws.connect();

    return () => ws.disconnect();
  }, []);

  return (
    <div>
      {notifications.map((notif, i) => (
        <Notification key={i} type={notif.type} message={notif.message} />
      ))}
    </div>
  );
}
```

---

## 📊 Comparison Table

| Feature | gRPC | Redis Pub/Sub | WebSocket |
|---------|------|---------------|-----------|
| **Communication** | Bidirectional | One-way (publish) | Bidirectional |
| **Protocol** | HTTP/2 + Protobuf | Redis Protocol | WebSocket |
| **Use Case** | Service-to-service | Event notification | Server → Client push |
| **Latency** | Low (binary) | Very low (in-memory) | Low (persistent connection) |
| **Persistence** | No | No (unless configured) | No |
| **Guaranteed Delivery** | Yes (RPC) | No (at-most-once) | No (connection-based) |
| **Suitable for** | Sync requests | Async events | Real-time updates |

---

## 🎯 Best Practices

### gRPC
- ✅ Always use context with timeout
- ✅ Implement interceptors for logging, tracing
- ✅ Use structured error codes (codes.NotFound, etc.)
- ✅ Version your .proto files
- ✅ Implement retry with exponential backoff

### Redis Pub/Sub
- ✅ Implement idempotency (check event_id)
- ✅ Include timestamp in events
- ✅ Use structured event schema
- ✅ Monitor Redis pub/sub channels
- ✅ Consider upgrading to RabbitMQ/Kafka for production

### WebSocket
- ✅ Authenticate connections (token in query or first message)
- ✅ Implement ping/pong for connection health
- ✅ Auto-reconnect on client side
- ✅ Buffer messages (don't block)
- ✅ Implement graceful shutdown

---

**Правильная коммуникация между сервисами - ключ к успешной микросервисной архитектуре!**
