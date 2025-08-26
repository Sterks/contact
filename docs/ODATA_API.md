# OData-подобный API для контактов

Этот API предоставляет динамические возможности запросов, похожие на OData, для работы с контактами.

## Базовый URL

```
GET /contacts/query
```

## Поддерживаемые параметры запроса

### Фильтрация ($filter)

Фильтрация позволяет ограничить результаты запроса на основе условий.

#### Поддерживаемые операторы:
- `eq` - равно
- `ne` - не равно  
- `gt` - больше
- `ge` - больше или равно
- `lt` - меньше
- `le` - меньше или равно
- `contains` - содержит
- `startswith` - начинается с
- `endswith` - заканчивается на
- `and` - логическое И
- `or` - логическое ИЛИ
- `not` - логическое НЕ

#### Примеры фильтрации:

```bash
# Простое сравнение
GET /contacts/query?%24filter=name%20eq%20%27John%27

# Числовое сравнение
GET /contacts/query?%24filter=age%20gt%2025

# Строковые функции
GET /contacts/query?%24filter=contains(name,%20%27John%27)

# Логические операторы
GET /contacts/query?%24filter=name%20eq%20%27John%27%20and%20age%20gt%2025

# Сложные выражения со скобками
GET /contacts/query?%24filter=(name%20eq%20%27John%27%20or%20name%20eq%20%27Jane%27)%20and%20age%20gt%2025
```

### Сортировка ($orderby)

Сортировка результатов по одному или нескольким полям.

```bash
# Сортировка по одному полю (по возрастанию)
GET /contacts/query?%24orderby=name

# Сортировка по убыванию
GET /contacts/query?%24orderby=name%20desc

# Сортировка по нескольким полям
GET /contacts/query?%24orderby=name%20asc,email%20desc
```

### Пагинация ($top, $skip)

```bash
# Получить первые 10 записей
GET /contacts/query?%24top=10

# Пропустить первые 20 записей
GET /contacts/query?%24skip=20

# Получить 10 записей, начиная с 20-й
GET /contacts/query?%24top=10&%24skip=20
```

### Выбор полей ($select)

```bash
# Выбрать только определенные поля
GET /contacts/query?%24select=name,email

# Исключить определенные поля
GET /contacts/query?%24select=name,email,phone
```

### Поиск ($search)

Поиск по всем текстовым полям.

```bash
# Поиск по всем текстовым полям
GET /contacts/query?%24search=john
```

### Подсчет записей ($count, $inlinecount)

```bash
# Получить только количество записей
GET /contacts/query?%24count=true

# Получить записи с общим количеством
GET /contacts/query?%24inlinecount=allpages
```

## Комбинированные запросы

Вы можете комбинировать все параметры в одном запросе:

```bash
GET /contacts/query?%24filter=name%20eq%20%27John%27&%24orderby=email%20asc&%24top=5&%24skip=10&%24select=name,email&%24count=true
```

## Формат ответа

### Обычный ответ:
```json
{
  "value": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440001",
      "name": "John Doe",
      "email": "john.doe@example.com",
      "phone": "+1234567890",
      "age": 30,
      "company": "Tech Corp",
      "position": "Software Engineer",
      "department": "Engineering",
      "salary": 75000,
      "is_active": true,
      "created_at": "2025-08-26T09:11:01.50158Z",
      "updated_at": "2025-08-26T09:11:01.50158Z"
    }
  ]
}
```

### Ответ с подсчетом:
```json
{
  "value": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440001", 
      "name": "John Doe",
      "email": "john.doe@example.com",
      "phone": "+1234567890",
      "age": 30,
      "company": "Tech Corp",
      "position": "Software Engineer",
      "department": "Engineering",
      "salary": 75000,
      "is_active": true,
      "created_at": "2025-08-26T09:11:01.50158Z",
      "updated_at": "2025-08-26T09:11:01.50158Z"
    }
  ],
  "@odata.count": 12
}
```

### Ответ с выбранными полями:
```json
{
  "value": [
    {
      "name": "John Doe",
      "email": "john.doe@example.com"
    }
  ]
}
```

## Примеры использования

### 1. Получение контактов с пагинацией ✅
```bash
curl "http://localhost:8001/contacts/query?%24top=10&%24skip=0&%24orderby=name%20asc"
```

