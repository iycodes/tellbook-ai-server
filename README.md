# go-ai-server

Go AI backend for the Booking application.

## Stack

- Go 1.26
- `chi` for routing
- `llama.cpp` through OpenAI-compatible chat completions for self-hosted tasks
- official OpenAI Go SDK and Responses API for hosted tasks
- shared request and response contracts owned by `../tellbook-server/shared/ai_api`

## Current routes

- `GET /v1/healthz`
- `POST /v1/messages/generate`
- `POST /v1/replies/suggest`
- `POST /v1/templates/generate-draft-from-document`
- `POST /v1/templates/generate-draft-from-fields`
- `POST /v1/services/generate-description`
- `POST /v1/services/generate-summary`
- `POST /v1/services/generate-instructions`
- `POST /v1/services/generate-faqs`
- `POST /v1/sections/generate-description`
- `POST /v1/agreements/summarize-plain-english`
- `POST /v1/profiles/generate-public-page-content`

## Shared contracts

This service imports `booking/shared/ai_api` via:

```go
require booking/shared/ai_api v0.0.0
replace booking/shared/ai_api => ../tellbook-server/shared/ai_api
```

When a new AI endpoint is added, update the corresponding request and response struct in `../tellbook-server/shared/ai_api` first, then wire the endpoint here.

## Run

1. Copy `.env.example` to `.env`
2. Set task routing with `DEFAULT_AI_PROVIDER`, `AGREEMENT_AI_PROVIDER`, and `INBOX_AI_PROVIDER`
3. Set `LLM_BASE_URL` when any task is self-hosted and `OPENAI_API_KEY` when any task is hosted
4. Start the server:

```bash
go run ./cmd/api
```

## Environment

- `HTTP_ADDR` default `:8090`
- `CORS_ORIGINS` default `http://localhost:5173,http://127.0.0.1:5173`
- `DEFAULT_AI_PROVIDER` default `self_hosted`
- `AGREEMENT_AI_PROVIDER` default `hosted`
- `INBOX_AI_PROVIDER` default `self_hosted`
- `LLM_BASE_URL` required when a task is self-hosted, for example `http://127.0.0.1:8081`
- `LLM_CHAT_COMPLETIONS_PATH` default `/v1/chat/completions`
- `LLM_MODEL` default `local-model`
- `LLM_API_KEY` optional
- `LLM_TIMEOUT` default `120s`
- `LLM_TEMPERATURE` default `0.2`
- `TOP_P` default `0.9`
- `TOP_K` default `40`
- `MIN_P` default `0.1`
- `PRESENCE_PENALTY` default `0`
- `REPETITION_PENALTY` default `1.0`
- `OPENAI_BASE_URL` default `https://api.openai.com/v1`
- `OPENAI_MODEL` default `gpt-5.6-luna`
- `OPENAI_API_KEY` required when a task is hosted
- `OPENAI_REASONING_EFFORT` default `medium`
- `OPENAI_MAX_OUTPUT_TOKENS` default `16000`
- `MAX_REQUEST_BODY_BYTES` default `1048576`
