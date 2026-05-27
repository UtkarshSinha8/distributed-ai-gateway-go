package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	HttpRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint"},
	)

	HttpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request latency",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	QueueJobsProcessed = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "queue_jobs_processed_total",
			Help: "Total processed queue jobs",
		},
	)

	RateLimitedRequests = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "rate_limited_requests_total",
			Help: "Total rate limited requests",
		},
	)
)

func RegisterMetrics() {
	prometheus.MustRegister(HttpRequests)
	prometheus.MustRegister(HttpRequestDuration)
	prometheus.MustRegister(QueueJobsProcessed)
	prometheus.MustRegister(RateLimitedRequests)
}
