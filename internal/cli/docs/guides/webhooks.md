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
| `inbound.received` | a customer wrote on WhatsApp or Telegram ([Inbox](/guides/inbox/)) |
| `channel.*`, `conversation.*`, `template.*`, `verification.*`, `payment.*`, `payment_link.*` | see the full list |
| `account.balance_low` | a channel's balance fell below your low-balance warning level ([Pricing](/pricing/#low-balance-warning)) |
| `push.*`, `inapp.*` | a push token died or a provider refused your push key ([Push](/guides/push/)); a contact first read an in-app item ([In-app inbox](/guides/inapp-inbox/)) |

[Webhook events](/reference/webhook-events/) lists every event with its
payload, field by field. The [API reference](/api/) and the OpenAPI document
(`webhooks`) carry the same schemas for code generators.

## Verify every delivery

Each request carries `X-Webhook-Timestamp` (unix seconds) and
`X-Webhook-Signature`: hex HMAC-SHA256 of `{timestamp}.{raw body}` with your
secret. Verify the **raw** body before parsing it, and refuse a timestamp more
than five minutes away. The SDKs do it:

```ts
import { verifyWebhook } from "@sendgong/sdk"

const secret = process.env.SENDGONG_WEBHOOK_SECRET
if (!secret) throw new Error("SENDGONG_WEBHOOK_SECRET is not set")
const { event, id } = await verifyWebhook(rawBody, request.headers, secret)
```

```python
import os

from sendgong import verify_webhook

hook = verify_webhook(raw_body, request.headers, os.environ["SENDGONG_WEBHOOK_SECRET"])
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

`GET /v1/webhook-events?cursor={id}` lists the last seven days of events,
oldest first, whatever happened to their deliveries. After an outage, pass the
last `X-Webhook-Id` you processed as `cursor` and page with `nextCursor`
([pagination](/reference/pagination/)).
