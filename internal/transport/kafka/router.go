package kafka

import (
	"context"
	"errors"
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"
)

var (
	ErrNoHandlers   = errors.New("no kafka handlers")
	ErrEmptyTopic   = errors.New("empty kafka topic")
	ErrNilHandler   = errors.New("nil kafka handler")
	ErrUnknownTopic = errors.New("unknown kafka topic")
)

type Handler func(ctx context.Context, record *kgo.Record) error

type Router struct {
	handlers map[string]Handler
}

func NewRouter(handlers map[string]Handler) (*Router, error) {
	if len(handlers) == 0 {
		return nil, ErrNoHandlers
	}

	routes := make(map[string]Handler, len(handlers))

	for topic, handler := range handlers {
		if topic == "" {
			return nil, ErrEmptyTopic
		}

		if handler == nil {
			return nil, fmt.Errorf("topic %q: %w", topic, ErrNilHandler)
		}

		routes[topic] = handler
	}

	return &Router{handlers: routes}, nil
}

func (r *Router) Handle(ctx context.Context, record *kgo.Record) error {
	handler, ok := r.handlers[record.Topic]
	if !ok {
		return fmt.Errorf("handle kafka record: topic %q: %w", record.Topic, ErrUnknownTopic)
	}

	if err := handler(ctx, record); err != nil {
		return fmt.Errorf("handle kafka record: topic %q: %w", record.Topic, err)
	}

	return nil
}
