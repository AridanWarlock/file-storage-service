package logger

import (
	"io"
	"log"
	"strings"

	"github.com/rs/zerolog"
)

type Logger struct {
	base zerolog.Logger
}

func New(output io.Writer) *Logger {
	return &Logger{
		base: zerolog.New(zerolog.SyncWriter(output)).With().Timestamp().Logger(),
	}
}

func (l *Logger) Info(message string, fields map[string]any) {
	l.base.Info().Fields(fields).Msg(message)
}

func (l *Logger) Error(message string, err error, fields map[string]any) {
	l.base.Error().Err(err).Fields(fields).Msg(message)
}

func (l *Logger) StdlibErrorLogger() *log.Logger {
	return log.New(errorWriter{logger: l}, "", 0)
}

type errorWriter struct {
	logger *Logger
}

func (w errorWriter) Write(p []byte) (int, error) {
	w.logger.Error(strings.TrimSuffix(string(p), "\n"), nil, nil)
	return len(p), nil
}
