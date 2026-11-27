package storage

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	FilePath         string        `envconfig:"FILE_PATH"`
	SnapshotInterval time.Duration `envconfig:"SNAPSHOT_INTERVAL" default:"30s"`
}

// NewConfig читает STORAGE_* из окружения (путь снимка и интервал записи).
func NewConfig() (Config, error) {
	var config Config
	if err := envconfig.Process("STORAGE", &config); err != nil {
		return Config{}, fmt.Errorf("failed to process STORAGE environment variables: %w", err)
	}
	return config, nil
}
