---
title: "Email"
description: "Email as a channel: senders, templates, the sent status and what is refused."
sidebar:
  order: 5
---

Email is a channel like the others. List it explicitly in `channels`:
no default order includes it.

```json
"recipient": { "ref": "cust_1", "email": "ama0@example.com" },
"channels": ["email", "sms"],
"content": { "email": { "from": "billing@yourco.example", "subject": "Invoice 42", "text": "Invoice 42 is ready." } }
```

- **From.** `from` must be an address allowed for your workspace, else `422`
  `sender_id_not_allowed`. Connect your own Resend or Brevo account in the
  portal to send from your domain.
- **Content.** `subject` one line up to 256 characters; `text` required;
  `html` optional; each body up to 512 KiB. Or use a stored template:
  `template: { name, params }` (`PUT /v1/templates/email/{name}`). No
  attachments: link to a hosted document.
- **`sent`, not `delivered`.** Mail relays report nothing after accepting a
  message. A relay acceptance ends the message `sent`, and no later channel is
  tried. Only a refusal falls back.
- **Addresses** are plain ASCII addr-specs up to 254 characters; quoted local
  parts and internationalised addresses are refused, never mangled.
