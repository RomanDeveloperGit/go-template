package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"

	"go-template/internal/metrics"
)

type Server struct {
	srv *http.Server
	log *slog.Logger
	cfg Config
}

func New(
	cfg Config,
	log *slog.Logger,
	collector *metrics.Metrics,
	handlers Handlers,
) (*Server, error) {
	return &Server{
		srv: &http.Server{
			Addr:              cfg.Addr(),
			Handler:           newRouter(log, collector, handlers),
			ReadHeaderTimeout: cfg.ReadHeaderTimeout,
			ReadTimeout:       cfg.ReadTimeout,
			WriteTimeout:      cfg.WriteTimeout,
			IdleTimeout:       cfg.IdleTimeout,
		},
		log: log,
		cfg: cfg,
	}, nil
}

func (s *Server) Startup(ctx context.Context) error {
	var lc net.ListenConfig

	ln, err := lc.Listen(ctx, "tcp", s.srv.Addr)
	if err != nil {
		return fmt.Errorf("listen tcp %q: %w", s.srv.Addr, err)
	}

	go func() {
		if err := s.srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.log.Error("http server failed", slog.Any("error", err))
		}
	}()

	return nil
}

func (s *Server) AfterStartup(_ context.Context, report lifecycle.Report) {
	log := s.log.With(
		slog.String("addr", s.srv.Addr),
		slog.String("protocol", s.cfg.Protocol),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("http server startup failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("http server started")
}

func (s *Server) Shutdown(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.GracefulShutdownTimeout)
	defer cancel()

	if err := s.srv.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}

	return nil
}

func (s *Server) AfterShutdown(_ context.Context, report lifecycle.Report) {
	log := s.log.With(
		slog.String("addr", s.cfg.Addr()),
		slog.Duration("duration", report.Duration),
	)

	if !report.OK() {
		log.Error("http server shutdown failed",
			slog.Any("error", report.Err),
		)

		return
	}

	log.Info("http server stopped")
}
