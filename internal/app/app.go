package app

import (
	"contact/internal/config"
	"contact/internal/delivery"
	"contact/internal/repository"
	"contact/internal/server"
	"contact/internal/service"
	"contact/pkg/pgxlogger"
	"os"
	"os/signal"
	"syscall"
	"time"

	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ctx = context.TODO()

func Run(configPath string) error {
	cfg, err := config.InitConfig(configPath)
	if err != nil {
		log.Fatalf("Не могу получить данные из конфигурационного файла: %v", err)
	}

	fmt.Println(cfg)

	cfgDB := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.Database.User, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.DBName)
	// Подключение к PostgreSQL
	configDB, err := pgxpool.ParseConfig(cfgDB)
	if err != nil {
		log.Fatal(err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, configDB)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	logger := pgxlogger.New()
	configDB.ConnConfig.Tracer = logger

	repos := repository.NewRepository(pool)
	services := service.NewServices(repos)
	handlers := delivery.NewHandler(services)

	srv := server.NewServer(cfg, handlers.Init(cfg))

	go func() {
		if err := srv.Run(); err != nil {
			log.Printf("error occurred while running http server: %s\n", err)
		}
	}()

	// Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	<-quit

	const timeout = 5 * time.Second

	ctx, shutdown := context.WithTimeout(context.Background(), timeout)
	defer shutdown()

	if err := srv.Stop(ctx); err != nil {
		log.Printf("failed to stop server: %v", err)
	}
	return nil
}
