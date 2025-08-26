# Swagger Documentation

## Обзор

Этот проект использует Swagger для автоматической генерации API документации. Swagger UI доступен по адресу `/swagger/*` после запуска приложения.

## Возможности API

- **CRUD операции** для контактов (создание, чтение, обновление, удаление)
- **OData-подобные запросы** с поддержкой фильтрации, сортировки, пагинации
- **Динамические параметры запроса** ($filter, $orderby, $top, $skip, $select, $search)
- **Полная документация** всех эндпоинтов с примерами

## Установка зависимостей

```bash
go get github.com/swaggo/swag/cmd/swag
go get github.com/swaggo/gin-swagger
go get github.com/swaggo/files
```

## Генерация документации

Для генерации Swagger документации выполните:

```bash
swag init -g cmd/app/main.go
```

Это создаст файлы в папке `docs/`:
- `docs.go` - Go код с документацией
- `swagger.json` - JSON спецификация
- `swagger.yaml` - YAML спецификация

## Структура аннотаций

### Основная информация API (main.go)

```go
// @title Contact API
// @version 1.0
// @description A RESTful API for managing contacts
// @host localhost:8001
// @BasePath /
```

### Аннотации для handlers

```go
// @Summary Get all contacts
// @Description Get a list of all contacts
// @Tags contacts
// @Accept json
// @Produce json
// @Success 200 {array} domain.Contact
// @Failure 500 {object} map[string]interface{}
// @Router /contacts [get]
func (h *Handler) getAllContacts(c *gin.Context) {
    // ...
}
```

## Доступные эндпоинты

После запуска приложения Swagger UI будет доступен по адресу:
`http://localhost:8001/swagger/index.html`

### API Endpoints

1. **GET /contacts** - Получить все контакты
2. **GET /contacts/query** - Получить контакты с OData-подобными параметрами запроса
3. **POST /contacts** - Создать новый контакт
4. **GET /contacts/{id}** - Получить контакт по ID
5. **PUT /contacts/{id}** - Обновить контакт
6. **DELETE /contacts/{id}** - Удалить контакт

### OData-подобные параметры запроса

- **$filter** - Фильтрация (например: `name eq 'John'`)
- **$orderby** - Сортировка (например: `name asc,email desc`)
- **$top** - Количество записей для возврата
- **$skip** - Количество записей для пропуска
- **$select** - Выбор полей (например: `name,email`)
- **$search** - Поиск по тексту
- **$count** - Включить счетчик в ответ

## Модели данных

### Contact

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440001",
  "name": "John Doe", 
  "email": "john.doe@example.com",
  "phone": "+1234567890",
  "age": 30,
  "company": "Tech Corp",
  "position": "Software Engineer",
  "department": "Engineering",
  "salary": 75000.00,
  "is_active": true,
  "created_at": "2024-01-01T00:00:00Z",
  "updated_at": "2024-01-01T00:00:00Z"
}
```

### QueryResult

```json
{
  "value": [
    {
      "id": "1",
      "name": "John Doe",
      "email": "john.doe@example.com",
      "phone": "+1234567890"
    }
  ],
  "@odata.count": 100,
  "@odata.nextLink": "/contacts/query?$skip=20&$top=10",
  "@odata.context": "/contacts/query",
  "@odata.totalCount": 100
}
```

## Обновление документации

При изменении API не забудьте:

1. Обновить Swagger аннотации в коде
2. Перегенерировать документацию: `swag init -g cmd/app/main.go`
3. Перезапустить приложение

## Полезные команды

```bash
# Полная настройка проекта
make setup

# Инициализация базы данных и миграций
make init-db

# Запуск миграций
make migrate-up

# Просмотр статуса миграций
make migrate-status

# Генерация документации
make swagger

# Запуск приложения
make run

# Запуск в режиме разработки (с автоперезагрузкой)
make dev

# Запуск тестов
make test

# Доступ к Swagger UI
open http://localhost:8001/swagger/index.html
```

## Миграции базы данных

Проект использует [pgroll](https://github.com/xataio/pgroll) для управления миграциями. Подробная документация находится в [migrations/README.md](migrations/README.md).

### Быстрый старт

1. Убедитесь, что PostgreSQL запущен
2. Выполните полную настройку: `make setup`
3. Запустите приложение: `make run`
4. Откройте Swagger UI: http://localhost:8001/swagger/index.html

# Тестирование API

## Примеры запросов

### Получить все контакты
```bash
curl -X GET "http://localhost:8001/contacts"
```

### Создать новый контакт
```bash
curl -X POST "http://localhost:8001/contacts" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john.doe@example.com",
    "phone": "+1234567890",
    "age": 30,
    "company": "Tech Corp",
    "position": "Software Engineer",
    "department": "Engineering",
    "salary": 75000.00,
    "is_active": true
  }'
```

### Получить контакты с фильтрацией
```bash
# Получить контактов старше 30 лет
curl -X GET "http://localhost:8001/contacts/query?$filter=age gt 30"

# Получить контактов из Engineering отдела
curl -X GET "http://localhost:8001/contacts/query?$filter=department eq 'Engineering'"

# Получить контактов с зарплатой больше 70000, отсортированных по имени
curl -X GET "http://localhost:8001/contacts/query?$filter=salary gt 70000&$orderby=name asc"

# Получить только имя и email первых 5 контактов
curl -X GET "http://localhost:8001/contacts/query?$select=name,email&$top=5"
```

### Получить контакт по ID
```bash
curl -X GET "http://localhost:8001/contacts/1"
```

### Обновить контакт
```bash
curl -X PUT "http://localhost:8001/contacts/1" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Updated",
    "email": "john.updated@example.com",
    "phone": "+9876543210"
  }'
```

### Удалить контакт
```bash
curl -X DELETE "http://localhost:8001/contacts/1"
``` 