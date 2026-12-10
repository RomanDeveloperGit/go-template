package postgres

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Client struct {
	pool *pgxpool.Pool
	log  *slog.Logger
	cfg  Config
}

func New(cfg Config, log *slog.Logger) (*Client, error) {
	poolCfg, err := cfg.PoolConfig()
	if err != nil {
		return nil, fmt.Errorf("new postgres client: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), poolCfg)
	if err != nil {
		return nil, fmt.Errorf("new postgres client: %w", err)
	}

	return &Client{
		pool: pool,
		log:  log,
		cfg:  cfg,
	}, nil
}

func (c *Client) Ping(ctx context.Context) error {
	if err := c.pool.Ping(ctx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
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
		log.Error("postgres client startup failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("postgres client started")
}

func (c *Client) Shutdown(ctx context.Context) error {
	done := make(chan struct{})

	go func() {
		c.pool.Close()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("close postgres pool: %w", ctx.Err())
	}
}

func (c *Client) AfterShutdown(_ context.Context, report lifecycle.Report) {
	log := c.log.With(
		slog.String("host", c.cfg.Host),
		slog.String("database", c.cfg.Database),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("postgres client shutdown failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("postgres client stopped")
}
