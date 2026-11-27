package journal

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type Config struct {
	FilePath string `envconfig:"FILE_PATH"`
}

// NewConfig читает JOURNAL_* из окружения; при ошибке паникует.
func NewConfig() Config {
	var config Config
	if err := envconfig.Process("JOURNAL", &config); err != nil {
		err := fmt.Errorf("failed to get journal config: %w", err)
		panic(err)
	}
	return config
}
