package middleware

import (
	"net/http"
	"strings"
	"time"

	"go-template/internal/metrics"
)

// Metrics считает запросы, их длительность и число запросов в обработке;
// встаёт внутрь Recovery, чтобы читать статус из общего responseWriter
func Metrics(collector *metrics.Metrics) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			started := time.Now()
			rw := w.(*responseWriter)

			collector.IncInFlight()

			// как в AccessLog: на панике defer видит флаг поднятым и пишет 500
			panicked := true

			defer func() {
				collector.DecInFlight()
				collector.ObserveRequest(
					r.Method,
					routeTemplate(r),
					rw.FinalStatus(panicked),
					time.Since(started),
				)
			}()

			next.ServeHTTP(rw, r)

			panicked = false
		})
	}
}

// routeTemplate берёт шаблон маршрута из mux, а не сырой URL:
// шаблон стабилен и не раздувает кардинальность метрики
func routeTemplate(r *http.Request) string {
	if r.Pattern == "" {
		return "unmatched"
	}

	// Pattern вида "GET /api/v1/users/{id}": для метрики нужен только путь
	_, path, found := strings.Cut(r.Pattern, " ")
	if !found {
		return r.Pattern
	}

	return path
}
