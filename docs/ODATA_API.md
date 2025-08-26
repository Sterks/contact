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
GET /contacts/query?$filter=name eq 'John'

# Числовое сравнение
GET /contacts/query?$filter=age gt 25

# Строковые функции
GET /contacts/query?$filter=contains(name, 'John')

# Логические операторы
GET /contacts/query?$filter=name eq 'John' and age gt 25

# Сложные выражения со скобками
GET /contacts/query?$filter=(name eq 'John' or name eq 'Jane') and age gt 25
```

### Сортировка ($orderby)

Сортировка результатов по одному или нескольким полям.

```bash
# Сортировка по одному полю (по возрастанию)
GET /contacts/query?$orderby=name

# Сортировка по убыванию
GET /contacts/query?$orderby=name desc

# Сортировка по нескольким полям
GET /contacts/query?$orderby=name asc,email desc
```

### Пагинация ($top, $skip)

```bash
# Получить первые 10 записей
GET /contacts/query?$top=10

# Пропустить первые 20 записей
GET /contacts/query?$skip=20

# Получить 10 записей, начиная с 20-й
GET /contacts/query?$top=10&$skip=20
```

### Выбор полей ($select)

```bash
# Выбрать только определенные поля
GET /contacts/query?$select=name,email

# Исключить определенные поля
GET /contacts/query?$select=name,email,phone
```

### Поиск ($search)

Поиск по всем текстовым полям.

```bash
# Поиск по всем текстовым полям
GET /contacts/query?$search=john
```

### Подсчет записей ($count, $inlinecount)

```bash
# Получить только количество записей
GET /contacts/query?$count=true

# Получить записи с общим количеством
GET /contacts/query?$inlinecount=allpages
```

## Комбинированные запросы

Вы можете комбинировать все параметры в одном запросе:

```bash
GET /contacts/query?$filter=name eq 'John'&$orderby=email asc&$top=5&$skip=10&$select=name,email&$count=true
```

## Формат ответа

### Обычный ответ:
```json
{
  "value": [
    {
      "id": "1",
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "+1234567890"
    }
  ]
}
```

### Ответ с подсчетом:
```json
{
  "value": [
    {
      "id": "1", 
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "+1234567890"
    }
  ],
  "@odata.count": 100
}
```

### Ответ с выбранными полями:
```json
{
  "value": [
    {
      "name": "John Doe",
      "email": "john@example.com"
    }
  ]
}
```

## Примеры использования

### 1. Поиск контактов по имени
```bash
curl "http://localhost:8080/contacts/query?$filter=contains(name, 'John')"
```

### 2. Получение контактов с пагинацией
```bash
curl "http://localhost:8080/contacts/query?$top=10&$skip=0&$orderby=name asc"
```

### 3. Фильтрация и выбор полей
```bash
curl "http://localhost:8080/contacts/query?$filter=name eq 'John'&$select=name,email"
```

### 4. Сложная фильтрация
```bash
curl "http://localhost:8080/contacts/query?$filter=(name eq 'John' or name eq 'Jane') and contains(email, 'gmail')"
```

### 5. Поиск с подсчетом
```bash
curl "http://localhost:8080/contacts/query?$search=john&$count=true"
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

## Ограничения

1. **Производительность**: Фильтрация выполняется в памяти, поэтому для больших наборов данных рекомендуется использовать базу данных
2. **Сложность фильтров**: Поддерживаются базовые логические операции, для более сложных случаев может потребоваться доработка
3. **Сортировка**: В текущей реализации сортировка работает только по первому полю

## Расширение функциональности

Для расширения API можно добавить:

1. Поддержку функций (length, substring, etc.)
2. Поддержку агрегатных функций ($count, $sum, etc.)
3. Поддержку расширения связанных сущностей ($expand)
4. Поддержку форматов ответа ($format)
5. Поддержку поиска по индексам для улучшения производительности

