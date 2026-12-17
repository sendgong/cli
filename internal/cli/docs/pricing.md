---
title: "Pricing"
description: "How Sendgong prices each channel in Ghana cedis, how SMS parts are counted, when a message is charged, and the credit and refund policy."
---

Prices are in Ghana cedis (GH₵, `GHS`). Each channel has its own balance,
and a send is paid from the balance of the channel it goes out on. The prices
your workspace pays, exactly as sends are charged, are in the portal under
**Billing → Prices**, and at `GET /v1/account/prices`.

## Prices by channel

| Channel | Charged per | Price |
| --- | --- | --- |
| SMS | SMS part | set per workspace: ask [support](/support/) |
| Email | email | set per workspace: ask [support](/support/) |
| WhatsApp (Business Platform) | message, by category (authentication, utility, marketing) | set per workspace: ask [support](/support/) |
| WhatsApp (linked device) | message, by category | set per workspace: ask [support](/support/) |
| Telegram | message, by category | set per workspace: ask [support](/support/) |
| Push and in-app inbox | message | set per workspace: ask [support](/support/) |

Prices are set per workspace. The prices that apply to you are always the
ones in your price list. A destination or category your price list does not
include cannot be sent to on that channel. For a quote, write to
[support](/support/).

## SMS parts

An SMS is charged per part, so a long text costs more than a short one:

- GSM-7 text (Latin letters, digits and common punctuation) fits 160
  characters in one part, and 153 per part when it is split.
- Any other character (an emoji, a curly quote, most accented letters
  outside GSM-7) switches the whole text to UCS-2: 70 characters in one part,
  67 per part when split.
- `text` takes up to 1,600 characters. Each personalised SMS is priced on its
  own parts.

## Your own SMS account

Where it is enabled for your workspace, SMS can go out through your own
Arkesel, mNotify or Moolre account. Your provider charges you for the message, and
Sendgong charges a fee per SMS part, from your SMS balance. The fee is set
per workspace: your price list shows it, or ask [support](/support/).

## When a message is charged

1. **Held.** When Sendgong accepts a message, the price of its first channel
   is held on that channel's balance. A fallback channel is held when its step
   starts. Held money cannot pay for other sends, but it is not spent yet. An
   SMS first step your balance cannot cover is refused at once: `402`
   `insufficient_balance`.
2. **Charged when the network accepts it.** The hold becomes a charge as soon
   as the network or provider (the mobile network, WhatsApp, Telegram or the
   mail relay) accepts the attempt.
3. **Released if refused first.** An attempt rejected, failed or cancelled
   before the network accepted it costs nothing: the hold is released in full.
4. **Accepted but not delivered stays charged.** Once the network has accepted
   an SMS, it is charged even if it then fails or expires without a delivery
   receipt: the network charges for it too.
5. **An unknown outcome is charged.** If the provider's answer is lost, the
   message may have gone out, so the hold is charged and the attempt is
   `unknown`.
6. **Skipped costs nothing.** A step that is skipped (the channel is not set
   up, the recipient has no address for it, or a later SMS step finds no funds)
   is never charged.

Test sends are priced the same and spend test credit, never money. Each
message's page in the portal shows its cost and whether it was charged.

## Credit and refunds

- **Credit never expires.** What you buy stays on your balance until you
  spend it.
- **No cash refunds**, except for a payment that failed or was taken twice:
  those are refunded to the account that paid.
- **Accepted-but-undelivered SMS stays charged**, as above.

Buy credit in the portal under **Billing → Top up**. Questions about a charge:
[support@sendgong.com](mailto:support@sendgong.com).

## Low-balance warning

Each workspace has a warning level, GH₵ 20.00 unless you change it. When a
charge takes a channel's balance from at or above the level to below it,
Sendgong:

- emails the workspace's owners, in their language, with the balance and a
  link to top up, and
- sends the [`account.balance_low`](/reference/webhook-events/) webhook event
  (`channel`, `currency`, `balanceMinor`, `thresholdMinor`) to every
  endpoint subscribed to it.

It does this once each time the balance falls through the level: charges
below it say nothing more, and a top-up back above it re-arms the warning.
Test credit never triggers it. Change the level, or set it to 0 to switch the
warning off, in the portal under **Billing → Credit**, or with
`PUT /v1/account/low-balance-alert` as an owner or billing member (an API
key can read it with `GET`, never change it).
