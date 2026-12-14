package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/RomanDeveloperGit/go-lifecycle/pkg/lifecycle"

	"go-template/internal/config"
	"go-template/internal/logger"
	"go-template/internal/metrics"
	probeService "go-template/internal/service/probe"
	"go-template/internal/transport/httpserver"
	probeHandler "go-template/internal/transport/httpserver/handler/probe"
	testHandler "go-template/internal/transport/httpserver/handler/test"
	metricsServer "go-template/internal/transport/metrics"
)

// Run собирает приложение, запускает компоненты и ждёт сигнала завершения,
// после чего корректно останавливает их.
func Run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log, err := logger.New(os.Stdout, cfg.LogLevel, cfg.ServiceName, cfg.ServiceVersion)
	if err != nil {
		return fmt.Errorf("setup logger: %w", err)
	}

	collector := metrics.New(cfg.ServiceName, cfg.ServiceVersion)

	probeSvc := probeService.New()

	probeH := probeHandler.New(probeSvc, log)
	testH := testHandler.New()

	handlers := httpserver.Handlers{
		Probe: probeH,
		Test:  testH,
	}

	httpServer, err := httpserver.New(
		cfg.HTTPServer,
		log,
		collector,
		handlers,
	)
	if err != nil {
		return fmt.Errorf("create http server: %w", err)
	}

	metricsSrv, err := metricsServer.New(
		cfg.MetricsServer,
		log,
		collector,
	)
	if err != nil {
		return fmt.Errorf("create metrics server: %w", err)
	}

	l := lifecycle.New()

	if err := l.AddComponent("http server", httpServer); err != nil {
		return fmt.Errorf("add http server: %w", err)
	}

	if err := l.AddComponent("metrics server", metricsSrv); err != nil {
		return fmt.Errorf("add metrics server: %w", err)
	}

	if _, err := l.Startup(context.Background()); err != nil {
		return fmt.Errorf("start app: %w", err)
	}

	log.Info("app started",
		slog.String("env", cfg.Env),
	)

	<-ctx.Done()

	log.Info("shutting down app")

	probeSvc.MarkShuttingDown()

	// Второй Ctrl+C завершит процесс сразу: stop снимает подписку на сигналы
	stop()

	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		cfg.GracefulShutdownTimeout,
	)
	defer cancelShutdown()

	if _, err := l.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("stop app: %w", err)
	}

	log.Info("app stopped")

	return nil
}
