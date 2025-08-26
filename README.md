# Contact API

RESTful API для управления контактами с поддержкой OData-подобных запросов, созданный на Go с использованием Gin framework.

## 🚀 Возможности

- **CRUD операции** для контактов (создание, чтение, обновление, удаление)
- **OData-подобные запросы** с поддержкой фильтрации, сортировки, пагинации
- **Динамические параметры запроса** ($filter, $orderby, $top, $skip, $select, $search)
- **Валидация ограничений запросов** для защиты от злоупотреблений
- **Автоматическая документация** с Swagger UI
- **Миграции базы данных** с помощью pgroll
- **Моковые данные** для тестирования
- **Полная тестовая покрытие**

## 🏗️ Архитектура

```
contact/
├── cmd/app/main.go              # Точка входа приложения
├── configs/                     # Конфигурационные файлы
├── docs/                        # Swagger документация
├── examples/                    # Примеры использования API
├── internal/                    # Внутренняя логика приложения
│   ├── app/                     # Инициализация приложения
│   ├── config/                  # Конфигурация
│   ├── delivery/                # HTTP handlers (Gin)
│   ├── domain/                  # Модели и бизнес-логика
│   ├── repository/              # Слой доступа к данным
│   ├── server/                  # HTTP сервер
│   └── service/                 # Бизнес-логика
├── migrations/                  # Миграции базы данных (pgroll)
├── pkg/                         # Переиспользуемые пакеты
└── scripts/                     # Скрипты для разработки
```

## 🛠️ Технологии

- **Go 1.24+** - основной язык
- **Gin** - HTTP framework
- **PostgreSQL** - база данных
- **pgroll** - управление миграциями
- **Swagger** - документация API
- **pgx** - драйвер PostgreSQL
- **Viper** - конфигурация
- **Testify** - тестирование
- **Query Validator** - валидация ограничений OData-запросов

## 📋 Предварительные требования

- Go 1.24 или выше
- PostgreSQL 12 или выше
- Make (для удобства разработки)

## ⚡ Быстрый старт

### 1. Клонирование и установка зависимостей
```bash
git clone <repository-url>
cd contact
go mod download
```

### 2. Полная настройка проекта
```bash
make setup
```

Эта команда выполнит:
- Установку необходимых инструментов (pgroll, swag, air)
- Генерацию Swagger документации
- Инициализацию базы данных и запуск миграций

### 3. Запуск приложения
```bash
make run
```

### 4. Проверка работы
Откройте в браузере:
- API: http://localhost:8001
- Swagger UI: http://localhost:8001/swagger/index.html

## 📊 Моковые данные

После выполнения миграций в базе данных будет создано 10 тестовых контактов с различными данными:

- **John Doe** - Software Engineer в Tech Corp (30 лет, $75,000)
- **Jane Smith** - UI/UX Designer в Design Studio (28 лет, $65,000)
- **Bob Johnson** - Marketing Manager в Marketing Inc (35 лет, $85,000)
- **Alice Brown** - Financial Analyst в Finance Group (26 лет, $70,000)
- **Charlie Wilson** - Sales Representative в Sales Pro (32 года, $60,000)
- **Diana Davis** - HR Specialist в HR Solutions (29 лет, $55,000)
- **Edward Miller** - Legal Counsel в Legal Services (40 лет, $95,000)
- **Fiona Garcia** - Content Creator в Creative Agency (27 лет, $50,000)
- **George Martinez** - Operations Manager в Operations Ltd (33 года, $80,000)
- **Helen Anderson** - Research Scientist в Research Lab (31 год, $90,000)

## 🔧 Полезные команды

```bash
# Просмотр всех доступных команд
make help

# Полная настройка проекта
make setup

# Инициализация базы данных и миграций
make init-db

# Запуск приложения
make run

# Запуск в режиме разработки (с автоперезагрузкой)
make dev

# Запуск тестов
make test

# Запуск миграций
make migrate-up

# Просмотр статуса миграций
make migrate-status

# Генерация Swagger документации
make swagger

# Очистка проекта
make clean
```

## 📚 API Endpoints

### Основные эндпоинты
- `GET /contacts` - Получить все контакты
- `POST /contacts` - Создать новый контакт
- `GET /contacts/{id}` - Получить контакт по ID
- `PUT /contacts/{id}` - Обновить контакт
- `DELETE /contacts/{id}` - Удалить контакт

### OData-подобные запросы
- `GET /contacts/query` - Получить контакты с динамическими параметрами

