package producer

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"
	"github.com/twmb/franz-go/pkg/kgo"
)

type Client struct {
	client *kgo.Client
	log    *slog.Logger
	cfg    Config
}

func New(cfg Config, log *slog.Logger) (*Client, error) {
	client, err := kgo.NewClient(cfg.ClientOptions()...)
	if err != nil {
		return nil, fmt.Errorf("new kafka client: %w", err)
	}

	return &Client{
		client: client,
		log:    log,
		cfg:    cfg,
	}, nil
}

func (c *Client) Ping(ctx context.Context) error {
	if err := c.client.Ping(ctx); err != nil {
		return fmt.Errorf("ping kafka: %w", err)
	}

	return nil
}

func (c *Client) Startup(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, c.cfg.DialTimeout)
	defer cancel()

	if err := c.Ping(pingCtx); err != nil {
		return err
	}

	return nil
}

func (c *Client) Produce(ctx context.Context, key, value []byte) error {
	record := &kgo.Record{
		Topic: c.cfg.Topic,
		Key:   key,
		Value: value,
	}

	if err := c.client.ProduceSync(ctx, record).FirstErr(); err != nil {
		return fmt.Errorf("produce kafka record: %w", err)
	}

	return nil
}

func (c *Client) AfterStartup(_ context.Context, report lifecycle.Report) {
	log := c.log.With(
		slog.Any("brokers", c.cfg.Brokers),
		slog.String("topic", c.cfg.Topic),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("kafka producer client startup failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("kafka producer client started")
}

func (c *Client) Shutdown(ctx context.Context) error {
	done := make(chan error, 1)

	go func() {
		// Flush отправляет буфер продюсера, Close после него не ждёт отправки
		// оставшихся записей и молча теряет их
		defer c.client.Close()

		if err := c.client.Flush(ctx); err != nil {
			done <- fmt.Errorf("flush kafka client: %w", err)

			return
		}

		done <- nil
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return fmt.Errorf("close kafka client: %w", ctx.Err())
	}
}

func (c *Client) AfterShutdown(_ context.Context, report lifecycle.Report) {
	log := c.log.With(
		slog.Any("brokers", c.cfg.Brokers),
		slog.String("topic", c.cfg.Topic),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("kafka producer client shutdown failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("kafka producer client stopped")
}
