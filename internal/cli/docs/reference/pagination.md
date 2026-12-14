---
title: "Pagination"
description: "Every list pages the same way: limit, cursor and nextCursor."
sidebar:
  order: 4
---

Lists return a page at a time:

```http
GET /v1/outbound-messages?limit=50
```

```json
{ "items": [ … ], "nextCursor": "0193b2c1-7a1f-7e02-9a6b-4c8d1f3e5a27" }
```

- `limit` sets the page size. Each list documents its own default and maximum.
- `nextCursor` is present when there may be another page. Pass it back as
  `cursor`, with **the same filters**, to get that page:

```http
GET /v1/outbound-messages?limit=50&cursor=0193b2c1-7a1f-7e02-9a6b-4c8d1f3e5a27
```

- No `nextCursor` means this was the last page.
- A cursor is opaque. Do not build one, parse it or keep it for long: its
  format can change at any time.
- A cursor this list did not issue is `422` `validation_failed`.

The SDKs page for you: `iterate()` in TypeScript and Python and `Iterate` in Go
follow `nextCursor` until the last page.

## Order and changes

Each list documents its order, usually newest first. A page reflects the
moment it was read: items created after you started paging a newest-first
list are not in later pages, so start again from the first page to see them.

The [webhook event log](/guides/webhooks/#catch-up) is oldest first, so it
can be polled with the last `nextCursor` you saw. [Request logs](/guides/request-logs/)
also read forward, with `after` and `nextAfter`, to follow new entries as
they come.

## Older parameter names

Before 2026-12-14 some lists used other names: `before`, `after`,
`next`, `nextBefore`, `nextAfter`. They still work, carry the same values
and are marked deprecated in the [API reference](/api/). Passing both
`cursor` and the old name is `422`.
