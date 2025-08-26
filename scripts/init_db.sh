#!/bin/bash

# Скрипт для инициализации базы данных и запуска миграций

set -e

echo "🚀 Инициализация базы данных..."

# Проверяем, установлен ли pgroll
if ! command -v pgroll &> /dev/null; then
    echo "❌ pgroll не установлен. Устанавливаем..."
    go install github.com/xataio/pgroll@latest
fi

# Проверяем, запущен ли PostgreSQL
if ! pg_isready -h localhost -p 5432 &> /dev/null; then
    echo "❌ PostgreSQL не запущен. Запустите PostgreSQL и попробуйте снова."
    exit 1
fi

# Создаем базу данных, если она не существует
echo "📦 Создание базы данных..."
createdb -h localhost -p 5432 -U postgres contact_db 2>/dev/null || echo "База данных уже существует"

# Инициализируем pgroll в базе данных
echo "🔧 Инициализация pgroll..."
pgroll init

# Запускаем миграции
echo "🔄 Запуск миграций..."
pgroll migrate migrations

echo "✅ База данных успешно инициализирована!"
echo "📊 Моковые данные загружены в таблицу contacts"
echo "🌐 API доступен по адресу: http://localhost:8001"
echo "📚 Swagger UI: http://localhost:8001/swagger/index.html"
