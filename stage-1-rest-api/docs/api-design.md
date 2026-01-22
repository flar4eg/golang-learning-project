# 📋 API Design Documentation

> Детальное описание REST API дизайна для Task Management System

---

## 🎯 API Design Principles

### RESTful Design

1. **Resource-based URLs:** `/api/v1/projects` (не `/api/v1/getProjects`)
2. **HTTP методы для операций:** GET, POST, PUT, PATCH, DELETE
3. **Правильные status codes:** 200, 201, 400, 404, 500, etc.
4. **JSON формат:** Request и response в JSON
5. **Версионирование:** `/api/v1/` в URL

### Соглашения

- **Существительные во множественном числе:** `/projects`, `/tasks`
- **Kebab-case для URLs:** `/api/v1/my-resource`
- **camelCase для JSON полей:** `{"userId": "123"}`
- **Pagination для списков:** `?limit=20&offset=0`
- **Filtering через query params:** `?status=todo&priority=high`

---

## 🔗 Endpoints

### 1. Authentication

#### POST /api/v1/auth/register
Регистрация нового пользователя

**Request:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!",
  "name": "John Doe"
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "name": "John Doe",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

**Errors:**
- `400 Bad Request` - invalid input (validation error)
- `409 Conflict` - email already exists

---

#### POST /api/v1/auth/login
Вход и получение JWT токена

**Request:**
```json
{
  "email": "user@example.com",
  "password": "SecurePass123!"
}
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer",
    "expires_in": 3600
  }
}
```

**Errors:**
- `400 Bad Request` - invalid input
- `401 Unauthorized` - invalid credentials

---

### 2. Users

#### GET /api/v1/users/me
Получить профиль текущего пользователя

**Headers:**
```
Authorization: Bearer <access_token>
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "user@example.com",
    "name": "John Doe",
    "created_at": "2024-01-15T10:30:00Z"
  }
}
```

**Errors:**
- `401 Unauthorized` - missing or invalid token

---

### 3. Projects

#### GET /api/v1/projects
Список проектов пользователя (с пагинацией и фильтрацией)

**Query Parameters:**
- `limit` (int, default: 20) - количество элементов
- `offset` (int, default: 0) - смещение для пагинации
- `sort` (string, default: "created_at") - поле для сортировки
- `order` (string, default: "desc") - направление сортировки (asc/desc)
- `search` (string, optional) - поиск по названию

**Example:**
```
GET /api/v1/projects?limit=10&offset=0&sort=name&order=asc&search=web
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "proj-1",
      "name": "Website Redesign",
      "description": "Redesign company website",
      "owner_id": "user-1",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z",
      "tasks_count": 12
    }
  ],
  "meta": {
    "total": 25,
    "limit": 10,
    "offset": 0
  }
}
```

---

#### POST /api/v1/projects
Создать новый проект

**Request:**
```json
{
  "name": "Mobile App Development",
  "description": "Develop iOS and Android apps"
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "data": {
    "id": "proj-2",
    "name": "Mobile App Development",
    "description": "Develop iOS and Android apps",
    "owner_id": "user-1",
    "created_at": "2024-01-16T14:20:00Z",
    "updated_at": "2024-01-16T14:20:00Z",
    "tasks_count": 0
  }
}
```

**Errors:**
- `400 Bad Request` - validation error (name required, etc.)
- `401 Unauthorized` - not authenticated

---

#### GET /api/v1/projects/:id
Получить проект по ID

**Response:** `200 OK`
```json
{
  "success": true,
  "data": {
    "id": "proj-1",
    "name": "Website Redesign",
    "description": "Redesign company website",
    "owner_id": "user-1",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z",
    "tasks_count": 12
  }
}
```

**Errors:**
- `404 Not Found` - project not found
- `403 Forbidden` - user не владелец проекта

---

#### PUT /api/v1/projects/:id
Обновить проект полностью

**Request:**
```json
{
  "name": "Website Redesign v2",
  "description": "Updated description"
}
```

**Response:** `200 OK`

**Errors:**
- `400 Bad Request` - validation error
- `403 Forbidden` - not owner
- `404 Not Found` - project not found

---

#### DELETE /api/v1/projects/:id
Удалить проект

