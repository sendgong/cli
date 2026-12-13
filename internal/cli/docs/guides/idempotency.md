---
title: "Idempotency and retries"
description: "clientRef, Idempotency-Key, and how to retry without sending twice."
sidebar:
  order: 3
---

Networks fail. A request can time out after Sendgong accepted it, so the
only safe reaction to "no answer" is to send **the same request again**.

## clientRef

Every `POST /v1/outbound-messages` carries a `clientRef` (1–128 printable
characters), your id for this intent, such as `order-1042-shipped`.

- Same `clientRef`, same request: `200` with the original message and
  `deduplicated: true`. Nothing is sent twice.
- Same `clientRef`, different request: `409` `client_ref_conflict`.
- "Same" compares the parsed request, not the bytes: key order and spacing
  do not matter.

Look a message up by it with `GET /v1/outbound-messages?clientRef=…`.

## Idempotency-Key

`POST /v1/sms`, `/v1/email` and other batch sends also accept an
`Idempotency-Key` header with the same meaning.

## What to retry

| Answer | Retry? |
| --- | --- |
| no answer, `408`, `425`, `429`, `5xx` | yes, with the same `clientRef`; honour `Retry-After` |
| `409` `client_ref_conflict` | no: look the message up |
| other `4xx` | no: fix the request |

The SDKs retry for you: two retries by default, with exponential backoff and
jitter. They need the `clientRef` from you, and refuse a send without one
before making any request. A random one made up inside the SDK would change
whenever your own process retried (a job runner, a restart after a crash), and
the customer would get the message twice. Derive it from what the send is
about, such as `order-1042-shipped`.
