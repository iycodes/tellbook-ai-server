package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"booking/go-ai-server/internal/ai"
	"booking/go-ai-server/internal/config"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func New(cfg config.Config, logger *slog.Logger, aiHandler *ai.Handler) *http.Server {
	router := chi.NewRouter()
	writeTimeout := cfg.WriteTimeout
	if cfg.LLMRouteTimeout > 0 && cfg.LLMRouteTimeout >= writeTimeout {
		writeTimeout = cfg.LLMRouteTimeout + (5 * time.Second)
	}

	router.Use(chimiddleware.RequestID)
	router.Use(chimiddleware.RealIP)
	router.Use(chimiddleware.Recoverer)
	router.Use(routeTimeoutMiddleware(cfg))
	router.Use(corsMiddleware(cfg.CORSOrigins))
	router.Use(requestLoggingMiddleware(logger))

	router.Route("/v1", func(r chi.Router) {
		r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, map[string]any{
				"status": "ok",
				"time":   time.Now().UTC(),
			})
		})

		if aiHandler != nil {
			aiHandler.Routes(r)
		}
	})

	return &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadTimeout:       cfg.ReadTimeout,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		BaseContext: func(net.Listener) context.Context {
			return context.Background()
		},
	}
}

func requestLoggingMiddleware(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			startedAt := time.Now()

			next.ServeHTTP(ww, r)

			logger.Info(
				"http request",
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"bytes", ww.BytesWritten(),
				"duration", time.Since(startedAt),
				"request_id", chimiddleware.GetReqID(r.Context()),
			)
		})
	}
}

func routeTimeoutMiddleware(cfg config.Config) func(http.Handler) http.Handler {
	defaultTimeout := chimiddleware.Timeout(cfg.WriteTimeout)
	llmRouteTimeout := cfg.LLMRouteTimeout
	if llmRouteTimeout <= 0 {
		llmRouteTimeout = 120 * time.Second
	}
	llmTimeout := chimiddleware.Timeout(llmRouteTimeout)

	return func(next http.Handler) http.Handler {
		defaultHandler := defaultTimeout(next)
		llmHandler := llmTimeout(next)

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/v1/healthz" {
				llmHandler.ServeHTTP(w, r)
				return
			}
			defaultHandler.ServeHTTP(w, r)
		})
	}
}

func corsMiddleware(allowedOrigins []string) func(http.Handler) http.Handler {
	allowAll := len(allowedOrigins) == 0 || (len(allowedOrigins) == 1 && allowedOrigins[0] == "*")

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := strings.TrimSpace(r.Header.Get("Origin"))
			if origin != "" && (allowAll || slices.Contains(allowedOrigins, origin)) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Vary", "Origin")
			}

			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Requested-With")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
