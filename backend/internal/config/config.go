package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/caarlos0/env/v11"

	"filestorage/internal/adapter/postgres"
	"filestorage/internal/files/v1/usecases/upload"
	"filestorage/pkg/filestorage"
	"filestorage/pkg/httpsrv"
	"filestorage/pkg/logger"
	"filestorage/pkg/secret"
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
	cfg, err := parse(env.ToMap(os.Environ()))
	if err != nil {
		panic(fmt.Errorf("load configuration from environment: %w", err))
	}
	if err := cfg.Validate(); err != nil {
		panic(fmt.Errorf("validate configuration: %w", err))
	}
	return cfg
}

func parse(environment map[string]string) (Config, error) {
	secret.PrepareEnv(environment, "POSTGRES_PASSWORD")
	return env.ParseAsWithOptions[Config](env.Options{Environment: environment})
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
