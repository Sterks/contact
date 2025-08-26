# Настройка проекта Contact API

Этот документ содержит подробные инструкции по настройке проекта Contact API с миграциями базы данных и моковыми данными.

## Предварительные требования

### 1. Go
Убедитесь, что у вас установлен Go версии 1.24 или выше:
```bash
go version
```

### 2. PostgreSQL
Установите и запустите PostgreSQL:
```bash
# macOS (с помощью Homebrew)
brew install postgresql
brew services start postgresql

# Ubuntu/Debian
sudo apt-get install postgresql postgresql-contrib
sudo systemctl start postgresql

# Windows
# Скачайте и установите с https://www.postgresql.org/download/windows/
```

### 3. Создание пользователя и базы данных
```bash
# Подключитесь к PostgreSQL
psql postgres

# Создайте пользователя (если нужно)
CREATE USER postgres WITH PASSWORD 'password';

# Создайте базу данных
CREATE DATABASE contact_db;

# Выйдите из psql
\q
```

## Быстрая настройка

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

## Ручная настройка

Если автоматическая настройка не работает, выполните шаги вручную:

### 1. Установка инструментов
```bash
# Установка pgroll для миграций
go install github.com/xataio/pgroll@latest

# Установка swag для Swagger документации
go install github.com/swaggo/swag/cmd/swag@latest

# Установка air для автоперезагрузки (опционально)
go install github.com/air-verse/air@latest
```

### 2. Настройка базы данных
```bash
# Создание базы данных
createdb -h localhost -p 5432 -U postgres contact_db

# Запуск миграций
pgroll up
```

### 3. Генерация документации
```bash
swag init -g cmd/app/main.go
```

### 4. Запуск приложения
```bash
go run cmd/app/main.go
```

## Структура миграций

Проект содержит следующие миграции:

1. **001_create_contacts_table.yaml** - Создание основной таблицы contacts
2. **002_insert_mock_data.yaml** - Вставка базовых моковых данных
3. **003_add_additional_fields.yaml** - Добавление дополнительных полей
4. **004_update_mock_data_with_new_fields.yaml** - Обновление моковых данных
5. **005_add_indexes_for_new_fields.yaml** - Добавление индексов

## Моковые данные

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

## Полезные команды

```bash
# Просмотр всех доступных команд
make help

# Запуск тестов
make test

# Запуск в режиме разработки (с автоперезагрузкой)
make dev

# Просмотр статуса миграций
make migrate-status

# Откат миграций
make migrate-down

# Создание новой миграции
make migrate-new NAME=add_new_field

# Очистка проекта
make clean
```

## Устранение неполадок

### Ошибка подключения к базе данных
```bash
# Проверьте, что PostgreSQL запущен
pg_isready -h localhost -p 5432

# Проверьте настройки подключения в pgroll.yaml
cat pgroll.yaml
```

### Ошибка миграций
```bash
# Проверьте статус миграций
make migrate-status

# Откатите миграции и запустите заново
make migrate-down
make migrate-up
```

### Ошибка Swagger
```bash
# Перегенерируйте документацию
make swagger
```

## Конфигурация

Основные конфигурационные файлы:

- **pgroll.yaml** - настройки подключения к базе данных
- **configs/main.yml** - конфигурация приложения
- **.air.toml** - настройки автоперезагрузки

## Разработка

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

## Поддержка

При возникновении проблем:
1. Проверьте логи приложения
2. Убедитесь, что все зависимости установлены
3. Проверьте статус базы данных и миграций
4. Обратитесь к документации в папке `docs/`
