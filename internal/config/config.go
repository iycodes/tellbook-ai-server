package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv                string
	HTTPAddr              string
	CORSOrigins           []string
	DefaultAIProvider     string
	AgreementAIProvider   string
	InboxAIProvider       string
	HostedAIProvider      string
	LLMBaseURL            string
	LLMChatCompletions    string
	LLMModel              string
	LLMAPIKey             string
	LLMTimeout            time.Duration
	LLMRouteTimeout       time.Duration
	LLMTemperature        float64
	LLMTopP               float64
	LLMTopK               int
	LLMMinP               float64
	LLMPresencePenalty    float64
	LLMRepetitionPenalty  float64
	SelfHostedThinking    bool
	OpenAIBaseURL         string
	OpenAIModel           string
	OpenAIAPIKey          string
	OpenAIReasoningEffort string
	OpenAITimeout         time.Duration
	OpenAIMaxOutputTokens int64
	MaxRequestBodyBytes   int64
	ShutdownTimeout       time.Duration
	ReadTimeout           time.Duration
	ReadHeaderTimeout     time.Duration
	WriteTimeout          time.Duration
	IdleTimeout           time.Duration
}

const (
	AIProviderSelfHosted = "self_hosted"
	AIProviderHosted     = "hosted"
	HostedProviderOpenAI = "openai"
)

