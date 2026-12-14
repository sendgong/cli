---
title: "Pay links"
description: "Ask for a payment in a message: a short link to your own Paystack checkout (mobile money or card), confirmed with Paystack before it counts."
sidebar:
  order: 8
---

A pay link asks one person for one payment. The money goes straight into
**your own Paystack account**: Sendgong never holds it. Sendgong keeps the
link, its amount and its status, and tells you when it is paid.

```sh
curl https://api.sendgong.com/v1/outbound-messages \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  -d '{
    "clientRef": "inv-0142-reminder",
    "recipient": {"ref": "cust_0042", "phone": "+233200000001"},
    "category": "utility",
    "channels": ["sms"],
    "content": {"sms": {"text": "Invoice INV-0142 (GHS 1,500.50) is due. Pay here: {{pay_link}}", "senderId": "KentePay"}},
    "payLink": {"reference": "INV-0142", "amountMinor": 150050, "description": "Invoice INV-0142"}
  }'
# The text goes out as "… Pay here: https://api.sendgong.com/p/4fK9qT2mZx8LbN3c"
```

The payer opens the link and is sent to Paystack's checkout, where they pay
by **mobile money or card**. Sendgong then confirms the payment with
Paystack's verify call and sends you `payment_link.paid`.

## Connect your Paystack account

In the portal, **Settings › Payments** (owners and admins, after confirming
your sign-in): paste your Paystack **secret key**. A test workspace takes an
`sk_test_` key, a live one an `sk_live_` key. The key is stored sealed and
never shown again; Sendgong checks it with Paystack in the background
(`verifying`, then `active` or `rejected`). If Paystack later refuses the
key while making a checkout, Sendgong checks the key again and the link
waits: it fails (`paystack_not_connected`) only if that check rejects the
key.

Then set the **webhook URL** the page shows as your webhook in Paystack
(**Settings › API Keys & Webhooks**). With it, payments count within
seconds; without it (your Paystack webhook already points elsewhere, say),
Sendgong asks Paystack about every open link on a schedule and payments
count within minutes instead.

