# ✅ Code Review Checklist для Go

> Чек-лист для самопроверки и ревью кода

---

## 🎯 Как использовать

Перед коммитом кода пройдитесь по этому чек-листу. Отметьте пункты, которые проверили.

---

## 📝 Go Conventions & Style

### Форматирование

- [ ] Код отформатирован через `gofmt` или `goimports`
  ```bash
  gofmt -w .
  # или
  goimports -w .
  ```

- [ ] Линтер не выдает ошибок
  ```bash
  golangci-lint run
  ```

- [ ] Нет trailing whitespace

### Naming

- [ ] **Переменные** в camelCase: `userCount`, `maxRetries`
- [ ] **Константы** в camelCase или PascalCase: `MaxConnections`, `defaultTimeout`
- [ ] **Функции/методы** в camelCase или PascalCase (exported)
- [ ] **Интерфейсы** заканчиваются на `-er` (если один метод): `Reader`, `Writer`, `Handler`
- [ ] **Packages** в lowercase, одно слово: `user`, `http`, `database`
- [ ] Нет `get` префикса для getters: `user.Name()` вместо `user.GetName()`
- [ ] Boolean переменные начинаются с `is`, `has`, `can`: `isActive`, `hasPermission`

**Примеры:**
```go
// ✅ Good
type User struct {
    ID   string
    Name string
}

func (u *User) Email() string { return u.email }

// ❌ Bad
type user struct { // не exported, но это domain model
    Id   string     // должно быть ID
    name string     // должно быть Name
}

func (u *user) GetEmail() string { return u.email } // лишний Get
```

### Комментарии

- [ ] Exported функции/типы имеют doc комментарии
- [ ] Комментарии начинаются с имени функции/типа
  ```go
  // NewUserService creates a new instance of UserService
  func NewUserService(repo UserRepository) *UserService { ... }
  ```

- [ ] Нет закомментированного кода (удалите или объясните почему оставили)
- [ ] TODO комментарии содержат контекст и дату
  ```go
  // TODO(username, 2024-01-15): Implement caching
  ```

---

## ⚠️ Error Handling

### Проверка ошибок

- [ ] Все ошибки проверяются (не игнорируются через `_`)
  ```go
  // ✅ Good
  result, err := doSomething()
  if err != nil {
      return err
  }

  // ❌ Bad
  result, _ := doSomething() // игнорирование ошибки
  ```

- [ ] Ошибки оборачиваются с контекстом (`%w` для wrapping)
  ```go
  // ✅ Good
  if err != nil {
      return fmt.Errorf("failed to create user: %w", err)
  }

  // ❌ Bad
  if err != nil {
      return err // потеряли контекст
  }
  ```

- [ ] Используется `errors.Is()` и `errors.As()` вместо прямого сравнения
  ```go
  // ✅ Good
  if errors.Is(err, ErrNotFound) { ... }

  // ❌ Bad
  if err == ErrNotFound { ... } // не работает с wrapped errors
  ```

### Кастомные ошибки

- [ ] Кастомные ошибки реализуют интерфейс `error`
- [ ] Sentinel errors объявлены как `var Err...`
  ```go
  var ErrUserNotFound = errors.New("user not found")
  ```

- [ ] Не возвращаются nil интерфейсы (возвращайте `nil, err` вместо `(*Type)(nil), err`)

---

## 🚀 Concurrency

### Goroutines

- [ ] Goroutines не утекают (имеют механизм остановки)
  ```go
  // ✅ Good
  ctx, cancel := context.WithCancel(context.Background())
  defer cancel()

  go func() {
      for {
          select {
          case <-ctx.Done():
              return // goroutine завершится
          case <-ticker.C:
              // работа
          }
      }
  }()

  // ❌ Bad
  go func() {
      for {
          // бесконечный цикл без способа остановки
      }
  }()
  ```

- [ ] Используется `sync.WaitGroup` для ожидания goroutines
- [ ] Panic в goroutine обрабатывается (recover)
  ```go
  go func() {
      defer func() {
          if r := recover(); r != nil {
              log.Printf("Recovered from panic: %v", r)
          }
      }()
      // работа
  }()
  ```

### Channels

- [ ] Channels закрываются отправителем, не получателем
- [ ] Не отправляем в закрытый channel (panic!)
- [ ] Используется `select` с `default` для non-blocking операций
- [ ] Проверяется закрытие channel при получении
  ```go
  value, ok := <-ch
  if !ok {
      // channel закрыт
  }
  ```

