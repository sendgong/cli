---
title: "Telegram"
description: "Your own bot, deep links that bind a chat to a recipient, and opt-out."
sidebar:
  order: 4
---

Telegram messages come from your workspace's own bot. A chat is bound to a
recipient only by the recipient opening a link: you can never set someone's
Telegram address yourself.

1. **Issue a link** for a recipient: `POST /v1/telegram/link-tokens` with
   `recipientRef` (and optionally `ttlSeconds`, 300–604,800, and a
   `displayHint` such as a masked email). The answer's `deepLink` is shown
   once: give it to that person only (a button in your app, a QR code).
2. **They tap Start** in Telegram. The chat is bound and you receive
   `channel.bound`. If the chat already belongs to another of your recipients,
   the bot asks them to confirm first.
3. **Send** with `"content": { "telegram": { "text": "…" } }`
   (`parseMode` `none`, `MarkdownV2` or `HTML`).

`/stop` or blocking the bot unbinds the chat (`channel.unbound`), and later
Telegram steps are skipped. Ten links per recipient per ten minutes; more is
`429` `telegram_link_rate_limited`. No bot connected: `409` `telegram_not_configured`.
