---
title: "Versions and deprecation"
description: "Dated API versions, what may change without one, and how deprecations are announced."
sidebar:
  order: 5
---

## Dated versions

The API has dated versions, such as `2026-12-11`. Within a version, changes
are **additive only**:

- new operations, new optional request fields and parameters;
- new response fields, new enum values in responses, new error codes;
- new webhook event types (you receive only the ones you subscribe to) and new
  fields in event payloads.

Write clients that ignore fields they do not know and treat an unknown error
code by its status. Anything else, such as removing or renaming a field or
making an optional one required, ships as a new dated version, listed in
the [changelog](/changelog/).

Each API key is **pinned** to the version current when it was created. Send
`Sendgong-Version` to choose a version per request; the answer echoes the
version used. An unknown version is `400` `unsupported_api_version`.

## Deprecation

A deprecated operation, parameter or field keeps working and is marked
`deprecated` in the [API reference](/api/) and the OpenAPI document, with
what to use instead. Every answer from a deprecated operation carries:

```http
Deprecation: @1797206400
Link: <https://docs.sendgong.com/reference/versioning/>; rel="deprecation"; type="text/html"
```

`Deprecation` ([RFC 9745](https://www.rfc-editor.org/rfc/rfc9745)) is the
moment it was deprecated, in unix seconds. Log it in your client to find code
that still uses it.

Something deprecated is removed only in a new dated version, or after a
`Sunset` header ([RFC 8594](https://www.rfc-editor.org/rfc/rfc8594)) has
announced the date, with the date also given in the changelog.

## Deprecated now

| Deprecated | Use instead |
| --- | --- |
| `GET`/`PUT /v1/webhook`, `POST /v1/webhook/rotate-secret` | [webhook endpoints](/guides/webhooks/): `/v1/webhook-endpoints` |
| `GET /v1/account/legacy-ledger` | `GET /v1/account/ledger` |
| `before`, `after`, `next`, `nextBefore`, `nextAfter` on lists | `cursor` and `nextCursor` ([pagination](/reference/pagination/)) |
