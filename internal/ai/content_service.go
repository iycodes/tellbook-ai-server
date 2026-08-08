package ai

import (
	"context"
	"fmt"
	"strings"

	aiapi "booking/shared/ai_api"
)

func (s *Service) GenerateServiceDescription(ctx context.Context, req aiapi.GenerateServiceDescriptionRequest) (aiapi.GenerateServiceDescriptionResponse, error) {
	var response aiapi.GenerateServiceDescriptionResponse
	if err := s.generator.GenerateJSON(ctx, generateServiceDescriptionSystemPrompt(), buildPrompt("Generate a customer-facing service description.", req), &response); err != nil {
		return aiapi.GenerateServiceDescriptionResponse{}, err
	}

	response.Description = strings.TrimSpace(response.Description)
	response.AlternativeDescription = strings.TrimSpace(response.AlternativeDescription)
	if response.Description == "" {
		return aiapi.GenerateServiceDescriptionResponse{}, fmt.Errorf("llm returned an empty description")
	}
	return response, nil
}

func (s *Service) GenerateShortServiceSummary(ctx context.Context, req aiapi.GenerateShortServiceSummaryRequest) (aiapi.GenerateShortServiceSummaryResponse, error) {
	var response aiapi.GenerateShortServiceSummaryResponse
	if err := s.generator.GenerateJSON(ctx, generateShortServiceSummarySystemPrompt(), buildPrompt("Generate a short service summary for previews and cards.", req), &response); err != nil {
		return aiapi.GenerateShortServiceSummaryResponse{}, err
	}

	response.Summary = strings.TrimSpace(response.Summary)
	response.AlternativeSummary = strings.TrimSpace(response.AlternativeSummary)
	if response.Summary == "" {
		return aiapi.GenerateShortServiceSummaryResponse{}, fmt.Errorf("llm returned an empty summary")
	}
	return response, nil
}

func (s *Service) GeneratePrepAftercareInstructions(ctx context.Context, req aiapi.GeneratePrepAftercareInstructionsRequest) (aiapi.GeneratePrepAftercareInstructionsResponse, error) {
	var response aiapi.GeneratePrepAftercareInstructionsResponse
	if err := s.generator.GenerateJSON(ctx, generatePrepAftercareInstructionsSystemPrompt(), buildPrompt("Generate prep and aftercare instructions for a service.", req), &response); err != nil {
		return aiapi.GeneratePrepAftercareInstructionsResponse{}, err
	}

	response.Instructions = strings.TrimSpace(response.Instructions)
	response.AlternativeInstructions = strings.TrimSpace(response.AlternativeInstructions)
	if response.Instructions == "" {
		return aiapi.GeneratePrepAftercareInstructionsResponse{}, fmt.Errorf("llm returned empty instructions")
	}
	return response, nil
}

func (s *Service) GenerateServiceFAQs(ctx context.Context, req aiapi.GenerateServiceFAQsRequest) (aiapi.GenerateServiceFAQsResponse, error) {
	var response aiapi.GenerateServiceFAQsResponse
	if err := s.generator.GenerateJSON(ctx, generateServiceFAQsSystemPrompt(), buildPrompt("Generate service FAQs for customers.", req), &response); err != nil {
		return aiapi.GenerateServiceFAQsResponse{}, err
	}

	response.FAQs = normalizeFAQs(response.FAQs)
	if len(response.FAQs) == 0 {
		return aiapi.GenerateServiceFAQsResponse{}, fmt.Errorf("llm returned no faqs")
	}
	return response, nil
}

func (s *Service) GenerateSectionDescription(ctx context.Context, req aiapi.GenerateSectionDescriptionRequest) (aiapi.GenerateSectionDescriptionResponse, error) {
	var response aiapi.GenerateSectionDescriptionResponse
	if err := s.generator.GenerateJSON(ctx, generateSectionDescriptionSystemPrompt(), buildPrompt("Generate a description for a service section.", req), &response); err != nil {
		return aiapi.GenerateSectionDescriptionResponse{}, err
	}

	response.Description = strings.TrimSpace(response.Description)
	response.AlternativeDescription = strings.TrimSpace(response.AlternativeDescription)
	if response.Description == "" {
		return aiapi.GenerateSectionDescriptionResponse{}, fmt.Errorf("llm returned an empty description")
	}
	return response, nil
}

func (s *Service) SummarizeAgreementPlainEnglish(ctx context.Context, req aiapi.SummarizeAgreementPlainEnglishRequest) (aiapi.SummarizeAgreementPlainEnglishResponse, error) {
	var response aiapi.SummarizeAgreementPlainEnglishResponse
	if err := s.generator.GenerateJSON(ctx, summarizeAgreementPlainEnglishSystemPrompt(), buildPrompt("Summarize and explain an agreement in plain English.", req), &response); err != nil {
		return aiapi.SummarizeAgreementPlainEnglishResponse{}, err
	}

	response.Summary = strings.TrimSpace(response.Summary)
	response.PlainEnglish = strings.TrimSpace(response.PlainEnglish)
	response.KeyPoints = normalizeStringList(response.KeyPoints)
	if response.Summary == "" || response.PlainEnglish == "" {
		return aiapi.SummarizeAgreementPlainEnglishResponse{}, fmt.Errorf("llm returned an incomplete agreement explanation")
	}
	return response, nil
}

func (s *Service) GeneratePublicPageContent(ctx context.Context, req aiapi.GeneratePublicPageContentRequest) (aiapi.GeneratePublicPageContentResponse, error) {
	var response aiapi.GeneratePublicPageContentResponse
	if err := s.generator.GenerateJSON(ctx, generatePublicPageContentSystemPrompt(), buildPrompt("Generate coordinated public-page content blocks.", req), &response); err != nil {
		return aiapi.GeneratePublicPageContentResponse{}, err
	}

	response.Content.Headline = strings.TrimSpace(response.Content.Headline)
	response.Content.Bio = strings.TrimSpace(response.Content.Bio)
	response.Content.About = strings.TrimSpace(response.Content.About)
	response.Content.BookingIntro = strings.TrimSpace(response.Content.BookingIntro)
	if response.Content.Headline == "" && response.Content.Bio == "" && response.Content.About == "" && response.Content.BookingIntro == "" {
		return aiapi.GeneratePublicPageContentResponse{}, fmt.Errorf("llm returned empty public page content")
	}
	return response, nil
}

func normalizeFAQs(items []aiapi.ServiceFAQItem) []aiapi.ServiceFAQItem {
	if len(items) == 0 {
		return nil
	}

	normalized := make([]aiapi.ServiceFAQItem, 0, len(items))
	for _, item := range items {
		item.Question = strings.TrimSpace(item.Question)
		item.Answer = strings.TrimSpace(item.Answer)
		if item.Question == "" || item.Answer == "" {
			continue
		}
		normalized = append(normalized, item)
	}
	if len(normalized) == 0 {
		return nil
	}
	return normalized
}

func normalizeStringList(values []string) []string {
	if len(values) == 0 {
		return nil
	}

	normalized := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		normalized = append(normalized, value)
	}
	if len(normalized) == 0 {
		return nil
	}
	return normalized
}
