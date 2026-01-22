# 🔴 Этап 3: Pet Project

> Самостоятельный проект для применения всех изученных концепций

---

## 📖 О Этапе 3

После завершения **Этапа 1** (REST API) и **Этапа 2** (Microservices), вы готовы к самостоятельному проекту!

**Цель Этапа 3:**
- ✅ Применить все изученные концепции
- ✅ Спроектировать архитектуру с нуля
- ✅ Создать showcase проект для портфолио
- ✅ Продемонстрировать самостоятельность
- ✅ Подготовить материал для обсуждения на интервью

---

## 🎯 Возможные темы проектов

Выберите одну из предложенных тем или придумайте свою!

### 1. Real-time Collaboration Tool
**Идея:** Collaborative text editor (упрощенный Google Docs)

**Технологии:**
- WebSocket для real-time sync
- Operational Transform или CRDT (упрощенно)
- Multiple users editing simultaneously
- Version history

**Что изучается:**
- Real-time data synchronization
- Conflict resolution
- WebSocket scaling
- Document storage

---

### 2. Social Media Backend
**Идея:** Backend для социальной сети (упрощенный Twitter/Instagram)

**Функциональность:**
- Users, Posts, Comments, Likes
- Follow/Followers
- Feed generation (timeline)
- Notification system
- File upload (images, videos)

**Технологии:**
- Redis для caching feeds
- S3-compatible storage для файлов
- Message queue для async operations
- Elasticsearch для поиска

**Что изучается:**
- Feed generation algorithms
- Caching strategies
- File upload/storage
- Full-text search

---

### 3. Booking System
**Идея:** Система бронирования (Hotel/Restaurant/Service)

**Функциональность:**
- Calendar management
- Availability checking
- Booking lifecycle (pending → confirmed → completed/cancelled)
- Payment integration (mock)
- Email/SMS notifications

**Технологии:**
- Complex business logic (availability, conflicts)
- Distributed transactions (Saga pattern)
- Calendar algorithms
- Notification system

**Что изучается:**
- Domain-Driven Design (complex business logic)
- Distributed transactions
- Event sourcing (optional)
- Payment integration

---

### 4. Analytics Platform
**Идея:** Event tracking и analytics (упрощенный Google Analytics)

**Функциональность:**
- Event tracking API (click, page view, custom events)
- Time-series data storage
- Aggregations и metrics
- Real-time dashboards
- Data visualization API

**Технологии:**
- TimescaleDB (PostgreSQL extension для time-series)
- ClickHouse (columnar database)
- Aggregation pipelines
- WebSocket для real-time updates

**Что изучается:**
- Time-series data
- Aggregations и analytics
- Performance optimization
- Real-time processing

---

### 5. Chat Application
**Идея:** Real-time messaging (упрощенный Slack/Discord)

**Функциональность:**
- Direct messages
- Channels/Rooms
- Message history
- Typing indicators
- File sharing
- User presence (online/offline)

**Технологии:**
- WebSocket для real-time messaging
- Redis для presence tracking
- Message persistence
- File storage

**Что изучается:**
- Real-time communication
- Presence system
- Message delivery guarantees
- Scalability (multiple servers)

---

### 6. Task/Project Management
**Идея:** Продвинутый task manager (как Jira/Asana)

**Функциональность:**
- Projects, Tasks, Subtasks
- Kanban boards
- Gantt charts (data)
- Time tracking
- Notifications
- Activity log

**Технологии:**
- Complex domain model
- Event sourcing
- CQRS
- Real-time updates

**Что изучается:**
- Event sourcing
- CQRS pattern
- Complex state management
- Audit log

---

## 📋 Требования к проекту

### Обязательные компоненты

- [ ] **Clean Architecture** - разделение на слои
- [ ] **Comprehensive Tests**
  - Unit tests (70%+ coverage)
  - Integration tests
  - E2E tests (optional)
- [ ] **Docker Deployment**
  - Multi-stage Dockerfile
  - Docker Compose для local development
- [ ] **API Documentation**
  - Swagger/OpenAPI
  - Postman collection
- [ ] **README**
  - Описание проекта
  - Architecture diagram
  - Setup instructions
  - API examples

### Выберите 2-3 дополнительных компонента

- [ ] **gRPC** (в дополнение к REST)
- [ ] **WebSocket** (real-time features)
- [ ] **Caching** (Redis)
- [ ] **Background Jobs** (worker pools, queues)
- [ ] **File Upload/Storage** (S3-compatible)
- [ ] **Full-text Search** (PostgreSQL FTS или Elasticsearch)
- [ ] **Rate Limiting** (по user или IP)
- [ ] **Observability** (metrics, tracing, logging)
- [ ] **CI/CD Pipeline** (GitHub Actions)
- [ ] **Deployment** (Heroku, Railway, DigitalOcean)

---

## 🚀 Процесс разработки

### Phase 1: Planning (1 неделя)

1. **Выбор темы**
   - Определитесь с проектом
   - Напишите краткое описание

2. **Requirements gathering**
   - Список функциональности (MVP)
   - Технологический стек
   - Non-functional requirements (performance, scalability)

3. **Architecture design**
   - Нарисуйте архитектурную диаграмму
   - Определите bounded contexts (если DDD)
   - Спроектируйте database schema
   - API design (endpoints)

4. **Project structure**
   - Создайте структуру папок
   - Setup go.mod
   - Docker setup

### Phase 2: Implementation (2-3 недели)

1. **Domain Layer**
   - Entities, Value Objects
   - Domain interfaces
   - Business rules

