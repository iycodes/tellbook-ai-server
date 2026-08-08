# Sample Requests

These examples assume the AI server is running at `http://localhost:8090`.

## Health Check

```bash
curl http://localhost:8090/v1/healthz
```

## Generate Message

```bash
curl -X POST http://localhost:8090/v1/messages/generate \
  -H "Content-Type: application/json" \
  -d '{
    "message_type": "booking_reminder",
    "goal": "Remind the customer about their appointment tomorrow and reduce no-shows.",
    "channel": "email",
    "tone": "friendly",
    "business_name": "Lagos Bridal Studio",
    "customer_name": "Amara",
    "service_name": "Bridal Makeup Session",
    "booking_date": "2026-03-17",
    "booking_time": "10:00 AM",
    "location": "12 Admiralty Way, Lekki Phase 1",
    "booking_url": "https://app.example.com/bookings/abc123",
    "additional_notes": "Ask her to arrive 10 minutes early.",
    "max_characters": 700
  }'
```

## Suggest Reply

```bash
curl -X POST http://localhost:8090/v1/replies/suggest \
  -H "Content-Type: application/json" \
  -d '{
    "thread_id": "thread_123",
    "tone": "warm",
    "business_name": "Lagos Bridal Studio",
    "customer_name": "Amara",
    "latest_customer_message": "Hi, can I move my appointment from 10am to 1pm tomorrow?",
    "goal": "Be helpful and offer the next step clearly.",
    "conversation": [
      {
        "role": "assistant",
        "content": "Your bridal makeup session is confirmed for tomorrow at 10am."
      },
      {
        "role": "user",
        "content": "Hi, can I move my appointment from 10am to 1pm tomorrow?"
      }
    ],
    "context": [
      {
        "key": "reschedule_policy",
        "value": "Customers can reschedule once with at least 12 hours notice."
      }
    ]
  }'
```

## Generate Template Draft From Document

```bash
curl -X POST http://localhost:8090/v1/templates/generate-draft-from-document \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Event Service Agreement",
    "file_name": "event_service_agreement.pdf",
    "document_text": "This Event Service Agreement is made between Glow Studio and Ada Johnson for makeup services on June 12, 2026 at The Monarch Hall, Lekki. A booking fee of N150,000 is due immediately, with the remaining balance due 7 days before the event.",
    "template_style": "clean_reusable_service_agreement"
  }'
```

## Generate Service Description

```bash
curl -X POST http://localhost:8090/v1/services/generate-description \
  -H "Content-Type: application/json" \
  -d '{
    "business_name": "Lagos Bridal Studio",
    "service_title": "Bridal Makeup Session",
    "category": "beauty",
    "section_title": "Bridal Services",
    "duration_minutes": 180,
    "price_amount_minor": "8500000",
    "currency_code": "NGN"
  }'
```

## Generate Public Page Content

```bash
curl -X POST http://localhost:8090/v1/profiles/generate-public-page-content \
  -H "Content-Type: application/json" \
  -d '{
    "business_name": "Lagos Bridal Studio",
    "business_type": "bridal beauty studio",
    "specialties": ["bridal makeup", "group glam"],
    "location": "Lekki, Lagos",
    "service_titles": ["Bridal Makeup Session", "Traditional Wedding Glam"]
  }'
```