Putting in a new key keeps the webhook URL. Links already sent keep being
checked with the key that made their checkout, so switching to another
Paystack account loses no payment. A new key on the same account (rolled in
Paystack, the old one revoked) checks them too. Disconnecting cancels your open links. The
old key stays sealed only while a payer could still finish a checkout made
with it (at most a day past the link's expiry), so a payment already under way
is still recorded. Then the key is deleted.

## A link on its own

`POST /v1/pay-links` makes a link without a message, for you to send any
way you like:

| Field | Default | |
| --- | --- | --- |
| `reference` | | yours (an invoice number): `A-Z a-z 0-9 . _ : / -`, up to 100, unique in your account |
| `amountMinor` | | in pesewas: `150050` is GHS 1,500.50; 100 to 100,000,000 |
| `currency` | `GHS` | GHS only today |
| `description` | | up to 200 characters, shown to the payer |
| `email` | | the payer's, for Paystack's receipt (see below) |
| `expiresAt` | 7 days | 15 minutes to 30 days ahead |

The response is the link (`status: pending` for a moment while the checkout
is made, then `ready`) with its `url`.

**The reference is the idempotency key.** The same reference and request
answer the first link (`200`, `deduplicated: true`), so a retry is safe;
the same reference with a different amount or anything else is `409
paylink_reference_conflict`. One reference is one payment: it is never
reused, by a link or by a message.

Paystack's checkout needs an email address. Give the payer's (`email`, or
the recipient's `email` on a message) and Paystack sends them a receipt.
Without one, Sendgong uses a placeholder address that names only the link,
where the deployment allows it; otherwise the request is `422`. The
address is kept sealed until the checkout exists, then dropped.

## In a message

`payLink` on `POST /v1/outbound-messages` (and each item of a batch) takes
the same fields. Write `{{pay_link}}` where the link goes in the text (SMS,
WhatsApp, Telegram, email subject, text and HTML): without it the send is
`422 paylink_token_missing`. The link is created with the message and
named by it (`messageId`), so `GET /v1/pay-links?messageId=…` finds it.
Sensitive and authentication messages cannot carry one.

The amount is fixed once the message is accepted: nothing can change it. A
scheduled message's link lives from its `sendAt` (7 days by default), and an
`expiresAt` earlier than that is `422`. A link stays payable until it
expires, even if its message fails or is cancelled: cancel it yourself if you
need to.

## In a broadcast

A [broadcast](/guides/broadcasts/) gives each recipient a link of their own:
`payLink` on `POST /v1/broadcasts` (and its preview) says what to ask for,
and `{{pay_link}}` in the text says where it goes.

```json
"payLink": {
  "amountMinorField": "due",
  "currency": "GHS",
  "description": "Dues for {{first_name}}"
}
```

| Field | | |
| --- | --- | --- |
| `amountMinor` | or `amountMinorField` | one amount for everyone, in minor units |
| `amountMinorField` | or `amountMinor` | the variable (a list column or contact field) holding each recipient's amount, in **whole minor units**: `15000` for GHS 150.00 |
| `currency` | required | `GHS` |
| `description` | | may use variables, filled per recipient |
| `referenceField` | | the variable holding each recipient's reference (your invoice number); by default each link's reference is its message's `clientRef`, `bc-{broadcast}-{row}` |
| `expiresAt` | 7 days after each message starts | one end for every link: at most 30 days ahead, and at least 15 minutes after the last message can start (a spread or local-time schedule counts) |

The preview checks everything before anything is made: `{{pay_link}}` in
the text (`paylink_token_missing`), a connected Paystack account
(`paylinks_not_connected`), and for a list every row that will be sent: an
amount that is not whole minor units in range, or a reference that is not
valid or repeats another row's, is a problem (`paylink_invalid`,
`paylink_reference_conflict`, which also names a reference your workspace
already used). Where the deployment has no placeholder payer
address, a list row with no `email`, or any contacts audience, is
`paylink_payer_email_needed`. A row missing its amount or reference is
missing a value, like a row missing a name. A text with `{{pay_link}}` but
no `payLink` is `paylink_missing`. `{{pay_link}}` is always Sendgong's: a
list column of that name is never used for it.

Each link is made with its recipient's message, as the broadcast reaches
them, never before and never twice: a retried or resumed broadcast finds the
link it already made. Contacts get the placeholder payer address (their
stored email is not read for it); a list row's `email` is used when it has
one. `GET /v1/pay-links?broadcastId=…` lists a broadcast's links, and each
link and its webhooks carry `broadcastId`.

If the Paystack account is disconnected while a broadcast runs, it **stops**
(`stopCode: paylinks_not_connected`) instead of sending messages without
links: connect an account and resume it. A broadcast whose fixed
`expiresAt` would leave the rest of its recipients under 15 minutes does
not resume (`409 paylink_invalid`): cancel it and start another. Cancelling a broadcast cancels the
links of the recipients whose messages it cancels; anyone whose message
already went keeps a payable link.

## Status

| `status` | |
| --- | --- |
| `pending` | the checkout is being created; the link shows a short wait page |
| `ready` | payable: the link opens the checkout |
| `paid` | Paystack confirmed the payment (`transactionId`, `paidAmountMinor`, `channel`, `paidAt`) |
| `expired` | not paid by `expiresAt` |
| `cancelled` | you cancelled it (`POST /v1/pay-links/{id}/cancel`) or disconnected Paystack |
| `failed` | the checkout could not be made (`failure`: `paystack_not_connected`; `provider_rejected`: Paystack refused the request, at once; `provider_unavailable`: Paystack could not be reached in ten tries) |

A payment counts only when Paystack's verify call returns it as successful
for the link's own reference, in the link's currency and environment, for
at least the amount (`paidAmountMinor` includes fees when you pass them to
the payer). A webhook alone never pays a link, and a link is paid once,
however many webhooks or checks arrive. A key Paystack refuses never expires
a link: it is checked again later. A ready link is checked with Paystack
when it expires, and expires only once Paystack says it is unpaid. If Paystack
cannot be reached for an hour, the link expires anyway. A payment made in time
then arrives as `payment_link.paid` after `payment_link.expired`, with
`late: false`. Lateness
goes by when Paystack took the money (`paidAt`), not when Sendgong heard. A
payment taken after the link expired or was cancelled (by a payer already in
the checkout) is still recorded, with `late: true`. Refund it from Paystack if
you do not want it.
Evidence that does not match the link never pays it; the link shows
`failure: evidence_mismatch`, you get `payment_link.mismatch`, and the link
is closed to payers: it no longer opens the checkout, and tells the payer not
to pay again and to contact you. Look at it in your Paystack dashboard.

## Webhooks

Subscribe an endpoint to `payment_link.paid`, `payment_link.expired`,
`payment_link.failed` and `payment_link.mismatch`. The data carries `payLinkId`, `reference`,
`status`, `amountMinor`, `currency`, `messageId`, and once paid
`transactionId`, `channel` and `late`; never the payer's details.
`payment_link.paid` is sent once per link.

## Keys

A key needs `paylinks:manage` to create, read, list or cancel links, and
`messages:send` as well to send a message with one. Another workspace's
link is `404`; a test key never sees a live link. Only owners and admins,
signed in to the portal, can connect, replace or remove the Paystack key: no
API key can.

## SDKs

```ts
const link = await sendgong.payLinks.create({ reference: "INV-0142", amountMinor: 150050, email: "ama@example.com" })
for await (const l of sendgong.payLinks.iterate({ status: "paid" })) console.log(l.reference, l.paidAt)
```

```go
link, err := client.PayLinks.Create(ctx, sendgong.PayLinkBody{Reference: "INV-0142", AmountMinor: 150050})
```

```python
link = client.pay_links.create({"reference": "INV-0142", "amountMinor": 150050})
```
