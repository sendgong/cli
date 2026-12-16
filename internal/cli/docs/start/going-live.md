---
title: "Going live"
description: "Apply for live sending, register sender IDs and switch to a live key."
sidebar:
  order: 5
---

Test mode needs no approval. Sending to real people does: carriers and
WhatsApp require that we know who is sending.

1. **Apply.** In the portal, **Go live** collects your business details
   (`GET`/`PUT /v1/go-live`). Documents such as your registration
   certificate are optional but speed the review up; we ask if we need one. The workspace owner submits it
   (`POST /v1/go-live/submit`) after a passkey check.
2. **Sender IDs.** SMS goes out under an alphanumeric sender ID registered
   with the networks. Ask for one with `POST /v1/sender-id-requests`; answer
   any request for changes with `…/revise`. A send naming a sender ID that is
   not approved is `422` `sender_id_not_allowed`.
3. **Channels.** Connect WhatsApp, a linked WhatsApp number, a Telegram bot or
   an email sender as you need them: see [Channels](/channels/sms/).
   `GET /v1/channels` shows what your account can send on and why.
4. **Fund it.** Live sends draw on your balances (`GET /v1/account`).
5. **Swap the key.** Create an `sg_live_` key and deploy it. Nothing else changes.
