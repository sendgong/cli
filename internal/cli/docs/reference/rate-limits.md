---
title: "Rate limits"
description: "How many requests a key can make, the RateLimit headers, and what to do with a 429."
sidebar:
  order: 3
---

Each API key has a budget of **100 requests that refills at 50 a second**.
Every request spends one. When none are left, the answer is `429`
`rate_limited` with a `Retry-After` header, and nothing has happened: send
the same request again after that many seconds.

A portal session has its own budget of the same size. Requests by
different keys never share a budget.

## Headers

Every answer to an authenticated request reports its key's budget, in the
IETF [RateLimit header fields](https://datatracker.ietf.org/doc/draft-ietf-httpapi-ratelimit-headers/):

```http
RateLimit-Policy: "default";q=100;w=2
RateLimit: "default";r=97;t=1
```

- `q` is the quota and `w` the seconds it takes to refill from empty.
- `r` is what is left now and `t` the seconds until the budget is full again.

Slow down when `r` is low rather than waiting for a `429`.

The limit is enforced by each API server separately, so a key can sometimes
get more than the quota in total. Do not rely on that: the headers on each
answer are what counts.

## Other limits

Some operations have limits of their own, also answered with `429` and
`Retry-After`, each with its own code ([error codes](/reference/error-codes/)):

| Code | Limit |
| --- | --- |
| `otp_cooldown` | a new passcode to the same number too soon |
| `telegram_link_rate_limited` | Telegram link tokens per recipient |
| `rate_limited` | five open [live streams](/guides/inbox/) per key; repeated failed API keys from one address |

Requests with a wrong or revoked API key are throttled per client
address: after 60 in a row, one a second, then `429` before the key is even
checked. A correct key from the same address is throttled too until the
budget refills, so fix a misconfigured key before retrying in a loop.

## Retrying

Retry a `429` after `Retry-After` seconds with the same request (the same
`clientRef` or [`Idempotency-Key`](/guides/idempotency/)). The SDKs do this for you
and honour `Retry-After`.

Sending in bulk? `POST /v1/outbound-messages/batch` takes up to 1,000 sends
in one request, and a [broadcast](/guides/broadcasts/) reaches up to 10,000
people.
