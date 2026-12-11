package mongo

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"
	gomongo "go.mongodb.org/mongo-driver/v2/mongo"
)

type Client struct {
	client *gomongo.Client
	log    *slog.Logger
	cfg    Config
}

func New(cfg Config, log *slog.Logger) (*Client, error) {
	client, err := gomongo.Connect(cfg.ClientOptions())
	if err != nil {
		return nil, fmt.Errorf("new mongo client: %w", err)
	}

	return &Client{
		client: client,
		log:    log,
		cfg:    cfg,
	}, nil
}

func (c *Client) Ping(ctx context.Context) error {
	if err := c.client.Ping(ctx, nil); err != nil {
		return fmt.Errorf("ping mongo: %w", err)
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
		slog.String("database", c.cfg.Database),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("mongo client startup failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("mongo client started")
}

func (c *Client) Shutdown(ctx context.Context) error {
	done := make(chan error, 1)

	go func() {
		done <- c.client.Disconnect(ctx)
	}()

	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("close mongo client: %w", err)
		}

		return nil
	case <-ctx.Done():
		return fmt.Errorf("close mongo client: %w", ctx.Err())
	}
}

func (c *Client) AfterShutdown(_ context.Context, report lifecycle.Report) {
	log := c.log.With(
		slog.String("host", c.cfg.Host),
		slog.String("database", c.cfg.Database),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("mongo client shutdown failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("mongo client stopped")
}
