---
title: "Changelog"
description: "API versions and notable changes."
---

## Unreleased

Additions within API version 2026-12-11; nothing existing changed. Push and
the in-app inbox are off until switched on for the API you call (until then,
`422` `channel_unavailable`), and neither is billed in this release.

- **Delivery reports**: `/v1/reports` makes a PDF and an Excel workbook of
  how every message of a period (up to 93 days, optionally one channel,
  status, kind or broadcast) fared, in the background, kept 7 days; files
  stream from `/v1/reports/{id}/files/{pdf|xlsx}`. Needs `messages:read` and
  `billing:manage`. SDKs: `reports.create`, `get`, `list`, `wait` and
  `download` (streamed, so a large workbook never sits in memory).
- **Contact groups**: named groups at `/v1/contact-groups` (a group is a
  named tag, so `tags` keeps working), with members added or taken out by
  refs or by audience. Audiences take `include` and `exclude` lists of
  groups and smart groups, and `match` (`all` or `any`) for their
  conditions; smart groups (segments) take `match` too. A contact can now be
  in 50 groups (was 20). New codes `contact_group_invalid`,
  `contact_group_limit` and `contact_group_in_use`
  ([Contact groups](/guides/groups/)).
- **Push notifications**: a `push` channel through your own Firebase (FCM)
  and Apple (APNs) keys, saved at `/v1/push/credentials` (scope
  `channels:manage`), to the devices your backend registers at
  `/v1/push/devices` (a new scope, `push:manage`; at most 10 per contact).
  An accepted push ends the message `sent`. Tokens a provider reports gone
  are forgotten automatically; set-up mistakes (wrong project, environment
  or bundle id) fail the step `provider_rejected` and fall back instead. Webhooks `push.device.invalidated` and
  `push.credentials.invalid` ([Push notifications](/guides/push/)).
- **In-app inbox**: an `inapp` channel that keeps messages in each contact's
  inbox (`delivered` once written). Your backend mints a short-lived
  subscriber token (`POST /v1/inapp/tokens`, a new scope `inapp:manage`);
  your app reads `/v1/inapp/feed`, follows it live by server-sent events and
  marks items read. Webhook `inapp.message.read`. Sensitive and
  authentication messages cannot use it ([In-app inbox](/guides/inapp-inbox/)).
- **Channel switches and lists**: `/v1/channel-settings` lists `push` and
  `inapp` once offered, and `PUT /v1/channel-settings/push` and `/inapp`
  switch them like any channel. The channel views and the messages filter
  (`GET /v1/outbound-messages?channel=`) declare both values.
- **Who may change push keys**: saving or removing a key and the sensitive
  opt-in take `channels:manage`; in the portal, an owner or admin who
  confirms with a passkey (developers can read the keys). The
  `/v1/inapp/feed` routes take subscriber tokens only: an API key gets
  `403` `subscriber_token_required`, before any gate or input check.
