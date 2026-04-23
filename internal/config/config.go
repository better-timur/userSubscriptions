package config

import (
	"github.com/joho/godotenv"
	"os"
	"strings"
	"time"
)

type Config struct {
	App AppConfig
	DB  DBConfig
}

type AppConfig struct {
	Port            string
	ShutdownTimeout time.Duration
}

type DBConfig struct {
	DSN string
}

func Load() (Config, error) {
	_ = godotenv.Load()

	timeout, _ := time.ParseDuration(os.Getenv("SHUTDOWN_TIMEOUT"))
	cfg := Config{
		App: AppConfig{
			Port:            ":" + strings.TrimPrefix(os.Getenv("APP_PORT"), ":"),
			ShutdownTimeout: timeout,
		},
		DB: DBConfig{
			DSN: os.Getenv("DATABASE_URL"),
		},
	}

	return cfg, nil
}
