---
title: "Introduction"
description: "What Sendgong does and the ideas the rest of these docs build on."
sidebar:
  order: 1
---

Sendgong sends transactional and marketing messages to your customers over
**SMS, WhatsApp, WhatsApp on a linked device, Telegram and email** through one
HTTP API. You describe the message once, list the channels in the order you
prefer, and Sendgong tries them in turn until one delivers or the message
expires.

## The ideas

- **A message is one intent for one recipient.** `POST /v1/outbound-messages`
  takes a recipient, a category, the channels to try and the content for each.
  It answers `202` at once; delivery happens in the background.
- **Attempts.** Each channel tried is an *attempt* with its own status, receipt
  and cost. A message ends `delivered`, `sent` (email: the relay accepted it),
  `failed`, `expired` or `cancelled`.
- **Recipients have your reference.** `recipient.ref` is your id for the
  person (never a phone number or email). Sendgong remembers their addresses,
  so later messages can name the ref alone.
- **Categories** (`authentication`, `utility`, `marketing`) choose the default
  channel order, timeouts and lifetime when you leave them out.
- **Everything is tenant-scoped.** A key belongs to one workspace; another
  workspace's ids answer `404`.
- **Money is explicit.** Each attempt is priced, held when it starts and
  captured when the provider accepts it. `GET /v1/account` shows your balances.

## Where to go next

1. [Quickstart](/start/quickstart/): a first message in a few minutes.
2. [Test mode](/start/test-mode/): every outcome, without sending anything.
3. [Webhooks](/guides/webhooks/): learn what happened to each message.
4. [Going live](/start/going-live/): sender IDs, documents and live keys.
5. [SDKs](/sdks/typescript/) for TypeScript, Go and Python, and the
   [CLI](/sdks/cli/) for your terminal.
6. [Supabase](/guides/supabase/): send Supabase Auth's codes and emails.
