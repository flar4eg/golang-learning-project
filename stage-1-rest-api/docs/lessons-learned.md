# 📝 Lessons Learned - Stage 1

> Заметки, находки и инсайты в процессе разработки Task Management REST API

---

## 🎯 Как использовать этот файл

Это **живой документ** для записи ваших находок в процессе обучения и разработки:

- ✅ Проблемы, с которыми столкнулись, и их решения
- ✅ Интересные Go идиомы, которые открыли
- ✅ Best practices, которые применили
- ✅ Архитектурные решения и их обоснование
- ✅ Что было сложно и почему
- ✅ Рефакторинги и их причины

**Заполняйте по мере разработки проекта!**

---

## 📋 Template для заметок

### Проблема / Вопрос
[Описание проблемы или вопроса]

### Контекст
[Что делали, когда столкнулись с проблемой]

### Решение
[Как решили проблему]

### Что узнали
[Инсайты, которые получили]

### Код (если применимо)
```go
// Пример кода
```

---

## 🔍 Примеры заметок

### Пример 1: Error Wrapping

**Проблема:**
Как правильно оборачивать ошибки, чтобы потом можно было проверять их тип?

**Решение:**
Использовать `fmt.Errorf` с `%w` verb (Go 1.13+)

```go
// ❌ Неправильно - теряем информацию о типе ошибки
if err != nil {
    return fmt.Errorf("failed to create user: %v", err)
}

// ✅ Правильно - можем использовать errors.Is() позже
if err != nil {
    return fmt.Errorf("failed to create user: %w", err)
}
```

**Что узнали:**
- `%w` сохраняет wrapped error
- Можно использовать `errors.Is()` и `errors.As()` для проверки типа
- Domain errors можно проверять в handler layer

---

### Пример 2: Context Propagation

**Проблема:**
Нужно передать user_id из middleware в handler, а затем в service layer.

**Решение:**
Использовать `context.WithValue()` в middleware, извлекать через `ctx.Value()` в handler.

```go
// Middleware
userID := claims["user_id"].(string)
ctx := context.WithValue(r.Context(), "user_id", userID)
r = r.WithContext(ctx)

// Handler
userID := r.Context().Value("user_id").(string)
```

**Что узнали:**
- Context - правильный способ передачи request-scoped values
- Не хранить context в структурах!
- Context должен быть первым параметром функции

---

### Пример 3: GORM Preload для N+1 Problem

**Проблема:**
При получении проектов делали N+1 запросов для подсчета задач.

**Решение:**
Использовать GORM Preload или computed field.

```go
// ❌ N+1 problem
projects, _ := db.Find(&projects).Error
for _, project := range projects {
    db.Model(&Task{}).Where("project_id = ?", project.ID).Count(&count)
}

// ✅ Решение 1: Preload
db.Preload("Tasks").Find(&projects)

// ✅ Решение 2: Subquery
db.Select("projects.*, (SELECT COUNT(*) FROM tasks WHERE project_id = projects.id) as tasks_count").
   Find(&projects)
```

---

## 📚 Ваши заметки

_(Заполните в процессе разработки)_

---

### [Дата] - [Тема заметки]

**Проблема:**

**Решение:**

**Что узнали:**

**Код:**
```go

```

---

### [Дата] - [Тема заметки]

**Проблема:**

**Решение:**

**Что узнали:**

---

## 💡 Инсайты

### Go Idioms

- [ ] Всегда проверяйте ошибки
- [ ] Используйте defer для cleanup
- [ ] Interfaces в Go - implicit (не нужно объявлять что тип реализует интерфейс)
- [ ] Accept interfaces, return structs
- [ ] Goroutines дешевые, но каналы нужно закрывать
- [ ] ...

### Clean Architecture

- [ ] Dependency Rule - зависимости внутрь
- [ ] Domain layer - чистая бизнес-логика, без внешних зависимостей
- [ ] Repository Pattern - абстракция доступа к данным
- [ ] ...

### Testing

- [ ] Table-driven tests - Go идиома для тестирования множества кейсов
- [ ] Mocks - для изоляции unit tests
- [ ] Testcontainers - для integration tests с реальной БД
- [ ] ...

---

## 🔄 Рефакторинги

### [Дата] - [Название рефакторинга]

**Было:**
```go
// Старый код
```

**Стало:**
```go
// Новый код
```

**Причина:**
[Почему сделали рефакторинг]

---

## ❓ Вопросы для исследования

- [ ] Как правильно организовать миграции в production?
- [ ] Нужен ли database/sql connection pool tuning?
- [ ] Как лучше организовать integration tests?
- [ ] Как деплоить Go приложение на AWS/GCP?
- [ ] ...

---

## 📈 Progress Tracking

### Week 1
- [ ] Настроил проект, структуру папок
- [ ] Реализовал domain layer
- [ ] Написал первые repository
- [ ] ...

### Week 2
- [ ] HTTP handlers
- [ ] JWT authentication
- [ ] Middleware
- [ ] ...

### Week 3
- [ ] Unit tests
- [ ] Integration tests
- [ ] Docker setup
- [ ] ...

### Week 4
- [ ] Swagger documentation
- [ ] Refactoring
- [ ] Final touches
- [ ] ...

---

## 🎓 Key Takeaways

_(Заполните после завершения проекта)_

### Что узнал о Go:

### Что узнал о Clean Architecture:

### Что узнал о REST API:

### Что было сложнее всего:

### Что понравилось больше всего:

### Что сделал бы иначе:

---

**Регулярно обновляйте этот документ! Ваши заметки - ценный материал для собеседований и для глубокого понимания.**

**Совет:** Записывайте не только технические проблемы, но и процесс мышления - "почему выбрали такой подход", "какие альтернативы рассматривали".
