package simulation

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// metrics is what the simulator sees from the client side. Compare it with the
// shortener's own metrics: a gap between them points at the network or at
// requests that never reached the shortener.
type metrics struct {
	requests *prometheus.CounterVec
	duration *prometheus.HistogramVec
}

func newMetrics(reg prometheus.Registerer, store *Store, codes *codeRing) *metrics {
	m := &metrics{
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "simulator_requests_total",
			Help: "Requests sent to the shortener, by type and response status (error: no response).",
		}, []string{"type", "status"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "simulator_request_duration_seconds",
			Help:    "Time until the shortener answered, as seen by the simulator.",
			Buckets: prometheus.DefBuckets, // 5ms to 10s
		}, []string{"type"}),
	}

	reg.MustRegister(
		m.requests,
		m.duration,
		// Read on every scrape, so they always show the current value
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "simulator_target_requests_per_second",
			Help: "Configured request rate, 0 while disabled.",
		}, func() float64 {
			cfg := store.Get()
			if !active(cfg) {
				return 0
			}
			return float64(cfg.RequestsPerSecond)
		}),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "simulator_known_codes",
			Help: "Short codes kept for redirect requests.",
		}, func() float64 {
			return float64(codes.Len())
		}),
	)
	return m
}

func (m *metrics) observe(kind RequestType, status int, err error, took time.Duration) {
	label := strconv.Itoa(status)
	if err != nil {
		label = "error"
	}
	m.requests.WithLabelValues(string(kind), label).Inc()
	m.duration.WithLabelValues(string(kind)).Observe(took.Seconds())
}
