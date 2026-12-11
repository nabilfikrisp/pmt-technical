package logger

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

func New(output io.Writer, service string) *slog.Logger {
	handler := slog.NewJSONHandler(output, &slog.HandlerOptions{ReplaceAttr: formatJSONField})
	return slog.New(handler).With("service", service, "pid", os.Getpid())
}

func formatJSONField(_ []string, field slog.Attr) slog.Attr {
	switch field.Key {
	case slog.TimeKey:
		return slog.Time("time", field.Value.Time().UTC())
	case slog.LevelKey:
		return slog.String("level", strings.ToLower(field.Value.String()))
	case slog.MessageKey:
		field.Key = "event"
	}
	return field
}
