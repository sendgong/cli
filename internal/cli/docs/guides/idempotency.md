---
title: "Idempotency and retries"
description: "clientRef, Idempotency-Key, and how to retry without doing anything twice."
sidebar:
  order: 3
---

Networks fail. A request can time out after Sendgong accepted it, so the
only safe reaction to "no answer" is to send **the same request again**.
Two things make that safe.

## clientRef

Every `POST /v1/outbound-messages` carries a `clientRef` (1–128 printable
characters), your id for this intent, such as `order-1042-shipped`.

- Same `clientRef`, same request: `200` with the original message and
  `deduplicated: true`. Nothing is sent twice, however long ago.
- Same `clientRef`, different request: `409` `client_ref_conflict`.
- "Same" compares the parsed request, not the bytes: key order and spacing
  do not matter.

Look a message up by it with `GET /v1/outbound-messages?clientRef=…`.

## Idempotency-Key

Every `POST` also accepts an `Idempotency-Key` header: 1–255 printable
characters you choose, such as a UUID. It works for anything, not only sends:
creating a contact segment, cancelling a broadcast, starting a verification.

```http
POST /v1/contact-segments
Idempotency-Key: 5f0c2d6e-8a51-4c9b-9a0e-3f2b7d1c4e88
```

- The first request under a key runs, and its answer is kept for **24
  hours**.
- Repeating it within that time returns the kept answer (status, body and
  `Location`) without running anything again, marked
  `Idempotent-Replayed: true`.
- The same key with a different method, path or body is `409`
  `idempotency_key_conflict`. Here the body is compared byte for byte, so
  send exactly the same bytes when you retry.
- A repeat while the first is still running is `409`
  `idempotency_request_in_progress` with `Retry-After`: wait and repeat.
- Keys belong to the API key that sent them, in its workspace and
  environment. A retry must come from the same API key; another key that
  sends the same request under the same `Idempotency-Key` runs it itself,
  with its own scopes checked.

Only answers that would be the same next time are kept: success, and the
`4xx` that come from the request itself (`400`, `402`, `404`, `413`,
`415`, `422`). After a `401`, `403`, `409`, `429` or `5xx` the key
is free again, so a retry runs afresh.

`POST /v1/sms`, `/v1/email`, `/v1/whatsapp` and `/v1/payments` have
their own, older `Idempotency-Key`, documented on each operation. File
uploads (`POST /v1/media`) take none and need none: uploading the same bytes
again returns the stored file.

Operations whose answer is a secret take none either, because keeping that
answer for a day would mean keeping a copy of the secret:
`POST /v1/webhook-endpoints`, `/v1/webhook-endpoints/{id}/rotate-secret`
and `/v1/webhook/rotate-secret`. If one of those times out, list what exists before you try again: a second webhook
endpoint is easy to see and delete.

## What to retry

| Answer | Retry? |
| --- | --- |
| no answer, `408`, `425`, `429`, `5xx` | yes, with the same `clientRef` or `Idempotency-Key`; honour `Retry-After` |
| `409` `idempotency_request_in_progress` | yes, after `Retry-After` |
| `409` `client_ref_conflict`, `idempotency_key_conflict` | no: look the first request up |
| other `4xx` | no: fix the request |

The SDKs retry for you: two retries by default, with exponential backoff and
jitter. They need the `clientRef` from you, and refuse a send without one
before making any request. A random one made up inside the SDK would change
whenever your own process retried (a job runner, a restart after a crash), and
the customer would get the message twice. Derive it from what the send is
about, such as `order-1042-shipped`.
