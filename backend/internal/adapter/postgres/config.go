package postgres

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	"filestorage/pkg/secret"
	"filestorage/pkg/validate"
)

type Config struct {
	Host     string        `env:"POSTGRES_HOST" validate:"required"`
	Port     uint16        `env:"POSTGRES_PORT" envDefault:"5432" validate:"gt=0"`
	Database secret.Secret `env:"POSTGRES_DB,required" validate:"required"`
	User     secret.Secret `env:"POSTGRES_USER,required" validate:"required"`
	Password secret.Secret `env:"POSTGRES_PASSWORD,required" validate:"required"`
	SSLMode  string        `env:"POSTGRES_SSLMODE" envDefault:"disable" validate:"oneof=disable allow prefer require verify-ca verify-full"`
	Timeout  time.Duration `env:"POSTGRES_TIMEOUT" envDefault:"5s" validate:"gt=0"`
}

func (c Config) Validate() error {
	if err := validate.CheckStruct(c); err != nil {
		return fmt.Errorf("PostgreSQL configuration: %w", err)
	}
	return nil
}

func (c Config) ConnectionString() string {
	address := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(string(c.User), string(c.Password)),
		Host:     net.JoinHostPort(c.Host, strconv.Itoa(int(c.Port))),
		Path:     "/" + string(c.Database),
		RawPath:  "/" + url.PathEscape(string(c.Database)),
		RawQuery: url.Values{"sslmode": {c.SSLMode}}.Encode(),
	}
	return address.String()
}
