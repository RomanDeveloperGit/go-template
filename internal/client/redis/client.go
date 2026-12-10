package redis

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"
	goredis "github.com/redis/go-redis/v9"
)

type Client struct {
	client *goredis.Client
	log    *slog.Logger
	cfg    Config
}

func New(cfg Config, log *slog.Logger) *Client {
	return &Client{
		client: goredis.NewClient(cfg.ClientOptions()),
		log:    log,
		cfg:    cfg,
	}
}

func (c *Client) Ping(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("ping redis: %w", err)
	}

	return nil
}

func (c *Client) Startup(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, c.cfg.ConnectTimeout)
	defer cancel()

	if err := c.Ping(pingCtx); err != nil {
		return err
	}

	return nil
}

func (c *Client) AfterStartup(_ context.Context, report lifecycle.Report) {
	log := c.log.With(
		slog.String("host", c.cfg.Host),
		slog.Uint64("port", uint64(c.cfg.Port)),
		slog.Int("database", c.cfg.Database),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("redis client startup failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("redis client started")
}

func (c *Client) Shutdown(ctx context.Context) error {
	done := make(chan error, 1)

	go func() {
		done <- c.client.Close()
	}()

	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("close redis client: %w", err)
		}

		return nil
	case <-ctx.Done():
		return fmt.Errorf("close redis client: %w", ctx.Err())
	}
}

func (c *Client) AfterShutdown(_ context.Context, report lifecycle.Report) {
	log := c.log.With(
		slog.String("host", c.cfg.Host),
		slog.Int("database", c.cfg.Database),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("redis client shutdown failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("redis client stopped")
}
