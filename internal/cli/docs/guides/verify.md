---
title: "Verify"
description: "Send a one-time code along WhatsApp, SMS and Telegram with fallback, check it, and stop abuse with built-in fraud controls."
sidebar:
  order: 7
---

Verify sends a code to a phone number along a chain of channels, falls back
when one fails, and checks the code the person types. Sendgong makes the code
and keeps only a keyed hash of it: it is never returned to you or stored.

```sh
curl https://api.sendgong.com/v1/verifications \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  -H "Idempotency-Key: signup-1042" \
  -d '{"to": "+233200000007", "channels": ["whatsapp", "sms"], "appName": "Kente Pay"}'
# 201 {"id": "…", "status": "pending", "to": "+233•••••••07", "country": "GH",
#      "channels": ["whatsapp", "sms"], "attemptsLeft": 5, "messageId": "…", "expiresAt": "…", "deduplicated": false}

curl https://api.sendgong.com/v1/verifications/{id}/check \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  -d '{"code": "482913"}'
# 200 {"id": "…", "status": "approved", "valid": true, "reason": "approved", "attemptsLeft": 5}
```

## Start

`POST /v1/verifications` takes:

| Field | Default | |
| --- | --- | --- |
| `to` | | E.164, or national in your account's region |
| `channels` | your settings' chain | `whatsapp`, `sms`, `telegram`, tried in order |
| `codeLength` | 6 | 4 to 10 digits |
| `ttlSeconds` | 600 | 60 to 1800 |
| `locale` | `en` | `en` or `fr`, for the SMS and Telegram text |
| `appName` | your settings' | written into the text: "Your Kente Pay code is …" |
| `recipientRef` | the number's own | one of your recipients, as it is (see below); Telegram reaches only one that linked a chat |

The code goes as one authentication message on the priority lane, so the
outbound router's [fallback](/guides/fallback/) moves it along the chain:
`+233200000007` in test mode shows WhatsApp refusing and SMS delivering.
`messageId` is that message (`GET /v1/outbound-messages/{id}`).

A verification never changes your recipients' contact data. With
`recipientRef`, the recipient must exist, and an SMS or WhatsApp address it
holds must be `to`, not another number (`422` `validation_failed`). An
address the router skips (marked invalid, unbound) is no refusal: the code
goes on along the chain. At least one channel of the chain must be able to
reach the recipient (`422` `verification_channel_unavailable`).

The recipient's address is read when each attempt is sent, not at start: if
you change the recipient's phone while the code is still moving along the
chain, the next attempt goes to the new number.

A channel you name that cannot carry a code (no SMS sender id, no WhatsApp
template in the settings) is `422` `verification_channel_unavailable`, never
silently dropped. Left to the settings' chain, such a channel is skipped.

**Idempotency-Key** makes a start safe to retry: the same key and request
answer the first verification (`200`, `deduplicated: true`) without sending
another code, even if your settings changed in between; the same key with another request is `409`
`idempotency_key_conflict`. Derive it from what the code is for
(`signup-1042`). The SDKs retry a start only when it has one.

## Check

`POST /v1/verifications/{id}/check` answers `200` for every outcome, so a
caller cannot tell the cases apart by status:

| `reason` | `valid` | |
| --- | --- | --- |
| `approved` | true | the right code: the verification is approved |
| `incorrect` | false | a wrong code: one of five attempts spent |
| `max_attempts` | false | the fifth wrong code, a check after it, or any check once the number is over its bad-code ceiling |
| `expired` | false | past `expiresAt` |
| `cancelled` | false | cancelled |
| `already_approved` | false | a repeat of a check that approved |

Checks of one verification are serialised: two racing right codes approve
once. Approving or settling stops the message's remaining fallback.

`GET /v1/verifications/{id}` reads one (past its lifetime it reads
`expired`); `POST /v1/verifications/{id}/cancel` cancels a pending one
(cancelling twice is harmless; a settled one is `409`
`verification_not_pending`).

## Fraud controls

Checked before anything is sent; a refusal sends nothing and costs nothing.
The limits count per fixed window (a 30-second window, an hour, a UTC day),
not over a sliding one, and each `429` carries `Retry-After`: the time
until its window ends.

| Code | Status | When |
| --- | --- | --- |
| `verification_country_not_allowed` | `403` | the number's country is not in `allowedCountries` |
| `verification_resend_cooldown` | `429` | a code already went to the number in this 30-second window |
| `verification_number_velocity` | `429` | 5 codes already went to the number in this hourly window |
| `verification_tenant_velocity` | `429` | `maxPerHour` (default 1,000) already started in this hourly window |
| `verification_bad_code_ceiling` | `429` | 10 wrong codes already tried for the number in this UTC day |

The bad-code ceiling also holds at check: once it is reached, a check ends
the verification as `max_attempts` without judging the code.

## Settings

`GET /v1/verify-settings` and `PUT /v1/verify-settings` (the PUT needs
`channels:manage`):

```json
{
  "allowedCountries": ["GH"],
  "channels": ["whatsapp", "sms"],
  "appName": "Kente Pay",
  "smsSenderId": "KentePay",
  "whatsappTemplate": { "name": "login_code", "language": "en" },
  "maxPerHour": 1000
}
```

`allowedCountries` starts as your account's home country only. WhatsApp
needs an approved, synced **authentication** template; without one it is left
out of the chain.

## Webhooks

Subscribe an endpoint to `verification.approved`, `verification.expired` and
`verification.failed` (five wrong codes). The data carries
`verificationId`, `status`, `attempts`, `channels`, the `channel` that
carried the code, `createdAt` and `settledAt`, never the number or the code.

## Keys

A key needs `verify:manage`. Another workspace's verification is `404`, and
a test key never sees a live verification. One-time passcodes
(`/v1/otp/send`) carry on unchanged: see [One-time passcodes](/guides/otp/).
