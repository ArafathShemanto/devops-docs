// Package metrics counts what the API does, for Prometheus.
//
// Prometheus asks GET /metrics every few seconds and keeps the numbers over
// time. Counters only go up (requests, orders, payments); a histogram counts
// how many requests took up to 5 ms, 10 ms, ... 10 s. promauto registers
// each metric in the default registry, which already has the go_* and
// process_* metrics (memory, goroutines, CPU).
package metrics

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "HTTP requests answered, by method, route and status.",
	}, []string{"method", "route", "status"})

	duration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "How long HTTP requests took, by method and route.",
		Buckets: prometheus.DefBuckets, // 5 ms ... 10 s
	}, []string{"method", "route"})

	// OrdersCreated goes up once per new order (not for a repeated checkout).
	OrdersCreated = promauto.NewCounter(prometheus.CounterOpts{
		Name: "shop_orders_created_total",
		Help: "Orders placed.",
	})

	// Payments counts the gateway's payment messages (IPN) by result.
	Payments = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "shop_payments_total",
		Help: "Payment messages from the gateway, by result.",
	}, []string{"result"})
)

// Middleware counts every request and how long it took. It must wrap the
// router directly: the router writes the matched pattern into r.Pattern
// (for example "GET /api/v1/products/{slug}"), and a middleware further out
// holds a copy of the request made before that (RequestID's WithContext).
//
// The route label is the pattern, never the path: /api/v1/products/nokia-105
// and /api/v1/products/lego-classic-box are one route. One label value per
// path would make a new series for every slug, id and typo, and fill
// Prometheus's memory.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		route := r.Pattern
		if route == "" {
			route = "unmatched" // 404s from the router: any path at all
		}
		if _, path, ok := strings.Cut(route, " "); ok {
			route = path // "GET /x" -> "/x": the method has its own label
		}
		requests.WithLabelValues(r.Method, route, strconv.Itoa(rec.status)).Inc()
		duration.WithLabelValues(r.Method, route).Observe(time.Since(start).Seconds())
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

// NewServer makes the metrics server: only GET /metrics, on its own address
// (METRICS_ADDR). The shop's port is open to customers; this one stays
// inside, for Prometheus.
func NewServer(addr string) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.Handler())
	return &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
}
