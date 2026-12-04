// PayTrack API: a tiny internal payments API for the assessment.
//
// Endpoints
//
//	GET /healthz                 -> 200 "ok" (used by Kubernetes probes)
//	GET /api/payments            -> list of sample payments
//	GET /api/payments/{id}       -> one payment, or 404
//
// Failure switch (to reproduce the Part D incident)
//
//	FAILURE_RATE=0..100  percent of /api requests that return HTTP 500.
//	/healthz is NOT affected, so pods stay "Running" and "Ready" while users get 5xx.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

type payment struct {
	ID       string  `json:"id"`
	Merchant string  `json:"merchant"`
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	Status   string  `json:"status"`
}

var payments = []payment{
	{ID: "pay_001", Merchant: "Toko Maju", Amount: 150000, Currency: "IDR", Status: "settled"},
	{ID: "pay_002", Merchant: "Kopi Senja", Amount: 45000, Currency: "IDR", Status: "pending"},
	{ID: "pay_003", Merchant: "Batik Nusantara", Amount: 820000, Currency: "IDR", Status: "failed"},
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	port := env("PORT", "8080")
	version := env("APP_VERSION", "dev")
	failureRate, err := strconv.Atoi(env("FAILURE_RATE", "0"))
	if err != nil || failureRate < 0 || failureRate > 100 {
		log.Error("FAILURE_RATE must be an integer 0-100", "value", os.Getenv("FAILURE_RATE"))
		os.Exit(1)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte("ok"))
	})

	// failing wraps an /api handler with the failure switch.
	failing := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if rand.IntN(100) < failureRate {
				log.Error("simulated failure", "path", r.URL.Path, "version", version)
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
				return
			}
			next(w, r)
		}
	}

	mux.HandleFunc("GET /api/payments", failing(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"version": version, "payments": payments})
	}))

	mux.HandleFunc("GET /api/payments/{id}", failing(func(w http.ResponseWriter, r *http.Request) {
		for _, p := range payments {
			if p.ID == r.PathValue("id") {
				writeJSON(w, http.StatusOK, p)
				return
			}
		}
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "payment not found"})
	}))

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           accessLog(log, mux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Graceful shutdown: on SIGTERM (sent by Kubernetes before killing the pod),
	// stop accepting new connections and let in-flight requests finish.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	go func() {
		log.Info("starting", "port", port, "version", version, "failure_rate", failureRate)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("shutdown error", "err", err)
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}

// statusRecorder remembers the status code so it can be logged.
type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// accessLog writes one JSON log line per request (skips /healthz to keep logs readable).
func accessLog(log *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		if r.URL.Path != "/healthz" {
			log.Info("request", "method", r.Method, "path", r.URL.Path,
				"status", rec.status, "duration_ms", time.Since(start).Milliseconds())
		}
	})
}
