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
  "requestId": "0193b9a2-7c4e-7d10-9a6f-2b51c0d3e4f5",
  "errors": [{ "location": "body.content.sms.senderId", "message": "not allowed" }]
}
```

- **`code`** is on every error. Branch on `status` and `code`, never on
  `detail`: `detail` is prose and may change. Every code, its status and
  what to do is in [error codes](/reference/error-codes/).
- **`requestId`** is the answer's `X-Request-Id`. Log it and quote it to
  [support](/support/).
- **`errors[].location`** names each refused field, on `422`.

New codes can be added within an API version, so treat a code you do not know
by its status.

| Status | Generic code | What to do |
| --- | --- | --- |
| `400` | `bad_request` | the request is malformed (bad JSON, unknown `Sendgong-Version`): fix it |
| `401` | `unauthenticated` | check the key; the `WWW-Authenticate` header says why |
| `402` | `insufficient_balance` | top up |
| `403` | `forbidden` | the key lacks a scope |
| `404` | `not_found` | unknown, or another workspace's |
| `409` | `conflict` | look it up or change course; see the specific code |
| `413` | `request_too_large` | the body is over the operation's limit |
| `422` | `validation_failed` | fix the request; see `errors` |
| `429` | `rate_limited` | wait `Retry-After` seconds ([rate limits](/reference/rate-limits/)) |
| `5xx` | `internal_error`, `unavailable` | retry with the same `clientRef` or `Idempotency-Key` |

The SDKs map these to typed errors: `ValidationError`, `RateLimitError`
and so on in TypeScript, and `errors.Is(err, sendgong.ErrRateLimit)` with
`*sendgong.APIError` in Go.
