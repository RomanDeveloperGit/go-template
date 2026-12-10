package probe

import (
	"context"
	"errors"
)

// Pinger — проверяемая зависимость read-пробы; её реализует любой клиент
type Pinger interface {
	Ping(ctx context.Context) error
}

type Service struct {
	pingers []Pinger
}

func New(pingers ...Pinger) *Service {
	return &Service{pingers: pingers}
}

func (s *Service) Ready(ctx context.Context) error {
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
