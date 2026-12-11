package kafka

import (
	"fmt"
	"log/slog"

	"go-template/internal/infra/kafka/consumer"
)

func NewConsumer(
	cfg consumer.Config,
	log *slog.Logger,
	handlers map[string]Handler,
) (*consumer.Consumer, error) {
	router, err := NewRouter(handlers)
	if err != nil {
		return nil, fmt.Errorf("new kafka router: %w", err)
	}

	c, err := consumer.New(cfg, log, router)
	if err != nil {
		return nil, fmt.Errorf("create kafka consumer: %w", err)
	}

	return c, nil
}