2. **Infrastructure Layer**
   - Database setup
   - Repository implementations
   - External integrations

3. **Application Layer**
   - Services, Use cases
   - DTOs

4. **Presentation Layer**
   - HTTP handlers (или gRPC)
   - Middleware
   - API documentation

### Phase 3: Testing & Documentation (1 неделя)

1. **Testing**
   - Unit tests
   - Integration tests
   - Manual testing

2. **Documentation**
   - README with architecture
   - API documentation
   - Code comments

3. **Deployment**
   - Docker build
   - Deploy to cloud (optional)

4. **Polish**
   - Code review себя
   - Refactoring
   - Performance optimization

---

## 📝 Deliverables

После завершения проекта у вас должно быть:

1. **Working Application**
   - Запускается через `docker-compose up`
   - Все основные функции работают
   - API documented (Swagger)

2. **Source Code**
   - GitHub repository
   - Clean, readable code
   - Comprehensive tests
   - CI/CD pipeline (optional)

3. **Documentation**
   - README с описанием
   - Architecture documentation
   - API documentation

4. **Demo**
   - Video demo (5-10 минут) или
   - Live demo deployment
   - Presentation slides (для интервью)

---

## 🎤 Подготовка к интервью

### Что нужно уметь объяснить

1. **Architecture**
   - Почему выбрали эту архитектуру?
   - Какие trade-offs?
   - Как бы масштабировали?

2. **Technology Choices**
   - Почему PostgreSQL (или другая БД)?
   - Почему gRPC vs REST?
   - Почему Redis для caching?

3. **Challenges**
   - Какие сложности возникли?
   - Как решили?
   - Что узнали?

4. **Improvements**
   - Что сделали бы иначе?
   - Что добавили бы с больше времени?
   - Как улучшить performance?

### Demo Script

Подготовьте 5-10 минутный demo:

1. **Introduction** (1 мин)
   - Что это за проект
   - Какую проблему решает

2. **Architecture Overview** (2 мин)
   - Показать диаграмму
   - Объяснить компоненты

3. **Code Walkthrough** (3 мин)
   - Показать Clean Architecture слои
   - Интересный код snippet
   - Тесты

4. **Live Demo** (3 мин)
   - Запустить приложение
   - Показать основные функции
   - API calls (Postman/curl)

5. **Q&A** (optional)
   - Ответить на вопросы

---

## 📚 Resources

### Architecture
- [DDD Reference](https://www.domainlanguage.com/ddd/reference/)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Microservices Patterns](https://microservices.io/patterns/)

### Go-Specific
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Proverbs](https://go-proverbs.github.io/)
- [Awesome Go](https://github.com/avelino/awesome-go)

### Deployment
- [Docker Best Practices](https://docs.docker.com/develop/dev-best-practices/)
- [Kubernetes Basics](https://kubernetes.io/docs/tutorials/kubernetes-basics/)

---

## ✅ Checklist

### Before Starting
- [ ] Тема выбрана
- [ ] Requirements определены
- [ ] Architecture спроектирована
- [ ] Tech stack определен

### During Development
- [ ] Domain layer implemented
- [ ] Infrastructure layer implemented
- [ ] Application layer implemented
- [ ] Presentation layer implemented
- [ ] Tests written
- [ ] Documentation written

### Before Deployment
- [ ] All tests passing
- [ ] Code reviewed
- [ ] Docker build works
- [ ] README complete
- [ ] API documented

### Interview Ready
- [ ] Demo prepared
- [ ] Can explain architecture
- [ ] Can explain technology choices
- [ ] Can discuss challenges
- [ ] GitHub repo public

---

## 🎯 Success Criteria

Проект считается завершенным, когда:

- ✅ Все core функции реализованы и работают
- ✅ Тесты покрывают 70%+ кода
- ✅ Приложение запускается через Docker Compose
- ✅ API документирован (Swagger)
- ✅ README содержит всю необходимую информацию
- ✅ Можете объяснить архитектуру и решения
- ✅ Готовы показать demo на интервью

---

## 💡 Tips

1. **Start Simple**
   - MVP first, потом расширяйте
   - Не пытайтесь сделать все сразу

2. **Document as You Go**
   - Не откладывайте документацию на потом
   - Пишите README по мере разработки

3. **Test Early**
   - Не откладывайте тесты на конец
   - TDD или хотя бы test-alongside-development

4. **Ask for Feedback**
   - Покажите код друзьям/коллегам
   - Post на Reddit r/golang для code review

5. **Iterate**
   - Первая версия не будет идеальной
   - Рефакторите по мере обучения

---

## 🚀 Next Steps

1. Выберите тему проекта (см. варианты выше или придумайте свою)
2. Создайте новую папку в `stage-3-pet-project/`
3. Следуйте процессу разработки (Planning → Implementation → Testing)
4. Документируйте все решения
5. Подготовьте demo для интервью

---

**Удачи с pet-проектом! Это ваш шанс создать что-то уникальное и продемонстрировать все навыки! 🎉**

---

## 📞 Support

Если нужна помощь с выбором темы или архитектурными решениями:
- Посмотрите примеры в Stage 1 и Stage 2
- Изучите [patterns.md](../docs/patterns.md)
- Прочитайте [architecture.md](../stage-2-microservices/docs/architecture.md) для вдохновения
- Спросите в Go сообществах (Reddit, Slack)

**Помните:** Цель не создать идеальный проект, а продемонстрировать понимание концепций и способность решать задачи!
