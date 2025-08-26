package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Http        HttpConfig  `mapstructure:"http"`
	Database    Database    `mapstructure:"database"`
	MongoDB     MongoDB     `mapstructure:"mongo_db"`
	QueryLimits QueryLimits `mapstructure:"query_limits"`
}

type HttpConfig struct {
	Host           string        `mapstructure:"host"`
	Port           string        `mapstructure:"port"`
	MaxHeaderBytes int           `mapstructure:"maxHeaderBytes"`
	ReadTimeout    time.Duration `mapstructure:"readTimeout"`
	WriteTimeout   time.Duration `mapstructure:"writeTimeout"`
}

type Database struct {
	Host     string `mapstructure:"host"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	Port     string `mapstructure:"port"`
	SslMode  string `mapstructure:"sslmode"`
	TimeZone string `mapstructure:"timezone"`
}

type MongoDB struct {
	URL string `mapstructure:"url"`
}

// QueryLimits содержит ограничения для OData-подобных запросов
type QueryLimits struct {
	MaxTop        int `mapstructure:"max_top" validate:"min=1,max=1000"`           // Максимальное количество записей в $top
	MaxSkip       int `mapstructure:"max_skip" validate:"min=0,max=10000"`         // Максимальное количество записей в $skip
	MaxFilterLen  int `mapstructure:"max_filter_len" validate:"min=100,max=5000"`  // Максимальная длина фильтра
	MaxOrderByLen int `mapstructure:"max_order_by_len" validate:"min=50,max=1000"` // Максимальная длина сортировки
	MaxSelectLen  int `mapstructure:"max_select_len" validate:"min=50,max=500"`    // Максимальная длина выборки полей
	MaxSearchLen  int `mapstructure:"max_search_len" validate:"min=10,max=200"`    // Максимальная длина поиска
}

// Validate проверяет корректность конфигурации
func (c *Config) Validate() error {
	if err := c.validateHttp(); err != nil {
		return fmt.Errorf("HTTP config validation failed: %w", err)
	}

	if err := c.validateDatabase(); err != nil {
		return fmt.Errorf("Database config validation failed: %w", err)
	}

	if err := c.validateQueryLimits(); err != nil {
		return fmt.Errorf("Query limits validation failed: %w", err)
	}

	return nil
}

// validateHttp проверяет HTTP конфигурацию
func (c *Config) validateHttp() error {
	if c.Http.Port == "" {
		return fmt.Errorf("HTTP port is required")
	}

	if c.Http.MaxHeaderBytes <= 0 {
		return fmt.Errorf("maxHeaderBytes must be positive")
	}

	if c.Http.ReadTimeout <= 0 {
		return fmt.Errorf("readTimeout must be positive")
	}

	if c.Http.WriteTimeout <= 0 {
		return fmt.Errorf("writeTimeout must be positive")
	}

	return nil
}

// validateDatabase проверяет конфигурацию базы данных
func (c *Config) validateDatabase() error {
	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}

	if c.Database.User == "" {
		return fmt.Errorf("database user is required")
	}

	if c.Database.DBName == "" {
		return fmt.Errorf("database name is required")
	}

	if c.Database.Port == "" {
		return fmt.Errorf("database port is required")
	}

	return nil
}

// validateQueryLimits проверяет ограничения запросов
func (c *Config) validateQueryLimits() error {
	limits := &c.QueryLimits

	if limits.MaxTop < 1 || limits.MaxTop > 1000 {
		return fmt.Errorf("max_top must be between 1 and 1000, got %d", limits.MaxTop)
	}

	if limits.MaxSkip < 0 || limits.MaxSkip > 10000 {
		return fmt.Errorf("max_skip must be between 0 and 10000, got %d", limits.MaxSkip)
	}

	if limits.MaxFilterLen < 100 || limits.MaxFilterLen > 5000 {
		return fmt.Errorf("max_filter_len must be between 100 and 5000, got %d", limits.MaxFilterLen)
	}

	if limits.MaxOrderByLen < 50 || limits.MaxOrderByLen > 1000 {
		return fmt.Errorf("max_order_by_len must be between 50 and 1000, got %d", limits.MaxOrderByLen)
	}

	if limits.MaxSelectLen < 50 || limits.MaxSelectLen > 500 {
		return fmt.Errorf("max_select_len must be between 50 and 500, got %d", limits.MaxSelectLen)
	}

	if limits.MaxSearchLen < 10 || limits.MaxSearchLen > 200 {
		return fmt.Errorf("max_search_len must be between 10 and 200, got %d", limits.MaxSearchLen)
	}

	return nil
}

// GetQueryLimits возвращает ограничения запросов с значениями по умолчанию
func (c *Config) GetQueryLimits() QueryLimits {
	limits := c.QueryLimits

	// Устанавливаем значения по умолчанию, если не заданы
	if limits.MaxTop == 0 {
		limits.MaxTop = 100
	}
	if limits.MaxSkip == 0 {
		limits.MaxSkip = 1000
	}
	if limits.MaxFilterLen == 0 {
		limits.MaxFilterLen = 1000
	}
	if limits.MaxOrderByLen == 0 {
		limits.MaxOrderByLen = 200
	}
	if limits.MaxSelectLen == 0 {
		limits.MaxSelectLen = 100
	}
	if limits.MaxSearchLen == 0 {
		limits.MaxSearchLen = 50
	}

	return limits
}

func InitConfig(configPath string) (*Config, error) {
	viper.SetConfigFile(configPath + "/main.yml")
	viper.SetConfigType("yml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg *Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Валидируем конфигурацию
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}
