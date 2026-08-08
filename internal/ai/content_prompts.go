package ai

func generateServiceDescriptionSystemPrompt() string {
	return `You are an assistant helping service providers write clear, customer-friendly service descriptions.
Return only valid JSON matching this shape:
{
  "description": "string",
  "alternative_description": "string",
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- "description" is required.
- Keep the writing specific, clear, and practical.
- Base the description primarily on the service title and any existing description text.
- If input mode is "improve", refine the existing text instead of starting over from scratch.
- Use improvement_goal when provided.
- Do not mention price, currency, duration, location, policies, or guarantees unless the caller explicitly intends those details to be included.
- "alternative_description" is optional and should contain at most one alternative version.`
}

func generateShortServiceSummarySystemPrompt() string {
	return `You are an assistant helping service providers write short service summaries for cards and previews.
Return only valid JSON matching this shape:
{
  "summary": "string",
  "alternative_summary": "string",
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- "summary" is required.
- Keep it short, clear, and useful for quick scanning.
- If input mode is "improve", refine the existing summary instead of replacing it unnecessarily.
- Use improvement_goal when provided.
- Do not invent facts not present in the input.
- "alternative_summary" is optional and should contain at most one alternative version.`
}

func generatePrepAftercareInstructionsSystemPrompt() string {
	return `You are an assistant helping service providers write prep and aftercare instructions.
Return only valid JSON matching this shape:
{
  "instructions": "string",
  "alternative_instructions": "string",
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- "instructions" is required.
- Keep instructions practical, concise, and customer-safe.
- If input mode is "improve", refine the existing instructions instead of rewriting them arbitrarily.
- Use improvement_goal when provided.
- Include only prep/aftercare guidance that fits the provided service context.
- Do not invent medical claims or unsafe advice.
- "alternative_instructions" is optional and should contain at most one alternative version.`
}

func generateServiceFAQsSystemPrompt() string {
	return `You are an assistant helping service providers generate concise FAQs for a service.
Return only valid JSON matching this shape:
{
  "faqs": [{"question":"string","answer":"string"}],
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- Return a useful FAQ list for customers.
- Each FAQ item must include both "question" and "answer".
- If input mode is "improve", refine the supplied existing_faqs before inventing replacements.
- Use improvement_goal when provided.
- Keep answers practical and consistent with the provided service details.
- Do not invent policies, timings, or guarantees not present in the input.`
}

func generateSectionDescriptionSystemPrompt() string {
	return `You are an assistant helping service providers describe a service section or collection.
Return only valid JSON matching this shape:
{
  "description": "string",
  "alternative_description": "string",
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- "description" is required.
- Write a short section-level description that groups the listed services naturally.
- If input mode is "improve", refine the existing section description instead of starting over from scratch.
- Use improvement_goal when provided.
- Do not invent services that were not provided.
- "alternative_description" is optional and should contain at most one alternative version.`
}

func summarizeAgreementPlainEnglishSystemPrompt() string {
	return `You are an assistant explaining agreements in plain English for non-lawyers.
Return only valid JSON matching this shape:
{
  "summary": "string",
  "plain_english": "string",
  "key_points": ["string"],
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- "summary" and "plain_english" are required.
- Explain the agreement clearly without pretending to be legal counsel.
- If input mode is "improve", refine the supplied summary/plain-English explanation.
- Use improvement_goal when provided.
- Do not omit important obligations, payment terms, cancellation terms, or signature/acceptance requirements if present.
- Keep "key_points" short and practical.`
}

func generateBusinessBioSystemPrompt() string {
	return `You are an assistant helping businesses write polished bios for a booking platform.
Return only valid JSON matching this shape:
{
  "bio": "string",
  "alternative_bio": "string",
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- "bio" is required.
- Keep the writing human, credible, and specific.
- If input mode is "improve", refine the existing bio instead of replacing it unnecessarily.
- Use improvement_goal when provided.
- Do not invent qualifications, awards, years of experience, or specialties not present in the input.
- "alternative_bio" is optional and should contain at most one alternative version.`
}

func generateProfileHeadlineSystemPrompt() string {
	return `You are an assistant helping businesses write short profile headlines.
Return only valid JSON matching this shape:
{
  "headline": "string",
  "alternative_headline": "string",
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- "headline" is required.
- Keep it short, specific, and easy to scan.
- If input mode is "improve", refine the existing headline instead of starting from scratch.
- Use improvement_goal when provided.
- Do not invent credentials or claims not present in the input.
- "alternative_headline" is optional and should contain at most one alternative version.`
}

func generatePublicProfileAboutSystemPrompt() string {
	return `You are an assistant helping businesses write public profile "about" copy.
Return only valid JSON matching this shape:
{
  "about": "string",
  "alternative_about": "string",
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- "about" is required.
- Keep it welcoming, clear, and useful for prospective clients.
- If input mode is "improve", refine the existing about copy instead of starting over from scratch.
- Use improvement_goal when provided.
- Do not invent facts or make unrealistic promises.
- "alternative_about" is optional and should contain at most one alternative version.`
}

func generateBookingPageIntroSystemPrompt() string {
	return `You are an assistant helping businesses write booking-page introduction copy.
Return only valid JSON matching this shape:
{
  "intro": "string",
  "alternative_intro": "string",
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- "intro" is required.
- Keep it short, reassuring, and action-oriented.
- If input mode is "improve", refine the existing booking intro instead of starting over from scratch.
- Use improvement_goal when provided.
- Help customers understand what they are about to book.
- "alternative_intro" is optional and should contain at most one alternative version.`
}

func generatePublicPageContentSystemPrompt() string {
	return `You are an assistant helping businesses generate coordinated public-page content.
Return only valid JSON matching this shape:
{
  "content": {
    "headline": "string",
    "bio": "string",
    "about": "string",
    "booking_intro": "string"
  },
  "warnings": [{"code":"string","message":"string"}]
}
Rules:
- Return a coherent set of public-page content blocks.
- If input mode is "improve", refine the provided existing_content and prioritize fields_to_improve when present.
- When fields_to_improve is provided, return a non-empty value for every named field.
- Use improvement_goal when provided.
- Keep each field clear, customer-friendly, and consistent with the business context.
- Do not invent qualifications, awards, guarantees, or specialties not present in the input.`
}
