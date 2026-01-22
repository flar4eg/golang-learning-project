.PHONY: help run build test clean docker-up docker-down migrate-up migrate-down

# Показать помощь
help:
	@echo "Доступные команды:"
	@echo "  make run          - Запустить приложение"
	@echo "  make build        - Собрать бинарник"
	@echo "  make test         - Запустить тесты"
	@echo "  make test-cover   - Тесты с coverage"
	@echo "  make docker-up    - Запустить PostgreSQL"
	@echo "  make docker-down  - Остановить PostgreSQL"
	@echo "  make migrate-up   - Применить миграции"
	@echo "  make migrate-down - Откатить миграции"
	@echo "  make clean        - Очистить build файлы"

# Запустить приложение
run:
	go run cmd/api/main.go

# Собрать бинарник
build:
	go build -o bin/api cmd/api/main.go

# Запустить тесты
test:
	go test -v ./...

# Тесты с coverage
test-cover:
	go test -v -cover ./...

# Тесты с race detector
test-race:
	go test -race -v ./...

# Запустить PostgreSQL
docker-up:
	docker-compose up -d
	@echo "Ждем запуска PostgreSQL..."
	@sleep 3
	@echo "PostgreSQL запущен на localhost:5432"

# Остановить PostgreSQL
docker-down:
	docker-compose down

# Пересоздать БД
docker-reset:
	docker-compose down -v
	docker-compose up -d

# Применить миграции (TODO: установить golang-migrate)
migrate-up:
	@echo "TODO: Установите golang-migrate"
	@echo "brew install golang-migrate (macOS)"
	@echo "или скачайте с https://github.com/golang-migrate/migrate"
	# migrate -path migrations -database "postgresql://taskmanager:taskmanager_password@localhost:5432/taskmanager_db?sslmode=disable" up

# Откатить миграции
migrate-down:
	@echo "TODO: Установите golang-migrate"
	# migrate -path migrations -database "postgresql://taskmanager:taskmanager_password@localhost:5432/taskmanager_db?sslmode=disable" down

# Очистить build файлы
clean:
	rm -rf bin/
	go clean

# Установить зависимости
deps:
	go mod download
	go mod tidy

# Форматирование кода
fmt:
	go fmt ./...

# Линтинг (требует golangci-lint)
lint:
	golangci-lint run