- **Push: sensitive messages** are refused by default: a sensitive or
  `authentication` message with `content.push` answers `422`
  `validation_failed`, because a notification shows on a lock screen. Turn
  it on with `PUT /v1/push/settings` `{"allowSensitive": true}`
  (`channels:manage`, audited); `GET /v1/push/credentials` shows it. Turned
  off again, a queued message skips its push step
  ([Sensitive messages](/guides/push/#sensitive-messages)).
- **Push limits and dead tokens**: the notification as Firebase and Apple
  receive it (`title`, `body`, `data`, `imageUrl`, JSON escaping
  included) must fit in 4,096 bytes, replacing the 3,500-byte estimate.
  `data` keys starting `google` or `gcm` (any case) are refused, as are
  `aps…`, `from`, `notification`, `message_type` and `collapse_key`. A
  Firebase `404` without `UNREGISTERED` is a set-up problem: the step fails
  over and no device is forgotten. An Apple `410` keeps a device registered
  or seen after the time Apple gives.
- **Inbox pacing**: feed and unread-count reads are paced per contact (30 at
  once, then one every two seconds; `429` with `Retry-After`). Each
  workspace may hold the larger of 50 streams and an equal share of a
  server's 2,000 (`503` with `Retry-After` past it). A quiet stream checks
  less often (3 s backing off to 30 s).
- **A contact's devices and inbox**: `GET /v1/contacts/{ref}/inapp-items`
  (`inapp:manage`, cursor paged) shows a contact's inbox without marking
  anything read; `GET /v1/push/devices` now also takes `contacts:read`.
  The portal shows both in a contact's drawer, and portal members can now
  remove a device (`push:manage`, audited)
  ([In-app inbox](/guides/inapp-inbox/#see-a-contacts-inbox)).
- **Fallback**: chains such as `["push", "inapp", "sms"]`. A send's (and a
  broadcast's) `channels` now takes up to seven channels, up from five.
- **Your own mNotify account**: alongside Arkesel, a workspace can send its
  live SMS through its own mNotify account (Settings › Senders › SMS). A
  workspace has one own SMS account. mNotify delivery reports are fetched
  with the workspace's own key. Own SMS accounts are by invitation: ask
  Sendgong support to turn them on for your workspace.
- **Own SMS account fee**: live SMS sent through your own Arkesel, mNotify or
  Moolre account now costs a small Sendgong platform fee per SMS part, taken from
  your SMS credit; you pay your provider for the message itself. The
  `GET /v1/account/prices` response carries it as `smsAccountFee` once own
  SMS accounts are on for your workspace.
- **Your own Moolre account**: a workspace can also send its live SMS
  through its own Moolre SMS service (Settings › Senders › SMS), with the
  same platform fee per SMS part. Its delivery reports are fetched with the
  workspace's own key. Moolre sends to Ghanaian numbers only.
- **SDKs 0.8.0**: own sending domains as `domains` (`create`, `list`,
  `iterate`, `get`, `verify`, `delete`; Go `Domains`) and
  `emailSending` for `/v1/email-sending`, the `email.domain.verified` and
  `email.domain.failed` webhook types, and models regenerated for media on
  WhatsApp, Telegram and email, people named by ref in an audience, and the
  email channel's `fromDomains`, in TypeScript, Go and Python; the CLI
  0.8.0 builds on the Go SDK 0.8.0.
- **SDKs 0.7.0**: the account block list as `suppressions`
  (`list`, `iterate`, `add`, `remove` by channel; Go `Suppressions`),
  `verifications.list` and `iterate` (newest first), and `broadcasts.stats`
  (Go `Broadcasts.Stats`) in TypeScript, Go and Python; the price list's
  `smsAccountFee` in the generated models.
- **SDKs** (unreleased): `pushDevices`, `pushCredentials` (with
  `setSettings` / `SetSettings` / `set_settings` for `allowSensitive`) and
  `inapp.mintToken` in TypeScript, Go and Python, a `Subscriber` for reading the
  inbox, and the `<sendgong-inbox>` web component (`@sendgong/sdk/inbox`;
  English and French, right to left).
- **Lists by ref for push and the inbox**: with `push` or `inapp` in a
  broadcast's chain, an uploaded row may carry only a `ref` (rows with the
  same `ref` and no address are one person). A phone-only row is no longer
  counted as reachable on push or the inbox alone: it is skipped
  `no_address` at the preview instead of after the send.

## 2026-12-14

Additions within API version 2026-12-11; nothing existing changed.

### The API contract

- **Errors**: every error now carries a `code` (a specific one, or the
  status's generic one such as `validation_failed` or `rate_limited`) and
  a `requestId`. Every code is listed, with its status and what to do, in
  [error codes](/reference/error-codes/). A `401` carries a
  `WWW-Authenticate` challenge.
- **`Idempotency-Key` on every `POST`**: the first answer is kept for 24
  hours and replayed with `Idempotent-Replayed: true`
  ([idempotency](/guides/idempotency/)).
- **Rate limits**: 100 requests per key in a burst, 50 a second, reported
  in `RateLimit-Policy` and `RateLimit` headers; past it `429`
  `rate_limited` with `Retry-After` ([rate limits](/reference/rate-limits/)).
- **Pagination**: every list takes `cursor` and returns `nextCursor`
  ([pagination](/reference/pagination/)). The older names (`before`,
  `after`, `next`, `nextBefore`, `nextAfter`) still work and are
  deprecated. `GET /v1/webhook/deliveries` now returns its next page; it
  never did.
- **Deprecated**, still working, answering with a `Deprecation` header:
  `/v1/webhook` and `/v1/webhook/rotate-secret` (use webhook endpoints)
  and `/v1/account/legacy-ledger` ([versions and deprecation](/reference/versioning/)).
- **OpenAPI document**: only what an API key can call; shared error
  responses on every operation; a `webhooks` section with every event's
  payload ([webhook events](/reference/webhook-events/)); `POST /v1/media`
  documented; descriptions, bounds and examples on every operation. Request
  schemas now state the limits the API already enforced (text lengths, list
  sizes); `channels` on fallback defaults accepts all five channels, as the
  API always did.
- **Fixes to answers that did not match their schema**: an inbound message
  without media or a reply now leaves `media` and `replyTo` out instead of
  sending `null`, and `replyTo.messageId` is filled in for WhatsApp replies;
  a billing-journal entry without a message leaves `messageId` out instead
  of an all-zero id; a contact's opt-out `source` can be `link` (an opt-out
  link in a message); the linked-WhatsApp risk notice names the language it
  was actually served in.
- **Codes on refusals that had none or the wrong one**: `/v1/email` and
  `/v1/whatsapp` answer a reused `clientRef` with `409`
  `client_ref_conflict`, a retry across test and live mode with
  `sandbox_mode_changed`, and resuming a broadcast whose pay links would
  expire is `409` `broadcast_pay_links_expiring` (was
  `validation_failed`).
- `Idempotency-Key` records belong to the API key that sent them, so a
  replay only ever reaches the credential whose scopes allowed the first
  run. Operations that answer with a secret (creating a webhook endpoint,
  rotating a signing secret) no longer take the generic key, so no copy of
  the secret is kept.
- `POST /v1/media` now counts against the key's rate limit, honours
  `Sendgong-Version` and refuses portal sessions (`403`
  `member_not_allowed`), like every other operation not opened to them.

- **Verify**: `POST /v1/verifications` sends a one-time code along WhatsApp,
  SMS and Telegram with fallback on the priority lane; `POST
  /v1/verifications/{id}/check` checks it. Country allow-list, resend
  cooldown, per-number and per-account velocity and a bad-code ceiling refuse
  abuse before anything is sent. Webhooks `verification.approved`,
  `verification.expired` and `verification.failed`; settings at
  `/v1/verify-settings`; a new scope, `verify:manage`
  ([Verify](/guides/verify/)). `/v1/otp/send` and `/v1/otp/verify` are
  unchanged.
- **Inbox**: `/v1/conversations` threads what people send on WhatsApp
  (through Meta or a linked number) and Telegram into conversations you can
  read, reply to, assign, close and reopen, live over server-sent events. Free
  replies on WhatsApp through Meta respect the 24-hour window and answer
  `409` `whatsapp_window_closed` outside it. A reply goes only to the
  number or chat that wrote, through a recipient of the conversation's own
  on WhatsApp, honouring opt-outs (`409` `conversation_unreachable` once that
  number, bot or chat is no longer connected, or WhatsApp refused the
  number). Refs of those recipients are reserved (`409`
  `recipient_ref_reserved`). New scopes
  `conversations:read` and `conversations:manage`, and events
  `conversation.opened`, `.reopened`, `.closed` and `.assigned`
  ([Inbox](/guides/inbox/)).
- **`inbound.received`** now also fires for Telegram and linked WhatsApp
  numbers, with `channel` `telegram` or `whatsapp_unofficial`.
  Conversations show the person's WhatsApp or Telegram profile name
  (`contactName`).
- **SDKs**: `verifications` and `conversations` in TypeScript, Go and Python (unreleased).
- **SMS delivery**: international SMS now always goes through a provider
  that delivers abroad. Sendgong can also pick the SMS provider per
  destination network from recent delivery reports, provider health and
  credit, moving traffic away from a provider that stops delivering; this is
  being switched on gradually. Messages keep the sender ID you registered:
  only providers that approved it are used. No API change.
- **Pay links**: ask for a payment into your own Paystack account (mobile
  money or card). `payLink` on `POST /v1/outbound-messages` puts a short
  link where the text says `{{pay_link}}`; `/v1/pay-links` creates, lists,
  reads and cancels links. A link is paid only once Paystack's verify call
  confirms it; webhooks `payment_link.paid`, `payment_link.expired`,
  `payment_link.failed` and `payment_link.mismatch` (Paystack's evidence did
  not match the link, which then stops opening the checkout); a new scope, `paylinks:manage`. Owners and admins
  connect the Paystack key in the portal ([Pay links](/guides/pay-links/)).
  SDKs: `payLinks` in TypeScript, Go and Python (unreleased).
- **Broadcast pay links**: `payLink` on `POST /v1/broadcasts` gives each
  recipient a link of their own, for one amount or each recipient's from a
  list column or contact field; `GET /v1/pay-links?broadcastId=`, and
  `broadcastId` on links and their webhooks. A broadcast whose Paystack
  account is disconnected stops (`paylinks_not_connected`) and resumes;
  cancelling it cancels its unsent recipients' links
  ([Pay links](/guides/pay-links/#in-a-broadcast)).

## 2026-12-13

Within API version 2026-12-11.

- **notify-me is now Sendgong.** The API answers at `https://api.sendgong.com`,
  the portal at `app.sendgong.com` and these docs at `docs.sendgong.com`.
  New API keys start `sg_test_` or `sg_live_`; keys you already have keep
  working, and so does the old API host until you move. Send the
  `Sendgong-Version` header to pin a version. The SDKs are now
  `@sendgong/sdk` and `@sendgong/supabase` (npm and JSR), `sendgong`
  (PyPI), `github.com/sendgong/sendgong-go` and the `sendgong` CLI.
  Passkeys belong to a site, so add a new one on `app.sendgong.com` after
  signing in with an emailed code.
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
