---
title: "WhatsApp (linked device)"
description: "Send from an ordinary WhatsApp number linked like WhatsApp Web, with its risks spelled out."
sidebar:
  order: 3
---

The `whatsapp_unofficial` channel sends from an ordinary WhatsApp number that
you link to Sendgong the way you link WhatsApp Web. No templates and no Meta
review: plain chat messages from a number your customers already know.

```json
"channels": ["whatsapp_unofficial", "sms"],
"content": { "whatsappUnofficial": { "text": "Hi Ama, your invoice is ready." } }
```

- **Know the risk first.** WhatsApp may restrict or ban a number that sends
  like a business from a personal account. Read the notice
  (`GET /v1/whatsapp-unofficial/risk-notice`) and accept it
  (`POST /v1/whatsapp-unofficial/risk-acknowledgements`) before connecting.
  Always list a fallback channel after it.
- **Numbers.** Connect one or more numbers with
  `POST /v1/whatsapp-unofficial/numbers`, order them with
  `PUT /v1/whatsapp-unofficial/numbers/order`, and reconnect a dropped one with
  `…/restart`. A disconnected number is skipped and fallback continues.
- **Settings.** `PUT /v1/whatsapp-unofficial/settings` with `repliedOnly: true`
  sends only to people who have messaged that number before, which lowers the
  risk of a ban.
