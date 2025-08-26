#!/bin/bash

# Примеры использования OData-подобного API для контактов
# Убедитесь, что сервер запущен на localhost:8080

BASE_URL="http://localhost:8080/contacts/query"

echo "=== OData-подобный API для контактов ==="
echo

# 1. Получить все контакты
echo "1. Получить все контакты:"
curl -s "$BASE_URL" | jq '.'
echo

# 2. Фильтрация по имени
echo "2. Фильтрация по имени (name eq 'John Doe'):"
curl -s "$BASE_URL?\$filter=name eq 'John Doe'" | jq '.'
echo

# 3. Поиск по тексту
echo "3. Поиск по тексту (содержит 'john'):"
curl -s "$BASE_URL?\$search=john" | jq '.'
echo

# 4. Выбор полей
echo "4. Выбор только имени и email:"
curl -s "$BASE_URL?\$select=name,email" | jq '.'
echo

# 5. Пагинация
echo "5. Пагинация (первые 2 записи):"
curl -s "$BASE_URL?\$top=2" | jq '.'
echo

# 6. Сортировка
echo "6. Сортировка по имени (по возрастанию):"
curl -s "$BASE_URL?\$orderby=name asc" | jq '.'
echo

# 7. Подсчет записей
echo "7. Получить количество записей:"
curl -s "$BASE_URL?\$count=true" | jq '.'
echo

# 8. Комбинированный запрос
echo "8. Комбинированный запрос (фильтр + выбор полей + пагинация):"
curl -s "$BASE_URL?\$filter=contains(name, 'John')&\$select=name,email&\$top=1" | jq '.'
echo

# 9. Сложная фильтрация
echo "9. Сложная фильтрация (OR условие):"
curl -s "$BASE_URL?\$filter=name eq 'John Doe' or name eq 'Jane Smith'" | jq '.'
echo

# 10. Фильтрация с contains
echo "10. Фильтрация с contains (email содержит 'gmail'):"
curl -s "$BASE_URL?\$filter=contains(email, 'gmail')" | jq '.'
echo

# 11. Пагинация с пропуском
echo "11. Пагинация с пропуском (пропустить 1, взять 1):"
curl -s "$BASE_URL?\$skip=1&\$top=1" | jq '.'
echo

# 12. Поиск с подсчетом
echo "12. Поиск с подсчетом:"
curl -s "$BASE_URL?\$search=john&\$count=true" | jq '.'
echo

echo "=== Примеры завершены ==="


