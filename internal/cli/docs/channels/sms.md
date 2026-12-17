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
  When the network reports a failure after the attempt expired, the attempt
  becomes `failed` with the network's code and you get `attempt.failed`;
  the message keeps its final status, and the charge stays.
- **Funding.** When SMS is the first channel and your SMS balance cannot cover
  it, the send is refused at once: `402` `insufficient_balance`. A later
  SMS step short of funds is skipped.
- **Charging.** The price is held when the message is accepted and charged
  when the network accepts the SMS. If it is rejected or fails before the
  network accepts it, the hold is released. An SMS the network accepted stays
  charged even if it is never delivered; a skipped step costs nothing. See
  [Pricing](/pricing/).

## Bulk and personalised SMS

`POST /v1/sms` sends one text to many numbers in a batch;
`POST /v1/sms/personalised` sends each recipient their own text, with your
`ref` per row echoed on every status. Both take a `clientRef` (or an
`Idempotency-Key`) to make a retry safe. For one message to a whole list or
to your contacts, personalised and scheduled by Sendgong, see
`POST /v1/broadcasts`.

These endpoints honour opt-outs and the suppression list as every other send
does. A number on your suppression list (`/v1/suppressions`), or a contact
who opted out of SMS, is not sent to and not charged: in the response and in
its status that message is `prohibited` with reason `suppressed` or
`opted_out`, and the rest of the batch goes. Authentication messages are
exempt, as on every send. When every number is blocked the send is refused:
`422` `recipient_opted_out`.

## Marketing SMS

A send with `category: "marketing"` that can go by SMS must carry an opt-out
link: set `optOutLink: true`, and the link goes where the text says
`{{opt_out_url}}`, or on its own line at the end. Without it the send is
refused with `422` `opt_out_required`. Transactional messages (`utility`,
`authentication`) are exempt.

## Held for review

In a workspace's first 14 days live, a message that pairs a sign-in, card or
payment request with a link is **held for review** instead of sent, on every
channel. It stays `queued` with `heldForReview: true` (a bulk SMS message
has reason `held_for_review`) and nothing is charged until Sendgong reviews
it, usually within one working day: released, it is sent; rejected, it is
cancelled (reason `rejected_in_review`) and its hold is released. Ordinary
codes and notices are never held, and test mode is not screened. Questions go
to support@sendgong.com.
