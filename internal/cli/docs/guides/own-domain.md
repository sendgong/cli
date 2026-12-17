---
title: "Send from your own domain"
description: "Verify a domain you own and send email from any address at it, with delivery and bounce reports, a gentle warm-up and clear limits."
sidebar:
  order: 3
---

Add a domain you own, publish the DNS records Sendgong gives you, and email
can come from any address at it or under it: `billing@yourco.example`,
`news@mail.yourco.example`. Sendgong signs it (DKIM), handles its bounces
and reports each email `delivered` or refused, like an SMS.

Reading domains needs a key with `account:read`; adding, checking and
removing them needs `account:manage`, in live mode. A workspace can hold up
to 20 domains. The portal does the same under **Settings › Senders ›
Email**.

## Add a domain

```sh
curl https://api.sendgong.com/v1/domains \
  -H "Authorization: Bearer $SENDGONG_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "name": "mail.yourco.example" }'
```

The answer lists the records to create at your DNS provider. The ownership
TXT and the bounce subdomain's MX and SPF come at once; the three DKIM
CNAMEs a few seconds later, so read the domain again with
`GET /v1/domains/{domainId}` before you copy them:

```json
{
  "id": "0193c5d2-4e10-7c3a-8f41-2b6d9e0a7c15",
  "name": "mail.yourco.example",
  "status": "pending_dns",
  "dmarc": "absent",
  "records": [
    { "purpose": "ownership", "type": "TXT", "name": "_sendgong.mail.yourco.example", "value": "sendgong-verification=…", "required": true },
    { "purpose": "dkim", "type": "CNAME", "name": "abc…._domainkey.mail.yourco.example", "value": "abc….dkim.amazonses.com", "required": true },
    { "purpose": "mail_from", "type": "MX", "name": "bounce.mail.yourco.example", "value": "feedback-smtp.eu-west-1.amazonses.com", "priority": 10, "required": true },
    { "purpose": "dmarc", "type": "TXT", "name": "_dmarc.mail.yourco.example", "value": "v=DMARC1; p=none;", "required": false }
  ]
}
```

A subdomain such as `mail.yourco.example` keeps this email apart from your
main domain's. Some DNS providers add the domain to every name for you:
then enter only the part before it.

## Verification

Sendgong checks the records every few minutes for 72 hours. The domain is
`verified` once the ownership TXT and DKIM both hold, and the
`email.domain.verified` webhook says so. If they are not found in time, it
is `failed` with `failedReason` `not_verified_in_time` and
`email.domain.failed` is sent; fix the records and call
`POST /v1/domains/{domainId}/verify`, which checks at once (at most once a
minute) and starts a new 72-hour window.

A verified domain stays checked. If its records disappear for 72 hours it
becomes `failed` (`records_missing`) and email from it is refused until a
check finds them again. `DELETE /v1/domains/{domainId}` removes a domain:
email from it is refused from then on.

## Send

Use any address at a verified domain as `from`:

```json
"content": { "email": { "from": "billing@mail.yourco.example", "subject": "Invoice 42", "text": "Invoice 42 is ready." } }
```

An address at a domain that is not verified is `403`
`domain_not_verified`.

## Warm-up and limits

New senders start small, so mailbox providers learn to trust them. Counted
from your first email, the daily limit is 200 for three days, then 1,000,
then 5,000 from day 7, 20,000 from day 14, and none from day 21. It rises
only while bounces and complaints stay low. Past the day's limit a send is
`429` `email_daily_cap_reached`, with `Retry-After` until midnight UTC.

`GET /v1/email-sending` shows where you stand: today's count and cap, the
last 7 days' sent, bounced and complaints, and this month's free emails.

Sendgong watches the last 7 days. A hard bounce rate of 2% (over at least
200 emails) or a complaint rate of 0.05% warns you by email; 4% bounces or
0.1% complaints pauses email from your domains (`403`
`email_sending_paused`) until support reinstates it. Email from Sendgong's
own addresses keeps working. Send only to people who asked for your email,
and stop at addresses that bounce: Sendgong already skips an address after
a hard bounce or a complaint.

## Bulk email

A send to more than 100 recipients from your domains (a broadcast, or a
batch) needs three things:

- **Bulk email on** for your workspace. Ask support; otherwise `403`
  `bulk_email_not_enabled`.
- **DMARC** published on the domain (`dmarc` other than `absent`), else
  `403` `bulk_email_needs_dmarc`.
- **An unsubscribe link**: set `optOutLink` on the broadcast, else `403`
  `bulk_email_needs_opt_out`.

## Price

Each email from your domains costs 1 pesewa. Once your workspace has paid
for a top-up, its first 100 emails each month are free.
