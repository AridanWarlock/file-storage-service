package postgres

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"time"

	sq "github.com/Masterminds/squirrel"

	"filestorage/pkg/postgres/poolx"
)

type Config struct {
	ConnectionString string
	Host             string        `env:"POSTGRES_HOST,required,notEmpty"`
	Port             uint16        `env:"POSTGRES_PORT" envDefault:"5432"`
	Database         string        `env:"POSTGRES_DB,required,notEmpty"`
	User             string        `env:"POSTGRES_USER,required,notEmpty"`
	Password         string        `env:"POSTGRES_PASSWORD,required,notEmpty"`
	SSLMode          string        `env:"POSTGRES_SSLMODE" envDefault:"prefer"`
	Timeout          time.Duration `env:"POSTGRES_TIMEOUT" envDefault:"5s"`
}

type Repository struct {
	pool    *poolx.Client
	builder sq.StatementBuilderType
}

func New(ctx context.Context, cfg Config) (*Repository, error) {
	pool, err := poolx.New(ctx, poolx.Config{
		ConnectionString: cfg.connectionString(),
		Timeout:          cfg.Timeout,
	})
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL repository: %w", err)
	}
	return &Repository{pool: pool, builder: sq.StatementBuilder.PlaceholderFormat(sq.Dollar)}, nil
}

func (r *Repository) Close() {
	r.pool.Close()
}

func (c Config) connectionString() string {
	if c.ConnectionString != "" {
		return c.ConnectionString
	}
	values := url.Values{"sslmode": {c.SSLMode}}
	address := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.User, c.Password),
		Host:     net.JoinHostPort(c.Host, strconv.Itoa(int(c.Port))),
		Path:     "/" + c.Database,
		RawPath:  "/" + url.PathEscape(c.Database),
		RawQuery: values.Encode(),
	}
	return address.String()
}
