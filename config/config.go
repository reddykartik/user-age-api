package config

import (
	"errors"
	_ "github.com/joho/godotenv/autoload"
	"os"
)

type Config struct {
	AppPort     string
	DatabaseURL string
}

func Load() (Config, error) {
	cfg := Config{
		AppPort: func() string {
			if v := os.Getenv("APP_PORT"); v != "" {
				return v
			}
			return "3000"
		}(),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL missing")
	}
	return cfg, nil
}
