package logger

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/rs/zerolog"

	"filestorage/pkg/validate"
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
	Level  string `env:"LOG_LEVEL" envDefault:"info" validate:"oneof=trace debug info warn error fatal panic disabled"`
	Format string `env:"LOG_FORMAT" envDefault:"json" validate:"oneof=json console"`
}

type Zerolog struct {
	base zerolog.Logger
}

func New(cfg Config) (*Zerolog, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("parse LOG_LEVEL: %w", err)
	}
	var output io.Writer = os.Stdout
	if cfg.Format == "console" {
		output = zerolog.ConsoleWriter{Out: output}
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
	c.Level = strings.ToLower(c.Level)
	return validate.CheckStruct(c)
}