### Параметры запроса
- **$filter** - Фильтрация (например: `age gt 30`)
- **$orderby** - Сортировка (например: `name asc,email desc`)
- **$top** - Количество записей для возврата
- **$skip** - Количество записей для пропуска
- **$select** - Выбор полей (например: `name,email`)
- **$search** - Поиск по тексту
- **$count** - Включить счетчик в ответ

## 🧪 Тестирование

### Запуск тестов
```bash
make test
```

### Примеры API запросов
```bash
# Запуск скрипта с примерами
./examples/api_examples.sh
```

### Примеры OData-запросов
```bash
# Получить всех контактов старше 30 лет
curl "http://localhost:8001/contacts/query?%24filter=age%20gt%2030"

# Получить контактов из Engineering отдела
curl "http://localhost:8001/contacts/query?%24filter=department%20eq%20%27Engineering%27"

# Получить контактов с зарплатой больше 70000, отсортированных по имени
curl "http://localhost:8001/contacts/query?%24filter=salary%20gt%2070000&%24orderby=name%20asc"

# Получить только имя и email первых 5 контактов
curl "http://localhost:8001/contacts/query?%24select=name,email&%24top=5"
```

## 📖 Документация

- [Настройка проекта](SETUP.md) - подробные инструкции по настройке
- [Swagger документация](README_SWAGGER.md) - документация API
- [Миграции базы данных](migrations/README.md) - управление миграциями
- [OData API](docs/ODATA_API.md) - документация OData-подобных запросов
- [Валидатор запросов](docs/QUERY_VALIDATOR.md) - ограничения и валидация запросов

## 🗄️ Структура базы данных

### Таблица contacts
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

## 🔄 Миграции

Проект использует [pgroll](https://github.com/xataio/pgroll) для управления миграциями базы данных.

### Создание новой миграции
```bash
make migrate-new NAME=add_new_field
```

### Запуск миграций
```bash
make migrate-up
```

### Откат миграций
```bash
make migrate-down
```

## 🛡️ Валидация запросов

API включает встроенный валидатор для защиты от злоупотреблений и обеспечения стабильной работы:

### Ограничения по умолчанию
- **$top**: максимум 100 записей
- **$skip**: максимум 1000 записей  
- **$filter**: максимум 1000 символов
- **$orderby**: максимум 200 символов
- **$select**: максимум 100 символов
- **$search**: максимум 50 символов

### Настройка ограничений
Ограничения настраиваются в `configs/main.yml`:

```yaml
query_limits:
  max_top: 100
  max_skip: 1000
  max_filter_len: 1000
  max_order_by_len: 200
  max_select_len: 100
  max_search_len: 50
```

### Примеры валидации
```bash
# Превышение лимита $top
curl "http://localhost:8001/contacts/?%24top=150"
# Ответ: {"error": "Top parameter exceeds maximum limit", "max_top": 100, "provided": 150}

# Превышение лимита $skip
curl "http://localhost:8001/contacts/?%24skip=1500"
# Ответ: {"error": "Skip parameter exceeds maximum limit", "max_skip": 1000, "provided": 1500}
```

Подробная документация: [docs/QUERY_VALIDATOR.md](docs/QUERY_VALIDATOR.md)

## 🚀 Разработка

### Добавление новых полей
1. Создайте новую миграцию: `make migrate-new NAME=add_new_field`
2. Отредактируйте файл миграции в папке `migrations/`
3. Запустите миграцию: `make migrate-up`
4. Обновите модель в `internal/domain/contact.go`
5. Перегенерируйте Swagger: `make swagger`

### Добавление новых эндпоинтов
1. Добавьте обработчик в `internal/delivery/delivery.go`
2. Добавьте Swagger аннотации
3. Добавьте роут в `internal/delivery/router.go`
4. Перегенерируйте Swagger: `make swagger`

## 📝 Лицензия

Этот проект лицензирован под MIT License.

## 🤝 Вклад в проект

1. Форкните репозиторий
2. Создайте ветку для новой функции (`git checkout -b feature/amazing-feature`)
3. Зафиксируйте изменения (`git commit -m 'Add some amazing feature'`)
4. Отправьте в ветку (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

## 📞 Поддержка

При возникновении проблем:
1. Проверьте логи приложения
2. Убедитесь, что все зависимости установлены
3. Проверьте статус базы данных и миграций
4. Обратитесь к документации в папке `docs/`
