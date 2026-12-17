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

## IP allowlists

A key can be limited to the networks it is used from. In the portal, open
**API keys**, then **Allowed networks** on the key (or fill the field when you
create one). List up to 20 entries, one per line: IPv4 or IPv6 ranges in CIDR
form (`203.0.113.0/24`, `2001:db8::/48`) or single addresses (`198.51.100.7`).

- An empty list allows any network: that is the default.
- A request from elsewhere, with the right secret, is `403`
  `api_key_network_refused`. The answer never repeats the list or the address
  Sendgong saw.
- The address checked is the one Sendgong sees: the caller's own, or the one
  our edge proxy recorded. A `X-Forwarded-For` header you send yourself is
  not trusted.
- Changing the list of a live key asks you to confirm it is you, and is in the
  audit log. Rolling a key keeps its list.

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
