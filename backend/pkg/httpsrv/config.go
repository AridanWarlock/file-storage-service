package httpsrv

import (
	"fmt"
	"net"
	"time"

	"filestorage/pkg/validate"
)

type Config struct {
	Address         string        `env:"HTTP_ADDRESS" envDefault:":8080" validate:"required"`
	ReadTimeout     time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"15m" validate:"gt=0"`
	WriteTimeout    time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"20m" validate:"gt=0"`
	ShutdownTimeout time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s" validate:"gt=0"`
}

func (c Config) Validate() error {
	if err := validate.CheckStruct(c); err != nil {
		return fmt.Errorf("HTTP configuration: %w", err)
	}
	if _, _, err := net.SplitHostPort(c.Address); err != nil {
		return fmt.Errorf("HTTP address: %w", err)
	}
	return nil
}