func Load() (Config, error) {
	cfg := Config{
		AppEnv:                getEnv("APP_ENV", "development"),
		HTTPAddr:              getEnv("HTTP_ADDR", ":8090"),
		CORSOrigins:           splitCSV(getEnv("CORS_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		DefaultAIProvider:     normalizeProvider(getEnv("DEFAULT_AI_PROVIDER", AIProviderSelfHosted)),
		AgreementAIProvider:   normalizeProvider(getEnv("AGREEMENT_AI_PROVIDER", AIProviderHosted)),
		InboxAIProvider:       normalizeProvider(getEnv("INBOX_AI_PROVIDER", AIProviderSelfHosted)),
		HostedAIProvider:      strings.ToLower(strings.TrimSpace(getEnv("HOSTED_AI_PROVIDER", HostedProviderOpenAI))),
		LLMBaseURL:            strings.TrimRight(strings.TrimSpace(os.Getenv("LLM_BASE_URL")), "/"),
		LLMChatCompletions:    getEnv("LLM_CHAT_COMPLETIONS_PATH", "/v1/chat/completions"),
		LLMModel:              getEnv("LLM_MODEL", "local-model"),
		LLMAPIKey:             strings.TrimSpace(os.Getenv("LLM_API_KEY")),
		LLMTimeout:            getEnvDuration("LLM_TIMEOUT", 45*time.Second),
		LLMRouteTimeout:       getEnvDuration("LLM_ROUTE_TIMEOUT", 120*time.Second),
		LLMTemperature:        getEnvFloat("LLM_TEMPERATURE", 0.2),
		LLMTopP:               getEnvFloat("TOP_P", 0.9),
		LLMTopK:               getEnvInt("TOP_K", 40),
		LLMMinP:               getEnvFloat("MIN_P", 0.1),
		LLMPresencePenalty:    getEnvFloat("PRESENCE_PENALTY", 0),
		LLMRepetitionPenalty:  getEnvFloat("REPETITION_PENALTY", 1.0),
		SelfHostedThinking:    getEnvBool("SELF_HOSTED_THINKING", true),
		OpenAIBaseURL:         strings.TrimRight(strings.TrimSpace(getEnv("OPENAI_BASE_URL", "https://api.openai.com/v1")), "/"),
		OpenAIModel:           strings.TrimSpace(getEnv("OPENAI_MODEL", "gpt-5.6-luna")),
		OpenAIAPIKey:          strings.TrimSpace(os.Getenv("OPENAI_API_KEY")),
		OpenAIReasoningEffort: strings.ToLower(strings.TrimSpace(getEnv("OPENAI_REASONING_EFFORT", "medium"))),
		OpenAITimeout:         getEnvDuration("OPENAI_TIMEOUT", 120*time.Second),
		OpenAIMaxOutputTokens: getEnvInt64("OPENAI_MAX_OUTPUT_TOKENS", 16000),
		MaxRequestBodyBytes:   getEnvInt64("MAX_REQUEST_BODY_BYTES", 1<<20),
		ShutdownTimeout:       getEnvDuration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
		ReadTimeout:           getEnvDuration("HTTP_READ_TIMEOUT", 15*time.Second),
		ReadHeaderTimeout:     getEnvDuration("HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
		WriteTimeout:          getEnvDuration("HTTP_WRITE_TIMEOUT", 60*time.Second),
		IdleTimeout:           getEnvDuration("HTTP_IDLE_TIMEOUT", 60*time.Second),
	}

	providerSettings := []struct {
		name  string
		value string
	}{
		{name: "DEFAULT_AI_PROVIDER", value: cfg.DefaultAIProvider},
		{name: "AGREEMENT_AI_PROVIDER", value: cfg.AgreementAIProvider},
		{name: "INBOX_AI_PROVIDER", value: cfg.InboxAIProvider},
	}
	for _, setting := range providerSettings {
		if err := validateAIProvider(setting.name, setting.value); err != nil {
			return Config{}, err
		}
	}
	if cfg.HostedAIProvider != HostedProviderOpenAI {
		return Config{}, fmt.Errorf("HOSTED_AI_PROVIDER must be openai")
	}

	if cfg.NeedsSelfHosted() && cfg.LLMBaseURL == "" {
		return Config{}, fmt.Errorf("LLM_BASE_URL is required")
	}
	if cfg.NeedsHosted() {
		if cfg.OpenAIAPIKey == "" {
			return Config{}, fmt.Errorf("OPENAI_API_KEY is required when a task uses hosted AI")
		}
		if cfg.OpenAIModel == "" {
			return Config{}, fmt.Errorf("OPENAI_MODEL is required when a task uses hosted AI")
		}
		if !validReasoningEffort(cfg.OpenAIReasoningEffort) {
			return Config{}, fmt.Errorf("OPENAI_REASONING_EFFORT must be one of none, low, medium, high, xhigh, or max")
		}
		if cfg.OpenAIMaxOutputTokens <= 0 {
			return Config{}, fmt.Errorf("OPENAI_MAX_OUTPUT_TOKENS must be greater than zero")
		}
	}
	if !strings.HasPrefix(cfg.LLMChatCompletions, "/") {
		cfg.LLMChatCompletions = "/" + cfg.LLMChatCompletions
	}
	if cfg.LLMTemperature < 0 {
		cfg.LLMTemperature = 0
	}
	if cfg.LLMTopP < 0 {
		cfg.LLMTopP = 0
	}
	if cfg.LLMTopP > 1 {
		cfg.LLMTopP = 1
	}
	if cfg.LLMTopK < 0 {
		cfg.LLMTopK = 0
	}
	if cfg.LLMMinP < 0 {
		cfg.LLMMinP = 0
	}
	if cfg.LLMMinP > 1 {
		cfg.LLMMinP = 1
	}
	if cfg.LLMRepetitionPenalty < 0 {
		cfg.LLMRepetitionPenalty = 0
	}
	if cfg.MaxRequestBodyBytes <= 0 {
		cfg.MaxRequestBodyBytes = 1 << 20
	}
	return cfg, nil
}

func (c Config) NeedsSelfHosted() bool {
	return c.DefaultAIProvider == AIProviderSelfHosted ||
		c.AgreementAIProvider == AIProviderSelfHosted ||
		c.InboxAIProvider == AIProviderSelfHosted
}

func (c Config) NeedsHosted() bool {
	return c.DefaultAIProvider == AIProviderHosted ||
		c.AgreementAIProvider == AIProviderHosted ||
		c.InboxAIProvider == AIProviderHosted
}

func normalizeProvider(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func validateAIProvider(name, value string) error {
	switch value {
	case AIProviderSelfHosted, AIProviderHosted:
		return nil
	default:
		return fmt.Errorf("%s must be one of self_hosted or hosted", name)
	}
}

func validReasoningEffort(value string) bool {
	switch value {
	case "none", "low", "medium", "high", "xhigh", "max":
		return true
	default:
		return false
	}
}

func NewLogger(appEnv string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}

	if strings.EqualFold(appEnv, "development") {
		return slog.New(slog.NewTextHandler(os.Stdout, opts))
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, opts))
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return value
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvFloat(key string, fallback float64) float64 {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	value := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	if value == "" {
		return fallback
	}

	switch value {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func getEnvInt64(key string, fallback int64) int64 {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return fallback
	}

	return parsed
}

func getEnvInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func splitCSV(value string) []string {
	if value == "" {
		return nil
	}

	parts := strings.Split(value, ",")
	filtered := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			filtered = append(filtered, part)
		}
	}

	return filtered
}