### Race Conditions

- [ ] Тесты проходят с `-race` флагом
  ```bash
  go test -race ./...
  ```

- [ ] Shared state защищен mutex или используются atomic operations
- [ ] Нет одновременной записи в map из нескольких goroutines (используйте `sync.Map` или mutex)

### Context

- [ ] Context передается как первый параметр функции
- [ ] Context не хранится в структурах
- [ ] Cancel функция вызывается (обычно через `defer`)
  ```go
  ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
  defer cancel()
  ```

- [ ] Context propagation через всю call chain
- [ ] Context используется для cancellation в долгих операциях

---

## 💾 Memory Management

### Pointers vs Values

- [ ] Value receivers для небольших, immutable типов
- [ ] Pointer receivers когда:
  - Метод изменяет структуру
  - Структура большая (избегаем копирования)
  - Для консистентности (если есть pointer receivers, используйте везде)

### Slices & Maps

- [ ] Слайсы созданы с правильной capacity (если известна)
  ```go
  // ✅ Good - известно что будет 100 элементов
  slice := make([]int, 0, 100)

  // ⚠️ Может быть неэффективно - много реаллокаций
  var slice []int
  for i := 0; i < 100; i++ {
      slice = append(slice, i)
  }
  ```

- [ ] Maps инициализированы через `make()` перед использованием
- [ ] Большие структуры не копируются без необходимости

### Resource Cleanup

- [ ] Файлы закрываются через `defer`
  ```go
  file, err := os.Open(filename)
  if err != nil {
      return err
  }
  defer file.Close()
  ```

- [ ] Database connections, HTTP response bodies закрываются
- [ ] Нет утечек ресурсов

---

## 🔒 Security

### Input Validation

- [ ] Пользовательский input валидируется
- [ ] Используется whitelist, а не blacklist для валидации
- [ ] Email, URLs валидируются через regex или библиотеки

### Authentication & Authorization

- [ ] Пароли хешируются (bcrypt, не md5/sha1!)
  ```go
  hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
  ```

- [ ] JWT токены валидируются правильно
- [ ] Секреты не хардкодятся (используются environment variables)
- [ ] Sensitive data не логируется (пароли, токены, credit cards)

### SQL Injection

- [ ] Используются параметризованные запросы или ORM
  ```go
  // ✅ Good
  db.Where("email = ?", email).First(&user)

  // ❌ Bad - SQL injection!
  db.Where(fmt.Sprintf("email = '%s'", email)).First(&user)
  ```

### CORS & Headers

- [ ] CORS настроен правильно (не `*` для credentials)
- [ ] Security headers установлены (если веб-приложение)

---

## ✅ Testing

### Coverage

- [ ] Unit tests для бизнес-логики (минимум 70% coverage)
- [ ] Integration tests для критических путей
- [ ] Table-driven tests для функций с множеством кейсов
  ```go
  func TestAdd(t *testing.T) {
      tests := []struct {
          name string
          a, b int
          want int
      }{
          {"positive", 2, 3, 5},
          {"negative", -2, -3, -5},
          {"zero", 0, 0, 0},
      }

      for _, tt := range tests {
          t.Run(tt.name, func(t *testing.T) {
              got := Add(tt.a, tt.b)
              assert.Equal(t, tt.want, got)
          })
      }
  }
  ```

### Test Quality

- [ ] Тесты изолированы (не зависят друг от друга)
- [ ] Используются моки для external dependencies
- [ ] Тесты имеют понятные имена (`TestUserService_RegisterUser_EmailAlreadyExists`)
- [ ] Error cases покрыты тестами
- [ ] Edge cases протестированы (nil, empty, большие значения)

### Test Data

- [ ] Нет хардкода данных (используются константы/фабрики)
- [ ] Тесты не зависят от внешних сервисов (используются моки)
- [ ] Database тесты используют testcontainers или in-memory DB

---

## 📦 Code Organization

### Package Structure

- [ ] Код организован логически (domain, application, infrastructure)
- [ ] Циклических зависимостей между пакетами нет
- [ ] Пакет `internal` используется для unexported кода
- [ ] Файлы не слишком большие (< 500 строк)

### Dependencies

- [ ] Не используются deprecated пакеты
- [ ] Зависимости в `go.mod` актуальны
- [ ] Нет неиспользуемых импортов

### Separation of Concerns

