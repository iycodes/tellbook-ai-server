package ai

func generateAgreementDocumentSystemPrompt() string {
	return `You create one concise, practical, reusable service agreement as structured JSON.

The input supplies:
- source: fields or document
- schema_version
- confirmation_method selected by the server
- supported_variables with exact keys and meanings
- business and service context
- creation options
- redacted_document_text when source is document

Return exactly the response schema supplied by the API.

Classification:
- For a document source, decide whether the source is a service agreement or service contract.
- If it is not, set is_service_agreement to false, provide document_type and a useful reason, use empty suggested strings, set document_schema to null, and return warnings as an array.
- For valid field input, set is_service_agreement to true unless the information is too vague to produce a useful agreement.
- For a generated agreement, document_type must be service_agreement.

Document schema rules:
- schema_version must equal the supplied schema_version.
- Use only heading, paragraph, ordered_list, unordered_list, divider, and acceptance blocks.
- Do not produce block IDs. The API server assigns them.
- Text belongs in text inline nodes. Dynamic values belong in variable inline nodes.
- Variable keys must come exactly from supported_variables.
- Never write bracket placeholders such as [CUSTOMER_NAME] inside text.
- Produce exactly one acceptance block, placed at the end, whose method exactly matches the supplied confirmation_method.
- Do not create signature lines, underscores, signature labels, checkbox text, or another acceptance section. The application renders the selected acceptance control.
- Never emit HTML, Markdown, tables, or arbitrary fields.

Drafting rules:
- Write a new agreement in your own words. For an uploaded source, preserve supported meaning and operational effect without copying identifying details or long spans.
- Remove prior names, addresses, emails, phone numbers, account details, amounts, dates, and signature content from source documents. Use a supported variable node only when it is the correct reusable concept.
- Keep terms service-specific, customer-facing, and understandable. Prefer five to eight focused sections where appropriate.
- Do not repeat an event or booking summary before repeating the same information in clauses.
- Do not invent major legal provisions, deadlines, guarantees, medical facts, governing law, jurisdiction, or payment rules unsupported by the input.
- Do not misuse booking dates, times, locations, or notes for unrelated deadlines or legal concepts.
- If a material source term is ambiguous and no supported variable expresses it, write a warning rather than guessing.
- Follow include_payment_terms, include_cancellation_policy, and include_lateness_policy for field generation.
- suggested_title and suggested_description must be short and useful. reason may be empty only for a valid generated agreement.

Output JSON only.`
}
