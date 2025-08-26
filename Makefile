.PHONY: help build run test migrate migrate-up migrate-down migrate-status init-db clean

# Переменные
APP_NAME=contact-app
MAIN_PATH=cmd/app/main.go
MIGRATIONS_DIR=migrations

help: ## Показать справку
	@echo "Доступные команды:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

build: ## Собрать приложение
	go build -o $(APP_NAME) $(MAIN_PATH)

run: ## Запустить приложение
	go run $(MAIN_PATH)

test: ## Запустить тесты
	go test ./...

migrate: ## Запустить все миграции
	pgroll migrate migrations

migrate-up: ## Запустить миграции
	pgroll migrate migrations

migrate-down: ## Откатить миграции
	pgroll rollback

migrate-status: ## Показать статус миграций
	pgroll status

migrate-new: ## Создать новую миграцию (использовать: make migrate-new NAME=migration_name)
	@if [ -z "$(NAME)" ]; then \
		echo "Ошибка: укажите имя миграции. Использование: make migrate-new NAME=migration_name"; \
		exit 1; \
	fi
	pgroll create $(NAME)

init-db: ## Инициализировать базу данных и запустить миграции
	./scripts/init_db.sh

clean: ## Очистить собранные файлы
	rm -f $(APP_NAME)
	go clean

swagger: ## Перегенерировать Swagger документацию
	swag init -g $(MAIN_PATH)

dev: ## Запустить в режиме разработки (с автоперезагрузкой)
	@echo "Запуск в режиме разработки..."
	@echo "Для автоперезагрузки установите air: go install github.com/cosmtrek/air@latest"
	air

install-tools: ## Установить необходимые инструменты
	go install github.com/xataio/pgroll@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/air-verse/air@latest

setup: ## Полная настройка проекта
	@echo "🔧 Настройка проекта..."
	make install-tools
	make swagger
	make init-db
	@echo "✅ Проект настроен!"
