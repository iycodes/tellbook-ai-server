package ai

import (
	"net/http"
	"strings"

	aiapi "booking/shared/ai_api"
)

func (h *Handler) handleGenerateServiceDescription(w http.ResponseWriter, r *http.Request) {
	var req aiapi.GenerateServiceDescriptionRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if strings.TrimSpace(req.ServiceTitle) == "" {
		writeError(w, http.StatusBadRequest, "service_title is required")
		return
	}

	response, err := h.defaultService.GenerateServiceDescription(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleGenerateShortServiceSummary(w http.ResponseWriter, r *http.Request) {
	var req aiapi.GenerateShortServiceSummaryRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if strings.TrimSpace(req.ServiceTitle) == "" {
		writeError(w, http.StatusBadRequest, "service_title is required")
		return
	}

	response, err := h.defaultService.GenerateShortServiceSummary(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleGeneratePrepAftercareInstructions(w http.ResponseWriter, r *http.Request) {
	var req aiapi.GeneratePrepAftercareInstructionsRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if strings.TrimSpace(req.ServiceTitle) == "" {
		writeError(w, http.StatusBadRequest, "service_title is required")
		return
	}
	if !req.IncludePrep && !req.IncludeAftercare {
		writeError(w, http.StatusBadRequest, "at least one of include_prep or include_aftercare must be true")
		return
	}

	response, err := h.defaultService.GeneratePrepAftercareInstructions(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleGenerateServiceFAQs(w http.ResponseWriter, r *http.Request) {
	var req aiapi.GenerateServiceFAQsRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if strings.TrimSpace(req.ServiceTitle) == "" {
		writeError(w, http.StatusBadRequest, "service_title is required")
		return
	}

	response, err := h.defaultService.GenerateServiceFAQs(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleGenerateSectionDescription(w http.ResponseWriter, r *http.Request) {
	var req aiapi.GenerateSectionDescriptionRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if strings.TrimSpace(req.SectionTitle) == "" {
		writeError(w, http.StatusBadRequest, "section_title is required")
		return
	}

	response, err := h.defaultService.GenerateSectionDescription(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleSummarizeAgreementPlainEnglish(w http.ResponseWriter, r *http.Request) {
	var req aiapi.SummarizeAgreementPlainEnglishRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if strings.TrimSpace(req.AgreementText) == "" {
		writeError(w, http.StatusBadRequest, "agreement_text is required")
		return
	}

	response, err := h.agreementService.SummarizeAgreementPlainEnglish(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (h *Handler) handleGeneratePublicPageContent(w http.ResponseWriter, r *http.Request) {
	var req aiapi.GeneratePublicPageContentRequest
	if err := decodeJSON(w, r, h.maxRequestBodyBytes, &req); err != nil {
		writeDecodeError(w, err)
		return
	}
	if strings.TrimSpace(req.BusinessName) == "" {
		writeError(w, http.StatusBadRequest, "business_name is required")
		return
	}

	response, err := h.defaultService.GeneratePublicPageContent(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, response)
}
