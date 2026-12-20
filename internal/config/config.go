package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	Env         string
	DatabaseUrl string
	JwtSerect   string
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{}
	cfg.DatabaseUrl = os.Getenv("DATABASE_URL")
	if cfg.DatabaseUrl == "" {
		return nil, fmt.Errorf("DATABASE_URL is required but not set")
	}

	cfg.Port = os.Getenv("PORT")
	if cfg.Port == "" {
		cfg.Port = "8080" // sensible default
	}

	cfg.Env = os.Getenv("ENV")
	if cfg.Env == "" {
		cfg.Env = "dev"
	}

	cfg.JwtSerect = os.Getenv("JWT_SERECT")
	if cfg.Env == "" {
		return nil, fmt.Errorf("JWT_SERECT is required")
	}

	return cfg, nil
}

func (c *Config) IsDev() bool {
	return c.Env == "dev"
}

func (c *Config) ServerAddress() string {
	return ":" + c.Port
}
