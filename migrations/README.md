# Миграции базы данных

Этот проект использует [pgroll](https://github.com/xataio/pgroll) для управления миграциями базы данных.

## Структура миграций

```
migrations/
├── 001_create_contacts_table.yaml      # Создание основной таблицы contacts
├── 002_insert_mock_data.yaml           # Вставка моковых данных
├── 003_add_additional_fields.yaml      # Добавление дополнительных полей
├── 004_update_mock_data_with_new_fields.yaml  # Обновление моковых данных
├── 005_add_indexes_for_new_fields.yaml # Добавление индексов
└── README.md                           # Этот файл
```

## Команды для работы с миграциями

### Инициализация базы данных
```bash
make init-db
```

### Запуск миграций
```bash
make migrate-up
# или
pgroll up
```

### Откат миграций
```bash
make migrate-down
# или
pgroll down
```

### Просмотр статуса миграций
```bash
make migrate-status
# или
pgroll status
```

### Создание новой миграции
```bash
make migrate-new NAME=add_new_field
# или
pgroll new add_new_field
```

## Структура таблицы contacts

После выполнения всех миграций таблица `contacts` будет содержать следующие поля:

| Поле | Тип | Описание |
|------|-----|----------|
| id | UUID | Уникальный идентификатор (первичный ключ) |
| name | VARCHAR(255) | Полное имя контакта |
| email | VARCHAR(255) | Email адрес (уникальный) |
| phone | VARCHAR(50) | Номер телефона |
| age | INTEGER | Возраст |
| company | VARCHAR(255) | Компания |
| position | VARCHAR(255) | Должность |
| department | VARCHAR(255) | Отдел |
| salary | DECIMAL(10,2) | Зарплата |
| is_active | BOOLEAN | Активен ли контакт |
| created_at | TIMESTAMP | Время создания |
| updated_at | TIMESTAMP | Время последнего обновления |

## Индексы

Созданы следующие индексы для оптимизации запросов:

- `idx_contacts_email` - на поле email
- `idx_contacts_name` - на поле name
- `idx_contacts_age` - на поле age
- `idx_contacts_company` - на поле company
- `idx_contacts_position` - на поле position
- `idx_contacts_department` - на поле department
- `idx_contacts_salary` - на поле salary
- `idx_contacts_is_active` - на поле is_active
- `idx_contacts_created_at` - на поле created_at
- `idx_contacts_updated_at` - на поле updated_at

## Моковые данные

В таблице создано 10 тестовых контактов с различными данными:

1. **John Doe** - Software Engineer в Tech Corp
2. **Jane Smith** - UI/UX Designer в Design Studio
3. **Bob Johnson** - Marketing Manager в Marketing Inc
4. **Alice Brown** - Financial Analyst в Finance Group
5. **Charlie Wilson** - Sales Representative в Sales Pro
6. **Diana Davis** - HR Specialist в HR Solutions
7. **Edward Miller** - Legal Counsel в Legal Services
8. **Fiona Garcia** - Content Creator в Creative Agency
9. **George Martinez** - Operations Manager в Operations Ltd
10. **Helen Anderson** - Research Scientist в Research Lab

## Примеры OData-запросов

После настройки базы данных можно тестировать OData-запросы:

```bash
# Получить всех контактов старше 30 лет
curl "http://localhost:8001/contacts/query?$filter=age gt 30"

# Получить контактов из Engineering отдела
curl "http://localhost:8001/contacts/query?$filter=department eq 'Engineering'"

# Получить контактов с зарплатой больше 70000, отсортированных по имени
curl "http://localhost:8001/contacts/query?$filter=salary gt 70000&$orderby=name asc"

# Получить только имя и email первых 5 контактов
curl "http://localhost:8001/contacts/query?$select=name,email&$top=5"
```
