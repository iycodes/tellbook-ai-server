package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	aiapi "booking/shared/ai_api"

	"github.com/go-chi/chi/v5"
)

type routingGenerator struct {
	calls int
}

func (g *routingGenerator) GenerateJSON(_ context.Context, _, _ string, dst any) error {
	g.calls++
	switch response := dst.(type) {
	case *aiapi.GenerateMessageResponse:
		response.Message = "default"
	case *aiapi.SuggestReplyResponse:
		response.Reply = "inbox"
		response.SafeToSend = true
	case *aiapi.GenerateAgreementDocumentResponse:
		response.IsServiceAgreement = true
		response.DocumentType = "service_agreement"
		response.SuggestedTitle = "Agreement"
		response.DocumentSchema = &aiapi.GeneratedDocumentSchema{
			SchemaVersion: aiapi.AgreementDocumentSchemaVersion,
			Blocks: []aiapi.GeneratedAgreementDocumentBlock{
				{Type: aiapi.AgreementBlockParagraph, Content: []aiapi.AgreementInlineNode{{Type: aiapi.AgreementInlineText, Text: "Terms"}}},
				{Type: aiapi.AgreementBlockAcceptance, Method: aiapi.AgreementConfirmation},
			},
		}
	case *aiapi.SummarizeAgreementPlainEnglishResponse:
		response.Summary = "summary"
		response.PlainEnglish = "plain English"
	}
	return nil
}

func TestHandlerRoutesTasksToConfiguredServices(t *testing.T) {
	defaultGenerator := &routingGenerator{}
	agreementGenerator := &routingGenerator{}
	inboxGenerator := &routingGenerator{}
	handler := NewHandler(
		NewService(defaultGenerator),
		NewService(agreementGenerator),
		NewService(inboxGenerator),
		1<<20,
	)
	router := chi.NewRouter()
	handler.Routes(router)

	postAIRequest(t, router, "/messages/generate", aiapi.GenerateMessageRequest{MessageType: "reminder"})
	postAIRequest(t, router, "/replies/suggest", aiapi.SuggestReplyRequest{LatestCustomerMessage: "Hello"})
	postAIRequest(t, router, "/templates/generate-document", aiapi.GenerateAgreementDocumentRequest{
		Source:             aiapi.AgreementGenerationFromFields,
		SchemaVersion:      aiapi.AgreementDocumentSchemaVersion,
		ConfirmationMethod: aiapi.AgreementConfirmation,
		SupportedVariables: []aiapi.SupportedAgreementVariable{{Key: "BUSINESS_NAME"}},
		BusinessCategory:   "Beauty",
		ServiceName:        "Lashes",
	})
	postAIRequest(t, router, "/agreements/summarize-plain-english", aiapi.SummarizeAgreementPlainEnglishRequest{AgreementText: "Agreement text"})

	if defaultGenerator.calls != 1 {
		t.Fatalf("default service calls = %d", defaultGenerator.calls)
	}
	if agreementGenerator.calls != 2 {
		t.Fatalf("agreement service calls = %d", agreementGenerator.calls)
	}
	if inboxGenerator.calls != 1 {
		t.Fatalf("inbox service calls = %d", inboxGenerator.calls)
	}

	request := httptest.NewRequest(http.MethodPost, "/hosted/templates/generate-document", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("legacy hosted route status = %d", recorder.Code)
	}
}

func postAIRequest(t *testing.T, handler http.Handler, path string, body any) {
	t.Helper()
	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(payload))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("POST %s status = %d, body = %s", path, recorder.Code, recorder.Body.String())
	}
}
