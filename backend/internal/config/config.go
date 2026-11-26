package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"

	"filestorage/internal/adapter/postgres"
	"filestorage/pkg/filestorage"
	"filestorage/pkg/httpsrv"
	"filestorage/pkg/logger"
)

type Config struct {
	Postgres postgres.Config
	Storage  filestorage.Config
	HTTP     httpsrv.Config
	Logger   logger.Config
}

func MustLoad() Config {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		panic(fmt.Errorf("load configuration from environment: %w", err))
	}
	if cfg.HTTP.ReadTimeout <= 0 || cfg.HTTP.WriteTimeout <= 0 || cfg.HTTP.ShutdownTimeout <= 0 {
		panic("HTTP timeouts must be positive")
	}
	return cfg
}
