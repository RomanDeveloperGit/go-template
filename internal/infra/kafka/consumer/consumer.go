package consumer

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"
	"github.com/twmb/franz-go/pkg/kgo"
)

// Handler обрабатывает одну запись топика; ошибка оставляет offset некоммитнутым,
// чтобы запись пришла повторно после ребаланса или рестарта
type Handler interface {
	Handle(ctx context.Context, record *kgo.Record) error
}

type Consumer struct {
	client  *kgo.Client
	handler Handler
	log     *slog.Logger
	cfg     Config

	done chan struct{}
}

func New(cfg Config, log *slog.Logger, handler Handler) (*Consumer, error) {
	client, err := kgo.NewClient(cfg.ClientOptions()...)
	if err != nil {
		return nil, fmt.Errorf("new kafka consumer: %w", err)
	}

	return &Consumer{
		client:  client,
		handler: handler,
		log:     log,
		cfg:     cfg,
	}, nil
}

func (c *Consumer) Startup(ctx context.Context) error {
	c.done = make(chan struct{})

	go c.consume(ctx)

	return nil
}

func (c *Consumer) AfterStartup(_ context.Context, report lifecycle.Report) {
	log := c.log.With(
		slog.Any("brokers", c.cfg.Brokers),
		slog.String("group", c.cfg.Group),
		slog.Any("topics", c.cfg.Topics),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("kafka consumer client startup failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("kafka consumer client started")
}

// Shutdown закрывает клиент: текущий PollRecords возвращается, пачка
// дообрабатывается и коммитится, после чего цикл consume завершается
func (c *Consumer) Shutdown(ctx context.Context) error {
	// Close блокируется на закрытии соединений и может не успеть до конца
	// общего таймаута, поэтому не держим его в основном потоке ожидания
	go c.client.Close()

	select {
	case <-c.done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("stop kafka consumer: %w", ctx.Err())
	}
}

func (c *Consumer) AfterShutdown(_ context.Context, report lifecycle.Report) {
	log := c.log.With(
		slog.Any("brokers", c.cfg.Brokers),
		slog.String("group", c.cfg.Group),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("kafka consumer client shutdown failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("kafka consumer client stopped")
}

func (c *Consumer) consume(ctx context.Context) {
	defer close(c.done)

	for {
		fetches := c.client.PollRecords(ctx, c.cfg.MaxPollRecords)

		// Закрытый клиент прерывает поллинг — это штатное завершение работы
		if fetches.IsClientClosed() {
			return
		}

		fetches.EachError(func(topic string, partition int32, err error) {
			c.log.Error("kafka consumer client fetch failed",
				slog.String("topic", topic),
				slog.Int("partition", int(partition)),
				slog.Any("error", err),
			)
		})

		c.handle(ctx, fetches.Records())
	}
}

func (c *Consumer) handle(ctx context.Context, records []*kgo.Record) {
	// Коммитим только непрерывный префикс успешно обработанных записей:
	// иначе offset перескочит через упавшую запись и она потеряется
	processed := make([]*kgo.Record, 0, len(records))

	for _, record := range records {
		if err := c.handler.Handle(ctx, record); err != nil {
			c.log.Error("kafka consumer client record handling failed",
				slog.String("topic", record.Topic),
				slog.Int("partition", int(record.Partition)),
				slog.Int64("offset", record.Offset),
				slog.Any("error", err),
			)

			break
		}

		processed = append(processed, record)
	}

	if len(processed) == 0 {
		return
	}

	// Отмена родительского контекста не должна отменять запись уже обработанных offsets
	if err := c.client.CommitRecords(context.WithoutCancel(ctx), processed...); err != nil {
		c.log.Error("kafka consumer client commit failed", slog.Any("error", err))
	}
}
