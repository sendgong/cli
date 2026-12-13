---
title: "Changelog"
description: "API versions and notable changes."
---

## 2026-12-13

Within API version 2026-12-11.

- **Sendgong**: the API is `https://api.sendgong.com`, keys start `sg_` and
  the version header is `Sendgong-Version`. The notify-me era host
  (`api.notify.sys.codeinsyt.com`), `nm_` keys and the `Notify-Version`
  header no longer work: point clients at the new host with an `sg_` key.
- **Broadcasts**: `POST /v1/broadcasts` sends one message to up to 10,000
  people from a list (`POST /v1/recipient-lists`) or your contacts. Sendgong
  previews, prices and schedules it, sends it in the background, stops when
  credit runs out and resumes where it stopped, and reports each recipient's
  outcome ([Broadcasts](/guides/broadcasts/)).
- **Removed: audience sends** (`audience-sends`). Broadcasts replace them: send to a contacts
  audience with `source.audience`. Past audience sends are now broadcasts.
- **Webhook endpoint health**: `GET /v1/webhook-endpoints` gives each
  endpoint a `health` block for the last 24 hours: deliveries succeeded,
  waiting, retrying and failed, the last success and failure, the latest
  error, and `failing`.
- **SDKs 0.4.0** (Go and Python): broadcasts helpers that upload a long list in
  parts, preview, start, follow, cancel and resume.

## 2026-12-12

Additions within API version 2026-12-11; nothing existing changed.

- **SDKs published** (0.1.0): `@sendgong/sdk` on npm and JSR,
  `sendgong` on PyPI and `github.com/sendgong/sendgong-go`
  ([SDKs](/sdks/typescript/)).
- **Python SDK** (`sendgong`): sync and async clients, passing the same
  conformance suite as TypeScript and Go ([Python](/sdks/python/)).
- **`sendgong` CLI**: sign in from a terminal, send test messages, tail your
  request log and forward test-mode webhook events to your machine
  ([CLI](/sdks/cli/)).
- **Request logs**: `GET /v1/request-logs` and **Developers › Request logs**
  show every request your keys made in the last 30 days
  ([Request logs](/guides/request-logs/)).
- **Supabase**: send Supabase Auth's SMS codes and emails through Sendgong,
  and message people when a row changes ([Supabase](/guides/supabase/)).
- **AI agents**: `/llms.txt`, every page as Markdown, an agent skill, and
  `sendgong mcp`, an MCP server for using a workspace from an agent
  ([AI agents](/guides/ai-agents/)).
- **Sender IDs**: once we accept a request we register it with the mobile
  networks for you, and it goes live as soon as one approves. Requests show
  a new `registering` state and a `networks` summary of how many have
  approved. An optional `otpUrl` names where one-time codes are used, which
  some networks require before they carry codes.
- **Background batches**: `POST /v1/outbound-batch-jobs` takes the same 1 to
  1,000 items as `POST /v1/outbound-messages/batch` but answers at once;
  `GET /v1/outbound-batch-jobs/{id}` reports how many are handed over and
  each item's result as it lands. The portal's Send page now uses it, so its
  progress bar moves while a large send is accepted. Batches are also
  accepted about twice as fast.

## 2026-12-11 (current API version)

The first dated version. Keys created from now on are pinned to it; send
`Sendgong-Version` to choose one per request ([Keys, scopes and versions](/start/authentication/)).

- The public OpenAPI document (`/openapi.json`) describes exactly the
  developer API, with examples.
- TypeScript and Go SDKs, sharing one conformance suite.