**Response:** `204 No Content`

**Errors:**
- `403 Forbidden` - not owner
- `404 Not Found` - project not found

**Note:** При удалении проекта также удаляются все связанные задачи (cascade delete)

---

### 4. Tasks

#### GET /api/v1/projects/:id/tasks
Получить задачи проекта

**Query Parameters:**
- `limit`, `offset` - пагинация
- `status` (enum: todo, in_progress, done, archived) - фильтр по статусу
- `priority` (enum: low, medium, high, urgent) - фильтр по приоритету
- `sort` - сортировка
- `search` - поиск по title/description

**Example:**
```
GET /api/v1/projects/proj-1/tasks?status=todo&priority=high&limit=20
```

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "task-1",
      "project_id": "proj-1",
      "title": "Design homepage mockup",
      "description": "Create Figma mockups for homepage",
      "status": "todo",
      "priority": "high",
      "tags": ["design", "ui"],
      "created_at": "2024-01-15T11:00:00Z",
      "updated_at": "2024-01-15T11:00:00Z"
    }
  ],
  "meta": {
    "total": 12,
    "limit": 20,
    "offset": 0
  }
}
```

---

#### POST /api/v1/projects/:id/tasks
Создать задачу в проекте

**Request:**
```json
{
  "title": "Implement user authentication",
  "description": "Add JWT auth to backend API",
  "priority": "high"
}
```

**Response:** `201 Created`
```json
{
  "success": true,
  "data": {
    "id": "task-2",
    "project_id": "proj-1",
    "title": "Implement user authentication",
    "description": "Add JWT auth to backend API",
    "status": "todo",
    "priority": "high",
    "tags": [],
    "created_at": "2024-01-16T09:00:00Z",
    "updated_at": "2024-01-16T09:00:00Z"
  }
}
```

**Errors:**
- `400 Bad Request` - validation (title required)
- `403 Forbidden` - user не владелец проекта
- `404 Not Found` - project not found

---

#### GET /api/v1/tasks/:id
Получить задачу по ID

**Response:** `200 OK`

**Errors:**
- `403 Forbidden` - task не принадлежит проектам пользователя
- `404 Not Found` - task not found

---

#### PUT /api/v1/tasks/:id
Обновить задачу полностью

**Request:**
```json
{
  "title": "Updated title",
  "description": "Updated description",
  "status": "in_progress",
  "priority": "medium"
}
```

**Response:** `200 OK`

---

#### PATCH /api/v1/tasks/:id/status
Изменить только статус задачи (partial update)

**Request:**
```json
{
  "status": "done"
}
```

**Response:** `200 OK`

**Note:** PATCH используется для partial update, PUT - для полного обновления

---

#### DELETE /api/v1/tasks/:id
Удалить задачу

**Response:** `204 No Content`

---

### 5. Tags

#### GET /api/v1/tags
Получить все теги пользователя

**Response:** `200 OK`
```json
{
  "success": true,
  "data": [
    {
      "id": "tag-1",
      "name": "frontend",
      "color": "#3b82f6"
    },
    {
      "id": "tag-2",
      "name": "backend",
      "color": "#10b981"
    }
  ]
}
```

---

#### POST /api/v1/tasks/:id/tags
Добавить тег к задаче

**Request:**
```json
{
  "tag_name": "urgent",
  "color": "#ef4444"
}
```

**Response:** `200 OK`

**Note:** Если тег с таким именем уже существует - используется существующий, если нет - создается новый

---

#### DELETE /api/v1/tasks/:taskId/tags/:tagId
Удалить тег из задачи

**Response:** `204 No Content`

**Note:** Тег удаляется только из этой задачи, сам тег остается в системе

---

## 📊 Response Format

### Success Response

```json
{
  "success": true,
  "data": { /* resource data */ }
}
```

Для списков:
```json
{
  "success": true,
  "data": [ /* array of resources */ ],
  "meta": {
    "total": 100,
    "limit": 20,
    "offset": 0
  }
}
```

### Error Response

```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Validation failed",
    "details": [
      {
        "field": "email",
        "message": "invalid email format"
      }
    ]
  }
}
```

---

## 🔢 HTTP Status Codes

### 2xx Success

- **200 OK** - успешный GET, PUT, PATCH
- **201 Created** - успешный POST (создание ресурса)
- **204 No Content** - успешный DELETE

### 4xx Client Errors

- **400 Bad Request** - невалидный request body или query params
- **401 Unauthorized** - отсутствует или невалидный JWT токен
- **403 Forbidden** - authenticated, но нет прав на ресурс
- **404 Not Found** - ресурс не найден
- **409 Conflict** - конфликт (например, email уже существует)
- **422 Unprocessable Entity** - семантически невалидный запрос

### 5xx Server Errors

- **500 Internal Server Error** - ошибка на сервере
- **503 Service Unavailable** - сервис временно недоступен

---

## 🔐 Authentication Flow

### 1. Registration
```
Client -> POST /api/v1/auth/register
       <- 201 Created {user data}
