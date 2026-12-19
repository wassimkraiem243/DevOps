package main

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	requestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total", Help: "Total HTTP requests."},
		[]string{"method", "path", "status"})
	requestSeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "http_request_duration_seconds", Help: "Request latency."},
		[]string{"method", "path"})
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		path := r.Pattern // e.g. "GET /tasks/{id}", keeps metric labels few
		if path == "" {
			path = "unmatched"
		}
		elapsed := time.Since(start)
		requestsTotal.WithLabelValues(r.Method, path, strconv.Itoa(rec.status)).Inc()
		requestSeconds.WithLabelValues(r.Method, path).Observe(elapsed.Seconds())

		level := slog.LevelInfo
		if rec.status >= 400 {
			level = slog.LevelError
		}
		slog.Log(r.Context(), level, "request", "method", r.Method,
			"path", r.URL.Path, "status", rec.status, "duration_ms", elapsed.Milliseconds())
	})
}
