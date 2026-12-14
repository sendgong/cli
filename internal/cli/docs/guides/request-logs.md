---
title: "Request logs"
description: "See every request your API keys made in the last 30 days: status, route, latency, key and problem code."
sidebar:
  order: 8
---

Sendgong keeps a log of the requests made with your workspace's API keys,
so you can see what your integration sent and what it got back without
adding logging of your own. Each mode has its own log: a test key's
requests are in the test log.

An entry holds the method, the route template (`/v1/outbound-messages/{id}`,
never the ids in the path), the status, the latency, the key, the
`Idempotency-Key` you sent and, on a refusal, the problem's `code`. It
never holds a body, a query string, a header value or your address.
Entries are kept 30 days. What people do in the portal is not in it, and
reading the log is not logged either.

## In the portal

**Developers › Request logs** lists the newest first, every role may read
it, and it can show errors only.

## From the API

`GET /v1/request-logs` needs a key with `account:read`.

```sh
curl -H "Authorization: Bearer $SENDGONG_API_KEY" \
  "https://api.sendgong.com/v1/request-logs?status=errors&limit=20"
```

- Page back with `?cursor=` and the `nextCursor` of the last page
  ([pagination](/reference/pagination/)).
- Follow it with `?after=`: oldest first, a few seconds behind, and the
  `nextAfter` to pass next time (even when nothing came). That is what
  `sendgong logs tail` does: see [CLI](/sdks/cli/).
- `?status=errors` (4xx and 5xx) or `server_errors` (5xx), and
  `?keyId=` for one key.
