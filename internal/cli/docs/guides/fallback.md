---
title: "Channel fallback"
description: "How Sendgong tries channels in order, and the settings that decide when to move on."
sidebar:
  order: 1
---

`channels` lists the channels to try, in order. Each one becomes an attempt;
when it fails, is skipped or times out, the next starts.

| Setting | Meaning |
| --- | --- |
| `channels` | up to seven of `whatsapp`, `whatsapp_unofficial`, `telegram`, `sms`, `email`, `push` and `inapp`. Omitted: the category's default order |
| `fallback.receiptTimeoutSeconds` | per channel, 10–86,400: how long to wait for a delivery receipt before moving on |
| `fallback.onAmbiguous` | `stop` or `fallback`: what an unknown submit outcome means. `fallback` risks a duplicate; `stop` risks no message |
| `expiresAt` | no attempt starts after it (at most 72 hours ahead) |

## Category defaults

| Category | Default order | Receipt timeout | Ambiguous | Lifetime |
| --- | --- | --- | --- | --- |
| `authentication` | whatsapp → telegram → sms | whatsapp 45 s | `fallback` | 10 min |
| `utility` | whatsapp → telegram → sms | whatsapp 10 min | `stop` | 24 h |
| `marketing` | whatsapp → telegram | none | `stop` | 72 h |

Change your workspace's defaults with `PUT /v1/fallback-defaults/{category}`
and switch a channel off with `PUT /v1/channel-settings/{channel}`.

## Skips

A channel is **skipped** (no charge) when it cannot be used for this
recipient: no address, a WhatsApp text outside the 24-hour window, a template
paused, a channel switched off. Every listed channel needs content; a message
with no usable channel at all is `422` `no_deliverable_channel`.

An SMS attempt is skipped with `failureReason` `no_route_for_destination`
when no SMS provider that approved your sender ID can deliver to that number
(some carry Ghanaian numbers only). Nothing is sent or charged, and the next
channel starts. On `POST /v1/sms`, such a recipient ends `failed` with
reason `no_route_for_destination` while the rest of the batch is sent.

## Price it first

`POST /v1/outbound-messages/quote` prices a send without making it.
