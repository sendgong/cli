---
title: "WhatsApp"
description: "The WhatsApp Business Platform: templates, the 24-hour window, quality and inbound messages."
sidebar:
  order: 2
---

WhatsApp through the official Business Platform, from your own number.

```json
"content": {
  "whatsapp": {
    "template": { "name": "order_shipped", "language": "en", "params": { "body": ["1042"] } },
    "text": "Your order 1042 has shipped."
  }
}
```

- **Templates.** Outside a conversation WhatsApp allows only approved
  templates. Create them with `POST /v1/templates/whatsapp` (Meta reviews them)
  and list their status with `GET /v1/templates/whatsapp`. A send naming an
  unknown or unapproved template is `422` `template_unavailable`; a template
  paused later is skipped and the next channel is tried.
- **The 24-hour window.** Free text is allowed only within 24 hours of the
  recipient's last message to you. With both `template` and `text`, Sendgong
  uses the text inside the window and the template outside it.
- **Quality.** `GET /v1/channels` shows your number's quality rating and
  messaging tier. At a red rating or a full tier, marketing messages skip
  WhatsApp.
- **Inbound.** A customer's reply arrives as an `inbound.received` webhook;
  read it and its media with `GET /v1/inbound-messages/{id}` for 30 days.
