package config

import (
	"testing"
	"time"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				Http: HttpConfig{
					Host:           "127.0.0.1",
					Port:           "8001",
					MaxHeaderBytes: 20,
					ReadTimeout:    50 * time.Second,
					WriteTimeout:   50 * time.Second,
				},
				Database: Database{
					Host:     "localhost",
					User:     "postgres",
					Password: "postgres",
					DBName:   "contact_db",
					Port:     "5432",
				},
				QueryLimits: QueryLimits{
					MaxTop:        100,
					MaxSkip:       1000,
					MaxFilterLen:  1000,
					MaxOrderByLen: 200,
					MaxSelectLen:  100,
					MaxSearchLen:  50,
				},
			},
			wantErr: false,
		},
		{
			name: "invalid HTTP port",
			config: &Config{
				Http: HttpConfig{
					Host:           "127.0.0.1",
					Port:           "",
					MaxHeaderBytes: 20,
					ReadTimeout:    50 * time.Second,
					WriteTimeout:   50 * time.Second,
				},
				Database: Database{
					Host:     "localhost",
					User:     "postgres",
					Password: "postgres",
					DBName:   "contact_db",
					Port:     "5432",
				},
				QueryLimits: QueryLimits{
					MaxTop:        100,
					MaxSkip:       1000,
					MaxFilterLen:  1000,
					MaxOrderByLen: 200,
					MaxSelectLen:  100,
					MaxSearchLen:  50,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid database host",
			config: &Config{
				Http: HttpConfig{
					Host:           "127.0.0.1",
					Port:           "8001",
					MaxHeaderBytes: 20,
					ReadTimeout:    50 * time.Second,
					WriteTimeout:   50 * time.Second,
				},
				Database: Database{
					Host:     "",
					User:     "postgres",
					Password: "postgres",
					DBName:   "contact_db",
					Port:     "5432",
				},
				QueryLimits: QueryLimits{
					MaxTop:        100,
					MaxSkip:       1000,
					MaxFilterLen:  1000,
					MaxOrderByLen: 200,
					MaxSelectLen:  100,
					MaxSearchLen:  50,
				},
			},
			wantErr: true,
		},
		{
			name: "invalid query limits - max_top too high",
			config: &Config{
				Http: HttpConfig{
					Host:           "127.0.0.1",
					Port:           "8001",
					MaxHeaderBytes: 20,
					ReadTimeout:    50 * time.Second,
					WriteTimeout:   50 * time.Second,
				},
				Database: Database{
					Host:     "localhost",
					User:     "postgres",
					Password: "postgres",
					DBName:   "contact_db",
					Port:     "5432",
				},
				QueryLimits: QueryLimits{
					MaxTop:        2000, // Слишком высоко
					MaxSkip:       1000,
					MaxFilterLen:  1000,
					MaxOrderByLen: 200,
					MaxSelectLen:  100,
					MaxSearchLen:  50,
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Config.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfig_GetQueryLimits(t *testing.T) {
	config := &Config{
		QueryLimits: QueryLimits{
			MaxTop:        50,
			MaxSkip:       500,
			MaxFilterLen:  800,
			MaxOrderByLen: 150,
			MaxSelectLen:  80,
			MaxSearchLen:  30,
		},
	}

	limits := config.GetQueryLimits()

	if limits.MaxTop != 50 {
		t.Errorf("Expected MaxTop to be 50, got %d", limits.MaxTop)
	}
	if limits.MaxSkip != 500 {
		t.Errorf("Expected MaxSkip to be 500, got %d", limits.MaxSkip)
	}
}

func TestConfig_GetQueryLimits_Defaults(t *testing.T) {
	config := &Config{
		QueryLimits: QueryLimits{}, // Пустые значения
	}

	limits := config.GetQueryLimits()

	// Проверяем значения по умолчанию
	if limits.MaxTop != 100 {
		t.Errorf("Expected default MaxTop to be 100, got %d", limits.MaxTop)
	}
	if limits.MaxSkip != 1000 {
		t.Errorf("Expected default MaxSkip to be 1000, got %d", limits.MaxSkip)
	}
	if limits.MaxFilterLen != 1000 {
		t.Errorf("Expected default MaxFilterLen to be 1000, got %d", limits.MaxFilterLen)
	}
	if limits.MaxOrderByLen != 200 {
		t.Errorf("Expected default MaxOrderByLen to be 200, got %d", limits.MaxOrderByLen)
	}
	if limits.MaxSelectLen != 100 {
		t.Errorf("Expected default MaxSelectLen to be 100, got %d", limits.MaxSelectLen)
	}
	if limits.MaxSearchLen != 50 {
		t.Errorf("Expected default MaxSearchLen to be 50, got %d", limits.MaxSearchLen)
	}
}
