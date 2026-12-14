package probe

import (
	"context"
	"errors"
	"sync/atomic"
)

var ErrShuttingDown = errors.New("shutting down")

// Pinger — проверяемая зависимость read-пробы; её реализует любой клиент
type Pinger interface {
	Ping(ctx context.Context) error
}

type Service struct {
	pingers []Pinger

	shuttingDown atomic.Bool
}

func New(pingers ...Pinger) *Service {
	return &Service{pingers: pingers}
}

func (s *Service) MarkShuttingDown() {
	s.shuttingDown.Store(true)
}

func (s *Service) Ready(ctx context.Context) error {
	if s.shuttingDown.Load() {
		return ErrShuttingDown
	}

	var errs []error

	for _, p := range s.pingers {
		if p == nil {
			continue
		}

		if err := p.Ping(ctx); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
