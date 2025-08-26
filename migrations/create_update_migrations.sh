#!/bin/bash

# Скрипт для создания миграций обновления данных

# Контакт 3
cat > migrations/update_data_3.sql << 'EOF'
UPDATE contacts SET 
  age = 35,
  company = 'Marketing Inc',
  position = 'Marketing Manager',
  department = 'Marketing',
  salary = 85000.00,
  is_active = true
WHERE id = '550e8400-e29b-41d4-a716-446655440003';
EOF

# Контакт 4
cat > migrations/update_data_4.sql << 'EOF'
UPDATE contacts SET 
  age = 26,
  company = 'Finance Group',
  position = 'Financial Analyst',
  department = 'Finance',
  salary = 70000.00,
  is_active = true
WHERE id = '550e8400-e29b-41d4-a716-446655440004';
EOF

# Контакт 5
cat > migrations/update_data_5.sql << 'EOF'
UPDATE contacts SET 
  age = 32,
  company = 'Sales Pro',
  position = 'Sales Representative',
  department = 'Sales',
  salary = 60000.00,
  is_active = true
WHERE id = '550e8400-e29b-41d4-a716-446655440005';
EOF

# Контакт 6
cat > migrations/update_data_6.sql << 'EOF'
UPDATE contacts SET 
  age = 29,
  company = 'HR Solutions',
  position = 'HR Specialist',
  department = 'Human Resources',
  salary = 55000.00,
  is_active = true
WHERE id = '550e8400-e29b-41d4-a716-446655440006';
EOF

# Контакт 7
cat > migrations/update_data_7.sql << 'EOF'
UPDATE contacts SET 
  age = 40,
  company = 'Legal Services',
  position = 'Legal Counsel',
  department = 'Legal',
  salary = 95000.00,
  is_active = true
WHERE id = '550e8400-e29b-41d4-a716-446655440007';
EOF

# Контакт 8
cat > migrations/update_data_8.sql << 'EOF'
UPDATE contacts SET 
  age = 27,
  company = 'Creative Agency',
  position = 'Content Creator',
  department = 'Content',
  salary = 50000.00,
  is_active = true
WHERE id = '550e8400-e29b-41d4-a716-446655440008';
EOF

# Контакт 9
cat > migrations/update_data_9.sql << 'EOF'
UPDATE contacts SET 
  age = 33,
  company = 'Operations Ltd',
  position = 'Operations Manager',
  department = 'Operations',
  salary = 80000.00,
  is_active = true
WHERE id = '550e8400-e29b-41d4-a716-446655440009';
EOF

# Контакт 10
cat > migrations/update_data_10.sql << 'EOF'
UPDATE contacts SET 
  age = 31,
  company = 'Research Lab',
  position = 'Research Scientist',
  department = 'Research',
  salary = 90000.00,
  is_active = true
WHERE id = '550e8400-e29b-41d4-a716-446655440010';
EOF

# Конвертируем все SQL файлы в миграции
for i in {3..10}; do
  pgroll convert migrations/update_data_$i.sql > migrations/update_mock_data_$i.yaml
done

# Удаляем SQL файлы
rm migrations/update_data_*.sql

echo "✅ Создано 8 миграций для обновления данных"
