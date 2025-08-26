#!/bin/bash

# Примеры API запросов для тестирования Contact API

BASE_URL="http://localhost:8001"

echo "🚀 Тестирование Contact API"
echo "=========================="

# Проверка доступности API
echo "1. Проверка доступности API..."
curl -s "$BASE_URL/ping" && echo " ✅ API доступен" || echo " ❌ API недоступен"

echo ""
echo "2. Получение всех контактов..."
curl -s "$BASE_URL/contacts" | jq '.' 2>/dev/null || curl -s "$BASE_URL/contacts"

echo ""
echo "3. Получение контактов с OData-фильтрацией (возраст > 30)..."
curl -s "$BASE_URL/contacts/query?%24filter=age%20gt%2030" | jq '.' 2>/dev/null || curl -s "$BASE_URL/contacts/query?%24filter=age%20gt%2030"

echo ""
echo "4. Получение контактов из Engineering отдела..."
curl -s "$BASE_URL/contacts/query?%24filter=department%20eq%20%27Engineering%27" | jq '.' 2>/dev/null || curl -s "$BASE_URL/contacts/query?%24filter=department%20eq%20%27Engineering%27"

echo ""
echo "5. Получение контактов с зарплатой > 70000, отсортированных по имени..."
curl -s "$BASE_URL/contacts/query?%24filter=salary%20gt%2070000&%24orderby=name%20asc" | jq '.' 2>/dev/null || curl -s "$BASE_URL/contacts/query?%24filter=salary%20gt%2070000&%24orderby=name%20asc"

echo ""
echo "6. Получение только имени и email первых 3 контактов..."
curl -s "$BASE_URL/contacts/query?%24select=name,email&%24top=3" | jq '.' 2>/dev/null || curl -s "$BASE_URL/contacts/query?%24select=name,email&%24top=3"

echo ""
echo "7. Создание нового контакта..."
NEW_CONTACT='{
  "name": "Test User",
  "email": "test.user@example.com",
  "phone": "+1234567890",
  "age": 25,
  "company": "Test Company",
  "position": "Test Position",
  "department": "Test Department",
  "salary": 50000.00,
  "is_active": true
}'

RESPONSE=$(curl -s -X POST "$BASE_URL/contacts" \
  -H "Content-Type: application/json" \
  -d "$NEW_CONTACT")

echo "$RESPONSE" | jq '.' 2>/dev/null || echo "$RESPONSE"

# Извлекаем ID созданного контакта для последующих операций
CONTACT_ID=$(echo "$RESPONSE" | jq -r '.id' 2>/dev/null || echo "550e8400-e29b-41d4-a716-446655440001")

echo ""
echo "8. Получение контакта по ID ($CONTACT_ID)..."
curl -s "$BASE_URL/contacts/$CONTACT_ID" | jq '.' 2>/dev/null || curl -s "$BASE_URL/contacts/$CONTACT_ID"

echo ""
echo "9. Обновление контакта..."
UPDATED_CONTACT='{
  "name": "Updated Test User",
  "email": "updated.test.user@example.com",
  "phone": "+9876543210",
  "age": 26,
  "company": "Updated Test Company",
  "position": "Updated Test Position",
  "department": "Updated Test Department",
  "salary": 55000.00,
  "is_active": true
}'

curl -s -X PUT "$BASE_URL/contacts/$CONTACT_ID" \
  -H "Content-Type: application/json" \
  -d "$UPDATED_CONTACT" | jq '.' 2>/dev/null || curl -s -X PUT "$BASE_URL/contacts/$CONTACT_ID" \
  -H "Content-Type: application/json" \
  -d "$UPDATED_CONTACT"

echo ""
echo "10. Поиск контактов по тексту 'John'..."
curl -s "$BASE_URL/contacts/query?%24search=John" | jq '.' 2>/dev/null || curl -s "$BASE_URL/contacts/query?%24search=John"

echo ""
echo "11. Получение контактов с пагинацией (первые 2)..."
curl -s "$BASE_URL/contacts/query?%24top=2&%24skip=0" | jq '.' 2>/dev/null || curl -s "$BASE_URL/contacts/query?%24top=2&%24skip=0"

echo ""
echo "12. Получение контактов с подсчетом общего количества..."
curl -s "$BASE_URL/contacts/query?%24count=true" | jq '.' 2>/dev/null || curl -s "$BASE_URL/contacts/query?%24count=true"

echo ""
echo "✅ Тестирование завершено!"
echo ""
echo "📚 Swagger UI доступен по адресу: $BASE_URL/swagger/index.html"
echo "🔧 Для просмотра всех доступных команд выполните: make help"