```

### 2. Login
```
Client -> POST /api/v1/auth/login
       <- 200 OK {access_token, refresh_token}
```

### 3. Authenticated Requests
```
Client -> GET /api/v1/projects
          Header: Authorization: Bearer <access_token>
       <- 200 OK {projects}
```

### 4. Token Refresh (когда access_token истек)
```
Client -> POST /api/v1/auth/refresh
          Body: {refresh_token}
       <- 200 OK {new access_token}
```

**Token Lifetimes:**
- Access Token: 1 час
- Refresh Token: 7 дней

---

## 🎯 Design Decisions

### 1. Почему `/projects/:id/tasks` вместо `/tasks?project_id=:id`?

**Nested resources показывают ownership:**
- ✅ Явно показывает что tasks принадлежат project
- ✅ Удобнее для RESTful design
- ✅ Легче применить authorization (проверить доступ к проекту)

**Когда использовать flat structure:**
- Если нужен глобальный поиск по всем tasks пользователя: `GET /api/v1/tasks?search=...`

### 2. PUT vs PATCH

**PUT** - полное обновление ресурса:
```json
PUT /api/v1/tasks/123
{
  "title": "New title",
  "description": "New description",
  "status": "done",
  "priority": "high"
}
```

**PATCH** - частичное обновление:
```json
PATCH /api/v1/tasks/123/status
{
  "status": "done"
}
```

**Решение:** Используем оба
- PUT для полного обновления задачи
- PATCH для изменения только статуса (частый use case)

### 3. Pagination: Offset vs Cursor-based

**Выбрано:** Offset-based (`?limit=20&offset=40`)

**Преимущества:**
- ✅ Проще реализовать
- ✅ Можно перейти на любую страницу
- ✅ Подходит для UI с номерами страниц

**Недостатки:**
- ❌ Performance проблемы на больших offset
- ❌ Может пропустить/дублировать элементы при изменении данных

**Cursor-based альтернатива:**
```
GET /api/v1/projects?limit=20&cursor=<encoded_cursor>
```
- Лучше для бесконечного скролла
- Лучше performance
- Сложнее реализация

### 4. Error Code Format

**Выбрано:** Enum error codes + human-readable message

```json
{
  "error": {
    "code": "EMAIL_ALREADY_EXISTS",
    "message": "User with this email already exists"
  }
}
```

**Преимущества:**
- ✅ Клиент может обрабатывать по `code`
- ✅ `message` для отображения пользователю
- ✅ Поддержка i18n (клиент может переводить по `code`)

---

## 📚 Additional Resources

- [REST API Design Best Practices](https://stackoverflow.blog/2020/03/02/best-practices-for-rest-api-design/)
- [HTTP Status Codes](https://httpstatuses.com/)
- [JSON API Specification](https://jsonapi.org/)

---

## ✅ Checklist для новых endpoints

При добавлении нового endpoint проверьте:

- [ ] RESTful URL (существительное во множественном числе)
- [ ] Правильный HTTP метод
- [ ] Request/Response примеры документированы
- [ ] Все возможные error codes описаны
- [ ] Authentication требования указаны
- [ ] Pagination для списков (если применимо)
- [ ] Filtering/Sorting параметры документированы
- [ ] Swagger annotations добавлены
- [ ] Тесты написаны

**Используйте этот API design как reference при разработке новых endpoints!**
