package postgres

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"filestorage/pkg/validate"
)

type Config struct {
	Host         string        `env:"POSTGRES_HOST" validate:"required"`
	Port         uint16        `env:"POSTGRES_PORT" envDefault:"5432" validate:"gt=0"`
	Database     string        `env:"POSTGRES_DB" validate:"required"`
	User         string        `env:"POSTGRES_USER" validate:"required"`
	PasswordFile string        `env:"POSTGRES_PASSWORD_FILE" validate:"required"`
	SSLMode      string        `env:"POSTGRES_SSLMODE" envDefault:"disable" validate:"oneof=disable allow prefer require verify-ca verify-full"`
	Timeout      time.Duration `env:"POSTGRES_TIMEOUT" envDefault:"5s" validate:"gt=0"`
}

func (c Config) Validate() error {
	if err := validate.CheckStruct(c); err != nil {
		return fmt.Errorf("PostgreSQL configuration: %w", err)
	}
	return nil
}

func (c Config) ConnectionString() (string, error) {
	secret, err := os.ReadFile(c.PasswordFile)
	if err != nil {
		return "", fmt.Errorf("read PostgreSQL password file: %w", err)
	}
	password := strings.TrimRight(string(secret), "\r\n")
	if password == "" {
		return "", fmt.Errorf("PostgreSQL password file is empty")
	}
	address := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, password),
		Host:     net.JoinHostPort(c.Host, strconv.Itoa(int(c.Port))),
		Path:     "/" + c.Database,
		RawPath:  "/" + url.PathEscape(c.Database),
		RawQuery: url.Values{"sslmode": {c.SSLMode}}.Encode(),
	}
	return address.String(), nil
}
