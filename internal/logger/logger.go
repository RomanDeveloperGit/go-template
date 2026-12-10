package logger

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
)

var ErrNilWriter = errors.New("writer is nil")

func New(
	writer io.Writer,
	level slog.Level,
	serviceName, serviceVersion string,
) (*slog.Logger, error) {
	if writer == nil {
		return nil, fmt.Errorf("setup logger: %w", ErrNilWriter)
	}

	handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: level,
	})

	return slog.New(handler).With(
		slog.String("service", serviceName),
		slog.String("version", serviceVersion),
	), nil
}
