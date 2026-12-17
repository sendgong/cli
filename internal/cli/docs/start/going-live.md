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
   (`POST /v1/go-live/submit`) after a passkey check. We review it, usually
   within a working day: see [The review](#the-review).
2. **Sender IDs.** SMS goes out under an alphanumeric sender ID registered
   with the networks. Ask for one with `POST /v1/sender-id-requests`; answer
   any request for changes with `…/revise`. A send naming a sender ID that is
   not approved is `422` `sender_id_not_allowed`.
3. **Channels.** Connect WhatsApp, a linked WhatsApp number, a Telegram bot or
   an email sender as you need them: see [Channels](/channels/sms/).
   `GET /v1/channels` shows what your account can send on and why.
4. **Fund it.** Live sends draw on your balances (`GET /v1/account`).
5. **Swap the key.** Create an `sg_live_` key and deploy it. Nothing else changes.

## The review

We usually decide within a working day. The workspace owners get an email
with the decision, and **Go live** in the portal (`GET /v1/go-live`) shows
it with the reviewer's note:

- **Approved.** Live sending is on. Fund the channels you will use and swap
  to a live key (steps 4 and 5).
- **Changes requested.** The reviewer's note says what we need. Change your
  answers or add a document in **Go live**, then the owner submits again.- **Not approved.** The note says why, and that application is closed. If
  something was misunderstood or your business has changed, write to
  [support@sendgong.com](mailto:support@sendgong.com).

While the application is in review you can keep building in test mode.
