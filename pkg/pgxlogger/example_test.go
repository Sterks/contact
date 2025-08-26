package pgxlogger_test

import (
	"context"
	"fmt"
	"log"
	"testing"
	"time"

	"contact/pkg/pgxlogger"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ExampleQueryLogger() {
	ctx := context.Background()

	// Подключение к PostgreSQL с логированием
	config, err := pgxpool.ParseConfig("postgres://user:password@localhost:5432/dbname")
	if err != nil {
		log.Fatal(err)
	}

	// Настраиваем логгер
	logger := pgxlogger.New()
	logger.SlowThreshold = 50 * time.Millisecond // помечаем запросы медленнее 50ms
	config.ConnConfig.Tracer = logger

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	// Быстрый запрос
	var fast string
	_ = pool.QueryRow(ctx, "SELECT 'fast query'").Scan(&fast)

	// Медленный запрос (имитация)
	var slow string
	_ = pool.QueryRow(ctx, "SELECT pg_sleep(0.1), 'slow query'").Scan(nil, &slow)

	// Запрос с ошибкой
	var result string
	err = pool.QueryRow(ctx, "SELECT non_existent_column FROM non_existent_table").Scan(&result)
	if err != nil {
		fmt.Println("Expected error:", err)
	}
}

func TestQueryLogger(t *testing.T) {
	ExampleQueryLogger()
}
