package config

import (
	"sync"
	"time"

	"github.com/go-fynx/envload"
)

type Config struct {
	Port            string        `env:"PORT" default:"8080"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" default:"10s"`
	DatabaseURL     string        `env:"DATABASE_URL" required:"true"`
}

var (
	instance Config
	once     sync.Once
	loadErr  error
)

// Load initializes configuration (call once at startup)
func Load(envPath string) error {
	once.Do(func() {
		loadErr = envload.LoadAndParse(envPath, &instance)
	})
	return loadErr
}

// Get returns the loaded configuration
func Get() Config {
	return instance
}
