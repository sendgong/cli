---
title: "Why a message failed"
description: "The failure detail on every attempt, what to do about each one, and SMS delivery rates per mobile network."
sidebar:
  order: 2
---

Every attempt that did not deliver carries a `failureReason` (the reason the
router acted on: `delivery_failed`, `provider_rejected`, `opted_out`…).
When the provider's own code tells us more, the attempt also carries a
`failureDetail` and a `failureHint`: a finer reason that is safe to show
your customers, and what to do about it. They appear on
`GET /v1/outbound-messages/{id}`, in `attempt.failed` webhooks, on the
portal's message page and in the Excel delivery report. The provider's raw
report is never exposed.

`failureHint` is English and its wording may change: branch on
`failureDetail`.

| `failureDetail` | What happened | What to do |
| --- | --- | --- |
| `recipient_dnd` | The recipient opted out or blocked you. | Don't resend. The recipient has to opt back in first. |
| `invalid_number` | The number or address is not valid for the channel. | Check it (for example `+233200000001`) and send again. |
| `sender_id_not_registered` | No SMS network has approved the sender ID yet. | Register it in the portal (Settings › Senders), or send from an approved one. |
| `insufficient_route` | Networks approved the sender ID, but none of them reach this number. | Register the sender ID with more networks, or contact support. |
| `network_blocked` | The network blocked the SMS (`PROHIBITED`), usually a sender ID it has not whitelisted or text its filters refused. | Check the sender ID is approved on that network, avoid short links, then resend. |
| `network_rejected` | The network or gateway refused the SMS (`REJECTED`). | Check the number and the sender ID; contact support if it keeps happening. |
| `recipient_unreachable` | The phone was off, out of coverage, or the number is out of service. | Confirm the number, or try another channel. |
| `network_expired` | The network gave up after its retry period (`EXPIRED`). | Send again later, or try another channel. |
| `unknown` | The provider gave no reason we recognise. | Check the number and send again; contact support with the message ID if it keeps failing. |

`failureDetail` is absent while nothing has failed, and when
`failureReason` already says all there is (for example
`insufficient_balance` or `expired`).

```json
{
  "seq": 1, "channel": "sms", "status": "failed",
  "failureReason": "delivery_failed", "providerErrorCode": "PROHIBITED",
  "failureDetail": "network_blocked",
  "failureHint": "The mobile network blocked this message, usually because it has not whitelisted your sender ID or its filters refused the text. Check the sender ID is approved and avoid short links, then resend."
}
```

## Delivery by mobile network

`GET /v1/usage/networks?from=2026-11-14&to=2026-12-13` counts your SMS per
Ghana network, read from each number's prefix: `mtn` (024, 025, 053, 054,
055, 059), `telecel` (020, 050), `at` (026, 027, 056, 057) and `other`
(every other number, foreign ones included). Each network has `sent`,
`delivered`, `failed` and `deliveryRate` (delivered out of sent, absent
when nothing was sent). Ranges run up to 92 days (default: the last 30), by
the UTC day each message was accepted; the figures refresh every 10 minutes.
A number moved to another network still counts under the one that issued
it. The portal shows the same figures under Insights.

```json
{
  "from": "2026-11-14", "to": "2026-12-13",
  "items": [
    { "network": "mtn", "sent": 1200, "delivered": 1146, "failed": 30, "deliveryRate": 0.955 },
    { "network": "telecel", "sent": 410, "delivered": 377, "failed": 21, "deliveryRate": 0.9195 },
    { "network": "at", "sent": 96, "delivered": 90, "failed": 4, "deliveryRate": 0.9375 },
    { "network": "other", "sent": 0, "delivered": 0, "failed": 0 }
  ]
}
```

A low rate on one network while the others are fine usually points at that
network: check your sender ID is approved there, or tell support.
