package config

import (
	"strings"
	"testing"
)

func setRequiredAIEnv(t *testing.T) {
	t.Helper()
	t.Setenv("LLM_BASE_URL", "http://127.0.0.1:8081")
	t.Setenv("OPENAI_API_KEY", "test-openai-key")
	t.Setenv("HOSTED_AI_PROVIDER", HostedProviderOpenAI)
}

func TestLoadRoutesAgreementTasksToHostedByDefault(t *testing.T) {
	setRequiredAIEnv(t)
	t.Setenv("DEFAULT_AI_PROVIDER", "")
	t.Setenv("AGREEMENT_AI_PROVIDER", "")
	t.Setenv("INBOX_AI_PROVIDER", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.DefaultAIProvider != AIProviderSelfHosted {
		t.Fatalf("default provider = %q", cfg.DefaultAIProvider)
	}
	if cfg.AgreementAIProvider != AIProviderHosted {
		t.Fatalf("agreement provider = %q", cfg.AgreementAIProvider)
	}
	if cfg.InboxAIProvider != AIProviderSelfHosted {
		t.Fatalf("inbox provider = %q", cfg.InboxAIProvider)
	}
	if !cfg.NeedsSelfHosted() || !cfg.NeedsHosted() {
		t.Fatalf("expected both configured backends to be required")
	}
}

func TestLoadDoesNotRequireOpenAIForAllLocalTasks(t *testing.T) {
	t.Setenv("DEFAULT_AI_PROVIDER", AIProviderSelfHosted)
	t.Setenv("AGREEMENT_AI_PROVIDER", AIProviderSelfHosted)
	t.Setenv("INBOX_AI_PROVIDER", AIProviderSelfHosted)
	t.Setenv("LLM_BASE_URL", "http://127.0.0.1:8081")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("HOSTED_AI_PROVIDER", HostedProviderOpenAI)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.NeedsHosted() {
		t.Fatal("hosted backend should not be required")
	}
}

func TestLoadRejectsUnsupportedTaskProvider(t *testing.T) {
	setRequiredAIEnv(t)
	t.Setenv("AGREEMENT_AI_PROVIDER", "automatic")

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "AGREEMENT_AI_PROVIDER") {
		t.Fatalf("expected agreement provider validation error, got %v", err)
	}
}

func TestLoadRequiresOpenAIKeyForHostedTasks(t *testing.T) {
	t.Setenv("DEFAULT_AI_PROVIDER", AIProviderSelfHosted)
	t.Setenv("AGREEMENT_AI_PROVIDER", AIProviderHosted)
	t.Setenv("INBOX_AI_PROVIDER", AIProviderSelfHosted)
	t.Setenv("LLM_BASE_URL", "http://127.0.0.1:8081")
	t.Setenv("OPENAI_API_KEY", "")
	t.Setenv("HOSTED_AI_PROVIDER", HostedProviderOpenAI)

	_, err := Load()
	if err == nil || !strings.Contains(err.Error(), "OPENAI_API_KEY") {
		t.Fatalf("expected OpenAI key validation error, got %v", err)
	}
}
