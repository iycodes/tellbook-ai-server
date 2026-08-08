package ai

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	aiapi "booking/shared/ai_api"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
	defaultService      *Service
	agreementService    *Service
	inboxService        *Service
	maxRequestBodyBytes int64
}

func NewHandler(defaultService, agreementService, inboxService *Service, maxRequestBodyBytes int64) *Handler {
	if defaultService == nil || agreementService == nil || inboxService == nil {
		panic("ai handler requires default, agreement, and inbox services")
	}
	return &Handler{
		defaultService:      defaultService,
		agreementService:    agreementService,
		inboxService:        inboxService,
		maxRequestBodyBytes: maxRequestBodyBytes,
	}
}

func (h *Handler) Routes(r chi.Router) {
	r.Post("/messages/generate", h.handleGenerateMessage)
	r.Post("/replies/suggest", h.handleSuggestReply)
	r.Post("/agents/conversation-step", h.handleConversationAgentStep)
	r.Post("/templates/generate-document", h.handleGenerateAgreementDocument)
	r.Post("/services/generate-description", h.handleGenerateServiceDescription)
	r.Post("/services/generate-summary", h.handleGenerateShortServiceSummary)
	r.Post("/services/generate-instructions", h.handleGeneratePrepAftercareInstructions)
	r.Post("/services/generate-faqs", h.handleGenerateServiceFAQs)
	r.Post("/sections/generate-description", h.handleGenerateSectionDescription)
	r.Post("/agreements/summarize-plain-english", h.handleSummarizeAgreementPlainEnglish)
	r.Post("/profiles/generate-public-page-content", h.handleGeneratePublicPageContent)
}

func (h *Handler) handleGenerateAgreementDocument(w http.ResponseWriter, r *http.Request) {
	startedAt := time.Now()
	var req aiapi.GenerateAgreementDocumentRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	requestID := chimiddleware.GetReqID(r.Context())
	slog.Info(
		"agreement document generation started",
		"request_id", requestID,
		"source", req.Source,
		"confirmation_method", req.ConfirmationMethod,
		"supported_variables", len(req.SupportedVariables),
		"document_chars", len(req.RedactedDocumentText),
	)
	response, err := h.agreementService.GenerateAgreementDocument(r.Context(), req)
	if err != nil {
		slog.Error(
			"agreement document generation failed",
			"request_id", requestID,
			"source", req.Source,
			"duration", time.Since(startedAt),
			"error", err,
		)
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	variableCount := 0
	if response.DocumentSchema != nil {
		variableCount = len(response.DocumentSchema.VariableKeys())
	}
	slog.Info(
		"agreement document generation completed",
		"request_id", requestID,
		"source", req.Source,
		"duration", time.Since(startedAt),
		"is_service_agreement", response.IsServiceAgreement,
		"variables_count", variableCount,
		"warnings_count", len(response.Warnings),
	)
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleConversationAgentStep(w http.ResponseWriter, r *http.Request) {
	var req aiapi.ConversationAgentStepRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if strings.TrimSpace(req.LatestCustomerMessage) == "" {
		writeError(w, http.StatusBadRequest, "latest_customer_message is required")
		return
	}
	if strings.TrimSpace(string(req.Mode)) == "" {
		writeError(w, http.StatusBadRequest, "mode is required")
		return
	}

	response, err := h.inboxService.GenerateConversationAgentStep(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleGenerateMessage(w http.ResponseWriter, r *http.Request) {
	var req aiapi.GenerateMessageRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if req.MessageType == "" {
		writeError(w, http.StatusBadRequest, "message_type is required")
		return
	}

	response, err := h.defaultService.GenerateMessage(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleSuggestReply(w http.ResponseWriter, r *http.Request) {
	var req aiapi.SuggestReplyRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if req.LatestCustomerMessage == "" {
		writeError(w, http.StatusBadRequest, "latest_customer_message is required")
		return
	}

	response, err := h.inboxService.SuggestReply(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, maxBytes int64, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	defer r.Body.Close()

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			return errors.New("request body must contain a single json object")
		}
		return err
	}

	return nil
}

func writeDecodeError(w http.ResponseWriter, err error) {
	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		return
	}
	writeError(w, http.StatusBadRequest, err.Error())
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]any{
		"error": message,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
