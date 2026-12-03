package main

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	version   = "dev"
	commit    = "none"
	buildDate = "unknown"

	httpRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "demo_app_http_requests_total",
		Help: "Total number of HTTP requests.",
	}, []string{"code", "method", "path"})

	httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "demo_app_http_request_duration_seconds",
		Help:    "HTTP request duration in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"path"})
)

type app struct {
	env      string
	failRate float64
	started  time.Time
}

func newApp() *app {
	rate, err := strconv.ParseFloat(getenv("FAIL_RATE", "0"), 64)
	if err != nil || rate < 0 || rate > 1 {
		rate = 0
	}
	return &app{
		env:      getenv("APP_ENV", "dev"),
		failRate: rate,
		started:  time.Now(),
	}
}

func (a *app) handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", a.health)
	mux.HandleFunc("/readyz", a.health)
	mux.HandleFunc("/version", a.versionInfo)
	mux.HandleFunc("/", a.index)
	return a.instrument(mux)
}

func (a *app) index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if a.failRate > 0 && rand.Float64() < a.failRate {
		http.Error(w, "simulated failure", http.StatusInternalServerError)
		return
	}

	// Simulate a small amount of work so latency metrics are meaningful.
	time.Sleep(time.Duration(5+rand.Intn(40)) * time.Millisecond)

	writeJSON(w, http.StatusOK, map[string]any{
		"message":     "hello from the GitOps demo app",
		"version":     version,
		"commit":      commit,
		"buildDate":   buildDate,
		"environment": a.env,
		"pod":         os.Getenv("POD_NAME"),
		"node":        os.Getenv("NODE_NAME"),
		"uptime":      time.Since(a.started).Round(time.Second).String(),
		"failRate":    a.failRate,
	})
}

func (a *app) versionInfo(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"version":     version,
		"commit":      commit,
		"buildDate":   buildDate,
		"environment": a.env,
	})
}

func (a *app) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n"))
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (a *app) instrument(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		httpRequests.WithLabelValues(strconv.Itoa(rec.status), r.Method, r.URL.Path).Inc()
		httpDuration.WithLabelValues(r.URL.Path).Observe(time.Since(start).Seconds())
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	port := getenv("PORT", "8080")
	a := newApp()

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           a.handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("demo-app %s (%s) listening on :%s env=%s failRate=%.2f", version, commit, port, a.env, a.failRate)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
	log.Println("stopped")
}
