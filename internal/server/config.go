package server

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Host            string
	Port            string
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT"`
}

// NewConfig читает HTTP_* из окружения (хост, порт, таймаут shutdown); при ошибке паникует.
func NewConfig() Config {
	var config Config
	if err := envconfig.Process("HTTP", &config); err != nil {
		err := fmt.Errorf("failed to get http config: %w", err)
		panic(err)
	}
	return config
}
