package server

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	Host            string        `default:""`
	Port            string        `default:"6379"`
	ShutdownTimeout time.Duration `envconfig:"SHUTDOWN_TIMEOUT" default:"10s"`
}

// NewConfig читает TCP_* из окружения (хост, порт, таймаут остановки); при ошибке паникует.
func NewConfig() Config {
	var config Config
	if err := envconfig.Process("TCP", &config); err != nil {
		err := fmt.Errorf("failed to get tcp config: %w", err)
		panic(err)
	}
	return config
}
