package config

import (
	"fmt"
	"log/slog"
	"time"

	"github.com/caarlos0/env/v11"

	"go-template/internal/transport/httpserver"
	"go-template/internal/transport/metrics"
)

type Config struct {
	Env      string     `env:"ENV,required,notEmpty"`
	LogLevel slog.Level `env:"LOG_LEVEL,required,notEmpty"`

	ServiceName    string `env:"SERVICE_NAME,required,notEmpty"`
	ServiceVersion string `env:"SERVICE_VERSION,required,notEmpty"`

	GracefulShutdownTimeout time.Duration `env:"GRACEFUL_SHUTDOWN_TIMEOUT,required,notEmpty"`

	HTTPServer    httpserver.Config
	MetricsServer metrics.Config
}

func Load() (*Config, error) {
	cfg := &Config{}

	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	return cfg, nil
}
