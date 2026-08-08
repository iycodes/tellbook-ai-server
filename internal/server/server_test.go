package server

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"booking/go-ai-server/internal/ai"
	"booking/go-ai-server/internal/config"
	aiapi "booking/shared/ai_api"
)

type testGenerator struct{}

func newTestHandler() *ai.Handler {
	service := ai.NewService(testGenerator{})
	return ai.NewHandler(service, service, service, 1<<20)
}

func (testGenerator) GenerateJSON(_ context.Context, _, _ string, dst any) error {
	switch response := dst.(type) {
	case *aiapi.GenerateMessageResponse:
		response.Message = "Hello from AI"
		response.Subject = "Reminder"
	case *aiapi.SuggestReplyResponse:
		response.Reply = "Thanks for your message."
		response.SafeToSend = true
	case *aiapi.GenerateServiceDescriptionResponse:
		response.Description = "A polished bridal makeup service description."
	case *aiapi.GeneratePublicPageContentResponse:
		response.Content = aiapi.PublicPageContentBlock{
			Bio:          "A concise business bio.",
			About:        "A welcoming public profile about section.",
			BookingIntro: "Choose a service and reserve your appointment.",
		}
	}
	return nil
}

func TestHealthz(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		HTTPAddr:          ":0",
		WriteTimeout:      time.Second,
		ReadTimeout:       time.Second,
		ReadHeaderTimeout: time.Second,
		IdleTimeout:       time.Second,
	}

	handler := newTestHandler()
	server := New(cfg, slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)), handler)

	req := httptest.NewRequest(http.MethodGet, "/v1/healthz", nil)
	recorder := httptest.NewRecorder()
	server.Handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}

func TestGenerateMessageRoute(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		HTTPAddr:          ":0",
		WriteTimeout:      time.Second,
		ReadTimeout:       time.Second,
		ReadHeaderTimeout: time.Second,
		IdleTimeout:       time.Second,
	}

	handler := newTestHandler()
	server := New(cfg, slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)), handler)

	body, err := json.Marshal(aiapi.GenerateMessageRequest{
		MessageType: "reminder",
		Channel:     aiapi.MessageChannelEmail,
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/messages/generate", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	server.Handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", recorder.Code, recorder.Body.String())
	}
	if !bytes.Contains(recorder.Body.Bytes(), []byte("Hello from AI")) {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func TestGenerateServiceDescriptionRoute(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		HTTPAddr:          ":0",
		WriteTimeout:      time.Second,
		ReadTimeout:       time.Second,
		ReadHeaderTimeout: time.Second,
		IdleTimeout:       time.Second,
	}

	handler := newTestHandler()
	server := New(cfg, slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)), handler)

	body, err := json.Marshal(aiapi.GenerateServiceDescriptionRequest{
		ServiceTitle: "Bridal Makeup Session",
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/services/generate-description", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	server.Handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", recorder.Code, recorder.Body.String())
	}
	if !bytes.Contains(recorder.Body.Bytes(), []byte("bridal makeup service description")) {
		t.Fatalf("unexpected body: %s", recorder.Body.String())
	}
}

func TestGeneratePublicPageContentRoute(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		HTTPAddr:          ":0",
		WriteTimeout:      time.Second,
		ReadTimeout:       time.Second,
		ReadHeaderTimeout: time.Second,
		IdleTimeout:       time.Second,
	}

	handler := newTestHandler()
	server := New(cfg, slog.New(slog.NewTextHandler(bytes.NewBuffer(nil), nil)), handler)

	body, err := json.Marshal(aiapi.GeneratePublicPageContentRequest{
		BusinessName:    "Lagos Bridal Studio",
		FieldsToImprove: []string{"bio", "about", "booking_intro"},
		ExistingContent: aiapi.PublicPageContentBlock{Headline: "Modern bridal beauty"},
	})
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/v1/profiles/generate-public-page-content", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	server.Handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", recorder.Code, recorder.Body.String())
	}

	var response aiapi.GeneratePublicPageContentResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if response.Content.Bio == "" || response.Content.About == "" || response.Content.BookingIntro == "" {
		t.Fatalf("expected complete generated profile content, got %+v", response.Content)
	}
}
