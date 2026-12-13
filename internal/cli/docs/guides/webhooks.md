---
title: "Webhooks"
description: "Receive every status change, verify its signature, dedupe and catch up after an outage."
sidebar:
  order: 4
---

Sendgong POSTs an event to your endpoint for every status change you
subscribe to.

## Subscribe

Add an endpoint with `POST /v1/webhook-endpoints` (`url`, `eventTypes`), up
to ten. Its signing secret is returned **once**: store it. Send yourself a
test with `POST /v1/webhook-endpoints/{id}/test`.

| Event | When |
| --- | --- |
| `attempt.sent`, `attempt.delivered`, `attempt.read`, `attempt.failed` | an attempt on one channel moves on |
| `message.delivered`, `message.failed` | the message is final |
| `channel.bound`, `channel.unbound` | a Telegram chat binds or unbinds |
| `inbound.received` | a customer replied on WhatsApp |
| `template.updated` | a WhatsApp template's status changed |
| `payment.*` | a payment event |

## Verify every delivery

Each request carries `X-Webhook-Timestamp` (unix seconds) and
`X-Webhook-Signature`: hex HMAC-SHA256 of `{timestamp}.{raw body}` with your
secret. Verify the **raw** body before parsing it, and refuse a timestamp more
than five minutes away. The SDKs do it:

```ts
import { verifyWebhook } from "@sendgong/sdk"

const { event, id } = await verifyWebhook(rawBody, request.headers, process.env.SENDGONG_WEBHOOK_SECRET)
```

```go
v, err := sendgong.VerifyWebhook(body, r.Header, os.Getenv("SENDGONG_WEBHOOK_SECRET"))
if err != nil {
	http.Error(w, "invalid signature", http.StatusBadRequest)
	return
}
```

Only the timestamp and the body are signed. The SDKs take the event's id and
type from the signed body and refuse headers that disagree with it, which
would mean a captured delivery is being replayed.

## Dedupe and order

Delivery is **at least once and unordered**. Dedupe on the event id (`id`
from the SDKs, the same on every retry), and use each event's `sequence` to
ignore an older state arriving late.

## Retries

Answer `2xx` within 10 seconds. Network errors, `408`, `429`, `5xx` and
redirects are retried after 10 s, 30 s, 2 min, 10 min, 30 min, 1 h, then
hourly, for 24 hours. Any other `4xx` stops at once. Redrive a failed
delivery with `POST /v1/webhook/deliveries/{id}/replay`.

## Catch up

`GET /v1/webhook-events?after={id}` lists the last seven days of events,
oldest first, whatever happened to their deliveries. After an outage, pass the
last `X-Webhook-Id` you processed as `after` and page with `nextAfter`.
