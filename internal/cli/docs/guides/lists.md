---
title: "Lists and pagination"
description: "Cursor pagination, filters, and following one message live."
sidebar:
  order: 6
---

Lists are newest first and use a cursor: pass `limit`, then the answer's
`nextCursor` as `cursor` for the next page, with the same filters. There are
no page numbers, so a page never shifts under you. The rules for every list
are in [pagination](/reference/pagination/).

```sh
curl "https://api.sendgong.com/v1/outbound-messages?status=failed&limit=50" \
  -H "Authorization: Bearer $SENDGONG_API_KEY"
```

The SDKs walk the pages lazily:

```ts
for await (const message of sendgong.messages.iterate({ status: "failed" })) { … }
```

```go
for m, err := range client.Messages.Iterate(ctx, &sendgong.ListOutboundMessagesParams{Status: sendgong.Ptr(sendgong.ListOutboundMessagesParamsStatus("failed"))}) {
	if err != nil {
		return err
	}
	_ = m
}
```

```python
for message in client.messages.iterate(status="failed"):
    print(message.id, message.status)
```

For many messages at once, `POST /v1/outbound-messages/statuses` reads up to
1,000 statuses in one call. To follow one message as it happens,
`GET /v1/outbound-messages/{id}/stream` is a server-sent event stream.
