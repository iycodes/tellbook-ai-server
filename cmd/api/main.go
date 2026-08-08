package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"booking/go-ai-server/internal/ai"
	"booking/go-ai-server/internal/config"
	"booking/go-ai-server/internal/llm"
	"booking/go-ai-server/internal/server"
)

func main() {
	if err := config.LoadDotEnv(); err != nil && !errors.Is(err, config.ErrNoEnvFileFound) && !errors.Is(err, os.ErrNotExist) {
		slog.Error("load .env", "error", err)
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	logger := config.NewLogger(cfg.AppEnv)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	services := make(map[string]*ai.Service, 2)
	if cfg.NeedsSelfHosted() {
		services[config.AIProviderSelfHosted] = ai.NewService(llm.NewClient(cfg))
	}
	if cfg.NeedsHosted() {
		services[config.AIProviderHosted] = ai.NewService(llm.NewOpenAIClient(cfg))
	}
	aiHandler := ai.NewHandler(
		services[cfg.DefaultAIProvider],
		services[cfg.AgreementAIProvider],
		services[cfg.InboxAIProvider],
		cfg.MaxRequestBodyBytes,
	)
	httpServer := server.New(cfg, logger, aiHandler)

	serverErrCh := make(chan error, 1)
	go func() {
		logger.Info(
			"starting ai server",
			"addr", cfg.HTTPAddr,
			"default_ai_provider", cfg.DefaultAIProvider,
			"agreement_ai_provider", cfg.AgreementAIProvider,
			"inbox_ai_provider", cfg.InboxAIProvider,
			"self_hosted_model", cfg.LLMModel,
			"hosted_ai_provider", cfg.HostedAIProvider,
			"openai_model", cfg.OpenAIModel,
		)
		serverErrCh <- httpServer.ListenAndServe()
	}()

	select {
	case err := <-serverErrCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeoutCause(
		context.Background(),
		cfg.ShutdownTimeout,
		errors.New("http shutdown exceeded configured timeout"),
	)
	defer cancel()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("shutdown server", "error", err)
		os.Exit(1)
	}

	logger.Info("server stopped cleanly")
}
