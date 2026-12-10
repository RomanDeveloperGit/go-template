package metrics

import (
	"net/http"

	"go-template/internal/metrics"
)

func newRouter(collector *metrics.Metrics) http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /metrics", collector.Handler())

	return mux
}
