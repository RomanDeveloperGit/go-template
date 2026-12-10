package httpserver

import (
	"log/slog"
	"net/http"

	"go-template/internal/metrics"
	"go-template/internal/transport/httpserver/handler/probe"
	"go-template/internal/transport/httpserver/handler/test"
	"go-template/internal/transport/httpserver/middleware"
)

type Handlers struct {
	Probe *probe.Handler
	Test  *test.Handler
}

func newRouter(log *slog.Logger, collector *metrics.Metrics, handlers Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/v1/test", handlers.Test.GetV1)
	mux.HandleFunc("GET /api/v2/test", handlers.Test.GetV2)
	mux.HandleFunc("GET /api/v3/test", handlers.Test.GetV3)

	// Порядок снаружи внутрь: Recovery → TraceID → AccessLog → Metrics → mux.
	// Recovery снаружи всех ловит панику и заводит responseWriter, TraceID снаружи AccessLog даёт id обоим логам
	app := middleware.Chain(mux,
		middleware.Recovery(log),
		middleware.TraceID(log),
		middleware.AccessLog(log),
		middleware.Metrics(collector),
	)

	// Пробы отдаются мимо цепочки: опросы инфраструктуры не засоряют access-log
	// и не попадают в собственные метрики, искажая картину трафика.
	// /metrics живёт на отдельном порту сервера метрик (internal/transport/metrics)
	root := http.NewServeMux()

	root.HandleFunc("GET /health", handlers.Probe.Health)
	root.HandleFunc("GET /ready", handlers.Probe.Ready)

	root.Handle("/", app)

	return root
}