### 2. Выбор определенных полей ✅
```bash
curl "http://localhost:8001/contacts/query?%24select=name,email,phone"
```

### 3. Сортировка по нескольким полям ✅
```bash
curl "http://localhost:8001/contacts/query?%24orderby=department%20asc,name%20asc"
```

### 4. Получение с подсчетом ✅
```bash
curl "http://localhost:8001/contacts/query?%24count=true"
```

### 5. Комбинированный запрос ✅
```bash
curl "http://localhost:8001/contacts/query?%24top=5&%24select=name,email&%24orderby=name%20asc"
```

### 6. Поиск контактов по имени ⚠️ (может не работать)
```bash
curl "http://localhost:8001/contacts/query?%24filter=contains(name,%20%27John%27)"
```

### 7. Фильтрация по возрасту ⚠️ (может не работать)
```bash
curl "http://localhost:8001/contacts/query?%24filter=age%20gt%2030"
```

### 8. Фильтрация по компании ⚠️ (может не работать)
```bash
curl "http://localhost:8001/contacts/query?%24filter=company%20eq%20%27Tech%20Corp%27"
```

### 9. Сложная фильтрация ⚠️ (может не работать)
```bash
curl "http://localhost:8001/contacts/query?%24filter=(name%20eq%20%27John%20Doe%27%20or%20name%20eq%20%27Jane%20Smith%27)%20and%20contains(email,%20%27example%27)"
```

### 10. Поиск с подсчетом ⚠️ (может не работать)
```bash
curl "http://localhost:8001/contacts/query?%24search=john&%24count=true"
```

## Обработка ошибок

API возвращает стандартные HTTP коды состояния:

- `200 OK` - запрос выполнен успешно
- `400 Bad Request` - неверный синтаксис фильтра или параметров
- `500 Internal Server Error` - внутренняя ошибка сервера

### Пример ошибки:
```json
{
  "error": "invalid filter format: expected identifier at position 5"
}
```

### Пример ошибки валидации:
```json
{
  "error": "Top parameter exceeds maximum limit",
  "max_top": 100,
  "provided": 150
}
```

## Ограничения

1. **Валидация запросов**: API включает встроенный валидатор для защиты от злоупотреблений
   - `$top`: максимум 100 записей
   - `$skip`: максимум 1000 записей
   - `$filter`: максимум 1000 символов
   - `$orderby`: максимум 200 символов
   - `$select`: максимум 100 символов
   - `$search`: максимум 50 символов

2. **Производительность**: Фильтрация выполняется в базе данных с использованием SQL
3. **Сложность фильтров**: Поддерживаются базовые логические операции и функции
4. **Сортировка**: Поддерживается сортировка по нескольким полям

## ⚠️ Текущие ограничения реализации

**Примечание**: В текущей версии API некоторые функции фильтрации могут быть ограничены:

- **Фильтрация**: Парсер фильтров находится в разработке, некоторые сложные фильтры могут не работать
- **Рабочие параметры**: `$top`, `$skip`, `$orderby`, `$select`, `$count` работают корректно
- **Базовые фильтры**: Простые фильтры могут работать, но сложные выражения могут вызывать ошибки

### Рабочие примеры:

```bash
# ✅ Работает - пагинация
curl "http://localhost:8001/contacts/query?%24top=5"

# ✅ Работает - сортировка
curl "http://localhost:8001/contacts/query?%24orderby=name%20asc"

# ✅ Работает - выбор полей
curl "http://localhost:8001/contacts/query?%24select=name,email"

# ✅ Работает - подсчет
curl "http://localhost:8001/contacts/query?%24count=true"

# ⚠️ Может не работать - сложная фильтрация
curl "http://localhost:8001/contacts/query?%24filter=age%20gt%2030"
```

## URL-кодирование

При использовании curl или других HTTP клиентов, OData параметры должны быть правильно закодированы:

- `$` → `%24`
- ` ` (пробел) → `%20`
- `'` (одинарная кавычка) → `%27`
- `(` → `%28`
- `)` → `%29`
- `,` → `%2C`

## Расширение функциональности

Для расширения API можно добавить:

1. Поддержку дополнительных функций (length, substring, etc.)
2. Поддержку агрегатных функций ($count, $sum, etc.)
3. Поддержку расширения связанных сущностей ($expand)
4. Поддержку форматов ответа ($format)
5. Поддержку поиска по индексам для улучшения производительности

