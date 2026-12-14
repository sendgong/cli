---
title: "Keys, scopes and versions"
description: "API keys, the scopes they carry, request ids and the Sendgong-Version header."
sidebar:
  order: 4
---

Every request carries a key: `Authorization: Bearer <api key>`.

- A missing or unknown key is `401`; a key without the route's scope is `403`.
- A key belongs to one workspace. Another workspace's ids are `404`, never `403`.
- Keys are secrets. Keep them server-side; the SDKs refuse to run in a browser
  with one. Roll a key from the portal if it leaks: the old secret stops at once.

## Scopes

| Scope | Grants |
| --- | --- |
| `messages:send` | sending, cancelling, recipients, Telegram links |
| `messages:read` | reading messages and inbound messages |
| `conversations:read` | the [inbox](/guides/inbox/): conversations and their messages, including what people wrote and their numbers or chat ids |
| `conversations:manage` | replying to, closing, reopening and assigning conversations |
| `account:read` | account, balances, channels |
| `templates:manage` | templates |
| `webhooks:manage` | webhook subscriptions, deliveries, the event log |
| `otp:send`, `otp:verify` | one-time passcodes only (they grant no messaging) |
| `paylinks:manage` | creating, reading, listing and cancelling pay links; with `messages:send`, sending a message that carries one |
| `verify:manage` | starting, checking and cancelling verifications; reading their settings |

Give each service the narrowest key it needs: a login service needs only the
OTP scopes.

## Request ids

Every answer has an `X-Request-Id`. Send your own (8–64 of `A-Z a-z 0-9 . _ : -`)
to correlate logs, or let Sendgong make one. Quote it to support.

## API versions

The API changes only additively within a version. A breaking change ships as a
new dated version, announced in the [changelog](/changelog/).

- Each key is **pinned** to the version current when it was created.
- Send `Sendgong-Version: 2026-12-11` to choose a version per request.
- The version used is echoed in the `Sendgong-Version` response header; an
  unknown one is `400` `unsupported_api_version`.

The SDKs take the version as an option (`apiVersion` in TypeScript,
`WithAPIVersion` in Go).