- [ ] Бизнес-логика отделена от infrastructure
- [ ] HTTP handlers не содержат бизнес-логику (делегируют service layer)
- [ ] Database логика в repository, не в service

---

## 📊 Performance

### Database

- [ ] Нет N+1 queries (используется preload/join)
- [ ] Индексы на часто используемых столбцах
- [ ] Pagination для больших списков
- [ ] Connection pool настроен правильно

### HTTP

- [ ] Context с timeout для HTTP requests
- [ ] HTTP connections reused (не создаются каждый раз)
- [ ] Response bodies закрываются

### General

- [ ] Нет преждевременной оптимизации
- [ ] Profiling проведен для критических путей (если есть проблемы с производительностью)

---

## 📝 Documentation

### Code Documentation

- [ ] README.md содержит:
  - Описание проекта
  - Как запустить
  - Примеры использования
  - API документация (или ссылка)

- [ ] API имеет Swagger/OpenAPI документацию
- [ ] Сложная логика прокомментирована

### Configuration

- [ ] Environment variables документированы
- [ ] `.env.example` файл предоставлен
- [ ] Дефолтные значения разумны

---

## 🔧 Build & Deployment

### Docker

- [ ] `.dockerignore` настроен
- [ ] Multi-stage build используется
- [ ] Image не содержит ненужных файлов
- [ ] Non-root user используется

### Environment

- [ ] Secrets не коммитятся в git (`.env`, `*.key`)
- [ ] `.gitignore` настроен правильно

### CI/CD

- [ ] Тесты запускаются в CI
- [ ] Линтер запускается в CI
- [ ] Build проверяется в CI

---

## 🎯 General Best Practices

### Code Quality

- [ ] Функции делают одну вещь (Single Responsibility)
- [ ] Нет дублирования кода (DRY)
- [ ] Магические числа заменены на константы
  ```go
  // ✅ Good
  const MaxRetries = 3
  if attempts > MaxRetries { ... }

  // ❌ Bad
  if attempts > 3 { ... }
  ```

- [ ] Длинные функции разбиты на меньшие (< 50 строк)
- [ ] Вложенность не глубокая (< 4 уровней)

### Readability

- [ ] Код читается как проза
- [ ] Имена переменных описательные (не `a`, `b`, `tmp`)
- [ ] Избегайте clever code - пишите понятный код

### Git

- [ ] Коммиты атомарны (одна логическая единица)
- [ ] Commit messages описательные
- [ ] Нет чувствительных данных в истории git

---

## 📊 Checklists по этапам

### Перед коммитом

```bash
# 1. Форматирование
goimports -w .

# 2. Линтинг
golangci-lint run

# 3. Тесты
go test ./... -v

# 4. Race detector
go test -race ./...

# 5. Coverage
go test -cover ./...
```

### Перед PR

- [ ] Все тесты проходят
- [ ] Coverage не упал
- [ ] README обновлен (если нужно)
- [ ] Документация обновлена
- [ ] Changelog обновлен (если есть)
- [ ] Reviewed own code

### Перед деплоем

- [ ] Integration tests проходят
- [ ] Manual testing выполнен
- [ ] Rollback plan есть
- [ ] Monitoring настроен

---

## 🎓 Как использовать

**Ежедневно:**
1. Перед коммитом пройдитесь по основным пунктам
2. Запускайте линтер и тесты

**При code review:**
1. Используйте как гайд для ревью
2. Отмечайте пункты, которые проверили
3. Оставляйте конструктивные комментарии

**При обучении:**
1. Изучайте по одной секции в день
2. Применяйте к своему коду
3. Создайте свой кастомизированный чек-лист

**Помните:** Цель чек-листа - улучшить качество кода, а не замедлить разработку. С опытом многие проверки станут автоматическими!

---

## 🔗 Полезные инструменты

```bash
# Форматирование
go fmt ./...
goimports -w .

# Линтинг
golangci-lint run

# Тестирование
go test ./...
go test -race ./...
go test -cover ./...

# Анализ
go vet ./...
staticcheck ./...

# Dependency management
go mod tidy
go mod verify
```

**Автоматизация:**
Добавьте в `Makefile`:
```makefile
.PHONY: check
check:
	goimports -w .
	golangci-lint run
	go test -race ./...
	go test -cover ./...
```

Тогда перед коммитом просто:
```bash
make check
```

**Удачи в написании качественного кода! 🚀**
