package main

import (
	"contact/internal/config"
	"contact/internal/repository"
	"contact/internal/service"
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// Загружаем конфигурацию
	cfg, err := config.InitConfig("configs/main.yml")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфигурации: %v", err)
	}

	fmt.Printf("📋 Конфигурация: %+v\n", cfg)

	// Подключение к PostgreSQL
	cfgDB := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	fmt.Printf("🔗 Строка подключения: %s\n", cfgDB)

	configDB, err := pgxpool.ParseConfig(cfgDB)
	if err != nil {
		log.Fatal("Ошибка парсинга конфигурации БД:", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), configDB)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer pool.Close()

	fmt.Println("✅ Подключение к базе данных успешно")

	// Создаем репозиторий
	repo := repository.NewRepository(pool)
	fmt.Println("✅ Репозиторий создан")

	// Создаем сервис
	svc := service.NewContactService(repo)
	fmt.Println("✅ Сервис создан")

	// Тестируем получение контактов
	fmt.Println("🔍 Тестируем получение контактов...")
	contacts, err := svc.GetAllContacts()
	if err != nil {
		log.Fatal("Ошибка получения контактов:", err)
	}

	fmt.Printf("📊 Получено контактов: %d\n", len(contacts))
	for i, contact := range contacts {
		fmt.Printf("  %d. %s (%s)\n", i+1, contact.Name, contact.Email)
	}

	fmt.Println("✅ Тест завершен успешно")
}
