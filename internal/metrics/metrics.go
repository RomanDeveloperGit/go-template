package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// durationBuckets покрывают диапазон от быстрых JSON-ответов до медленных внешних вызовов:
// дефолтные бакеты client_golang слишком грубые для SLO на доли секунды
var durationBuckets = []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10}

// Metrics собирает HTTP-метрики сервиса в собственный registry:
// глобальный prometheus.DefaultRegisterer не трогаем, чтобы набор метрик был явным
type Metrics struct {
	registry *prometheus.Registry

	requestsTotal    *prometheus.CounterVec
	requestDuration  *prometheus.HistogramVec
	requestsInFlight prometheus.Gauge

	dependencyUp       *prometheus.GaugeVec
	dependencyDuration *prometheus.HistogramVec
}

// New регистрирует HTTP-метрики, метрики зависимостей и go_*/process_* коллекторы.
// env и service здесь не выставляются: их добавляет scrape_configs Prometheus
func New(serviceName, serviceVersion string) *Metrics {
	m := &Metrics{
		registry: prometheus.NewRegistry(),
		requestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		}, []string{"method", "path", "status"}),
		requestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: durationBuckets,
		}, []string{"method", "path", "status"}),
		// Паттерн роута известен только после матчинга в mux, поэтому in-flight
		// считается суммарно: сумма по конкуренции точнее, чем подпись "unmatched"
		requestsInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Current number of HTTP requests being served",
		}),
		dependencyUp: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "dependency_up",
			Help: "Dependency availability: 1 when the last check succeeded, 0 otherwise",
		}, []string{"name"}),
		dependencyDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "dependency_request_duration_seconds",
			Help:    "Dependency call duration in seconds",
			Buckets: durationBuckets,
		}, []string{"name"}),
	}

	buildInfo := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "app_build_info",
		Help: "Build information of the service",
	}, []string{"version"})

	m.registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.requestsTotal,
		m.requestDuration,
		m.requestsInFlight,
		m.dependencyUp,
		m.dependencyDuration,
		buildInfo,
	)

	buildInfo.WithLabelValues(serviceVersion).Set(1)

	return m
}

// Handler отдаёт метрики в текстовом формате Prometheus
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{})
}

func (m *Metrics) IncInFlight() {
	m.requestsInFlight.Inc()
}

func (m *Metrics) DecInFlight() {
	m.requestsInFlight.Dec()
}

// ObserveRequest пишет счётчик и гистограмму длительности одним вызовом,
// чтобы method/path/status вычислялись в middleware один раз
func (m *Metrics) ObserveRequest(method, path string, status int, duration time.Duration) {
	statusLabel := strconv.Itoa(status)

	m.requestsTotal.WithLabelValues(method, path, statusLabel).Inc()
	m.requestDuration.WithLabelValues(method, path, statusLabel).Observe(duration.Seconds())
}

// SetDependencyUp помечает доступность внешней зависимости (БД, кэш, чужой API)
func (m *Metrics) SetDependencyUp(name string, up bool) {
	value := 0.0

	if up {
		value = 1
	}

	m.dependencyUp.WithLabelValues(name).Set(value)
}

// ObserveDependency пишет длительность вызова внешней зависимости
func (m *Metrics) ObserveDependency(name string, duration time.Duration) {
	m.dependencyDuration.WithLabelValues(name).Observe(duration.Seconds())
}
