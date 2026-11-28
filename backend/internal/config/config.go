package config

import (
	"errors"
	"fmt"

	"github.com/caarlos0/env/v11"

	"filestorage/internal/adapter/postgres"
	"filestorage/internal/usecases/v1/files/upload"
	"filestorage/pkg/filestorage"
	"filestorage/pkg/httpsrv"
	"filestorage/pkg/logger"
	"filestorage/pkg/telemetry"
)

type Config struct {
	Postgres  postgres.Config
	Storage   filestorage.Config
	HTTP      httpsrv.Config
	Logger    logger.Config
	Upload    upload.Config
	Telemetry telemetry.Config
}

func MustLoad() Config {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		panic(fmt.Errorf("load configuration from environment: %w", err))
	}
	if err := cfg.Validate(); err != nil {
		panic(fmt.Errorf("validate configuration: %w", err))
	}
	return cfg
}

func (c Config) Validate() error {
	return errors.Join(
		c.Postgres.Validate(),
		c.Storage.Validate(),
		c.HTTP.Validate(),
		c.Logger.Validate(),
		c.Upload.Validate(),
		c.Telemetry.Validate(),
	)
}
