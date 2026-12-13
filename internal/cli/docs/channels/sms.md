---
title: "SMS"
description: "Sender IDs, message length, delivery receipts and personalised bulk SMS."
sidebar:
  order: 1
---

SMS reaches every phone. Sendgong routes it across several networks'
gateways and reports delivery where the network does.

```json
"content": { "sms": { "senderId": "YourSender", "text": "Your code is ready." } }
```

- **Sender ID.** `senderId` must be one approved for your workspace
  ([Going live](/start/going-live/)), else `422` `sender_id_not_allowed`.
- **Length.** `text` up to 1,600 characters. Long texts go as several parts,
  each charged. GSM-7 fits 160 characters in one part (153 per part when
  split); any other character (an emoji, a curly quote) switches to UCS-2: 70,
  or 67 per part.
- **Numbers.** Write numbers in international form (`+233…`). Local forms
  are read with your workspace's default region.
- **Receipts.** A `delivered` receipt closes the attempt. Some networks never
  send one; an attempt still unresolved closes `expired` after 7 days.
- **Funding.** When SMS is the first channel and your SMS balance cannot cover
  it, the send is refused at once: `402` `insufficient_balance`. A later
  SMS step short of funds is skipped.

## Bulk and personalised SMS

`POST /v1/sms` sends one text to many numbers in a batch;
`POST /v1/sms/personalised` sends each recipient their own text, with your
`ref` per row echoed on every status. Both take a `clientRef` (or an
`Idempotency-Key`) to make a retry safe. For one message to a whole list or
to your contacts, personalised and scheduled by Sendgong, see
`POST /v1/broadcasts`.
