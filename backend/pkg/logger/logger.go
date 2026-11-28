package logger

import (
	"fmt"
	"io"
	"os"

	"github.com/rs/zerolog"
)

type Event = zerolog.Event

type Logger interface {
	Trace() *Event
	Debug() *Event
	Info() *Event
	Warn() *Event
	Error() *Event
	Fatal() *Event
	Panic() *Event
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

func (l *Zerolog) Trace() *Event { return l.base.Trace() }
func (l *Zerolog) Debug() *Event { return l.base.Debug() }
func (l *Zerolog) Warn() *Event  { return l.base.Warn() }
func (l *Zerolog) Fatal() *Event { return l.base.Fatal() }
func (l *Zerolog) Panic() *Event { return l.base.Panic() }

func (c Config) Validate() error {
	if _, err := zerolog.ParseLevel(c.Level); err != nil {
		return fmt.Errorf("parse LOG_LEVEL: %w", err)
	}
	if c.Format != "json" && c.Format != "console" {
		return fmt.Errorf("invalid LOG_FORMAT %q", c.Format)
	}
	return nil
}
