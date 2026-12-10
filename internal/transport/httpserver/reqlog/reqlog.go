package reqlog

import (
	"log/slog"
	"net/http"

	"go-template/internal/transport/httpserver/traceid"
)

// WithTrace оборачивает логгер, добавляя trace_id из контекста запроса;
// id кладёт middleware TraceID, без него атрибут остаётся пустым
func WithTrace(log *slog.Logger, r *http.Request) *slog.Logger {
	return log.With(
		slog.String("trace_id", traceid.FromContext(r.Context())),
	)
}
