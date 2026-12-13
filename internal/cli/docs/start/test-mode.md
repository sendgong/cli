---
title: "Test mode"
description: "Simulated sends, synthetic addresses with known outcomes, and free test credit."
sidebar:
  order: 3
---

A key that starts with `sg_test_` works in **test mode**. Everything runs for
real (validation, routing, fallback, billing, statuses and webhooks) except
that nothing reaches a carrier, WhatsApp, Telegram or a mail server.

## Synthetic addresses

Test mode accepts only reserved addresses; anything else is `422`
`sandbox_address_required`. `GET /v1/test-addresses` lists them by outcome.

| Channel | Address |
| --- | --- |
| SMS, WhatsApp | `+23320000000d` |
| Email | `…d@example.com`, `example.net`, `example.org` |
| Telegram | chat ids `-100…d` |

The **last digit** `d` picks the outcome:

| Digit | Outcome |
| --- | --- |
| `0`, `5`, `8`, `9` | delivered (a delivery receipt follows) |
| `1` | failed: refused at submit |
| `2` | accepted, never reported: the attempt times out |
| `3` | outcome unknown (`submission_unknown`): see `fallback.onAmbiguous` |
| `4` | rate limited: retried, then failed |
| `6` | WhatsApp times out; other channels deliver |
| `7` | WhatsApp refuses; other channels deliver |

So `+233200000006` with `channels: ["whatsapp", "sms"]` shows a whole
fallback: a WhatsApp attempt that times out, then an SMS that delivers.

## Test credit

Test sends are paid from test credit, so balance errors (`402
insufficient_balance`) behave as they will live. `POST /v1/account/test-credit`
tops it back up.

## Moving to live

Live keys (`sg_live_`) exist once your workspace is approved:
[Going live](/start/going-live/). Your code does not change; only the key does.
