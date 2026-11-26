package logger

import (
	"fmt"
	"io"
	"os"

	"github.com/rs/zerolog"
)

type Event = zerolog.Event

type Logger interface {
	Info() *Event
	Error() *Event
}

type Config struct {
	Level  string `env:"LOG_LEVEL" envDefault:"info"`
	Format string `env:"LOG_FORMAT" envDefault:"json"`
}

type Zerolog struct {
	base zerolog.Logger
}

func New(cfg Config) (*Zerolog, error) {
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("parse LOG_LEVEL: %w", err)
	}
	var output io.Writer = os.Stdout
	switch cfg.Format {
	case "json":
	case "console":
		output = zerolog.ConsoleWriter{Out: output}
	default:
		return nil, fmt.Errorf("invalid LOG_FORMAT %q", cfg.Format)
	}
	logger := NewWriter(output)
	logger.base = logger.base.Level(level)
	return logger, nil
}

func NewWriter(output io.Writer) *Zerolog {
	return &Zerolog{
		base: zerolog.New(zerolog.SyncWriter(output)).With().Timestamp().Logger(),
	}
}

func (l *Zerolog) Info() *Event  { return l.base.Info() }
func (l *Zerolog) Error() *Event { return l.base.Error() }
