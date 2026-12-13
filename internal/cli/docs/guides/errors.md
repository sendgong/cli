---
title: "Errors"
description: "The problem+json error shape, stable codes, and what each status means for your code."
sidebar:
  order: 5
---

Errors are `application/problem+json` (RFC 9457):

```json
{
  "title": "Unprocessable Entity",
  "status": 422,
  "detail": "sender ID is not allowed for this workspace",
  "code": "sender_id_not_allowed",
  "errors": [{ "location": "body.content.sms.senderId", "message": "not allowed" }]
}
```

Branch on `status` and `code`, never on `detail`: `detail` is prose and
may change. `errors[].location` names each refused field.

| Status | Example codes | What to do |
| --- | --- | --- |
| `400` | `unsupported_api_version` | fix the request |
| `401` | | check the key |
| `402` | `insufficient_balance` | top up |
| `403` | | the key lacks a scope |
| `404` | | unknown, or another workspace's |
| `409` | `client_ref_conflict`, `message_not_cancellable`, `telegram_not_configured` | look it up or change course |
| `413` | | batch body over 4 MiB |
| `422` | `validation_failed`, `sender_id_not_allowed`, `template_unavailable`, `no_deliverable_channel`, `sandbox_address_required` | fix the request |
| `429` | `rate_limited`, `otp_cooldown`, `telegram_link_rate_limited` | wait `Retry-After` seconds |
| `5xx` | | retry with the same `clientRef` |

The SDKs map these to typed errors: `ValidationError`, `RateLimitError`
and so on in TypeScript, and `errors.Is(err, sendgong.ErrRateLimit)` with
`*sendgong.APIError` in Go.
