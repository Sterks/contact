# Валидатор ограничений запросов

## Обзор

Валидатор ограничений запросов защищает API от злоупотреблений и обеспечивает стабильную работу системы, ограничивая параметры OData-подобных запросов.

## Конфигурация

Ограничения настраиваются в файле `configs/main.yml`:

```yaml
query_limits:
  max_top: 100          # Максимальное количество записей в $top (1-1000)
  max_skip: 1000        # Максимальное количество записей в $skip (0-10000)
  max_filter_len: 1000  # Максимальная длина фильтра (100-5000 символов)
  max_order_by_len: 200 # Максимальная длина сортировки (50-1000 символов)
  max_select_len: 100   # Максимальная длина выборки полей (50-500 символов)
  max_search_len: 50    # Максимальная длина поиска (10-200 символов)
```

## Ограничения

### $top
- **Описание**: Количество записей для возврата
- **Диапазон**: 1-1000
- **По умолчанию**: 100

### $skip
- **Описание**: Количество записей для пропуска
- **Диапазон**: 0-10000
- **По умолчанию**: 1000

### $filter
- **Описание**: Фильтрация записей
- **Диапазон**: 100-5000 символов
- **По умолчанию**: 1000 символов

### $orderby
- **Описание**: Сортировка записей
- **Диапазон**: 50-1000 символов
- **По умолчанию**: 200 символов

### $select
- **Описание**: Выбор полей
- **Диапазон**: 50-500 символов
- **По умолчанию**: 100 символов

### $search
- **Описание**: Поиск по тексту
- **Диапазон**: 10-200 символов
- **По умолчанию**: 50 символов

## Примеры ошибок

### Превышение лимита $top
```bash
curl "http://localhost:8001/contacts/?%24top=150"
```

**Ответ:**
```json
{
  "error": "Top parameter exceeds maximum limit",
  "max_top": 100,
  "provided": 150
}
```

### Превышение лимита $skip
```bash
curl "http://localhost:8001/contacts/?%24skip=1500"
```

**Ответ:**
```json
{
  "error": "Skip parameter exceeds maximum limit",
  "max_skip": 1000,
  "provided": 1500
}
```

### Превышение длины фильтра
```bash
curl "http://localhost:8001/contacts/?%24filter=очень_длинный_фильтр..."
```

**Ответ:**
```json
{
  "error": "Filter parameter exceeds maximum length",
  "max_filter_len": 1000,
  "provided_len": 1256
}
```

## Валидация конфигурации

При запуске приложения конфигурация автоматически валидируется:

```go
func (c *Config) Validate() error {
    if err := c.validateHttp(); err != nil {
        return fmt.Errorf("HTTP config validation failed: %w", err)
    }
    
    if err := c.validateDatabase(); err != nil {
        return fmt.Errorf("Database config validation failed: %w", err)
    }
    
    if err := c.validateQueryLimits(); err != nil {
        return fmt.Errorf("Query limits validation failed: %w", err)
    }
    
    return nil
}
```

## Middleware

Валидатор реализован как middleware Gin:

```go
func QueryValidationMiddleware(cfg *config.Config) gin.HandlerFunc {
    return func(c *gin.Context) {
        // Проверяем только для эндпоинтов с запросами
        if c.Request.URL.Path == "/contacts/query" ||
            (c.Request.URL.Path == "/contacts/" && c.Request.Method == "GET") {
            
            limits := cfg.GetQueryLimits()
            
            // Валидируем параметры...
        }
        
        c.Next()
    }
}
```

## Тестирование

Запуск тестов валидатора:

```bash
go test ./internal/config -v
go test ./internal/delivery -run TestQueryValidationMiddleware -v
```

## Безопасность

Валидатор защищает от:
- DoS атак через большие запросы
- Переполнения памяти
- Медленных запросов к базе данных
- Злоупотребления ресурсами API
