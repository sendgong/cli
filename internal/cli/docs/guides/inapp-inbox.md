---
title: "In-app inbox"
description: "Keep messages in an inbox inside your app: mint a short-lived subscriber token on your backend, read the feed, follow it live and mark items read."
sidebar:
  order: 12
---

The `inapp` channel stores a message in one contact's **inbox**: the bell
and list of notifications inside your web or mobile app. Your app reads that
inbox directly from Sendgong with a short-lived **subscriber token** your
backend mints for the signed-in person. A message written to the inbox ends
`delivered`.

## The steps

1. **Send.** `POST /v1/outbound-messages` with `inapp` in `channels` and
   `content.inapp`.
2. **Mint a token.** After your own sign-in, your backend calls
   `POST /v1/inapp/tokens` for that person and hands the `sgit_…` token to
   the app.
3. **Read.** The app reads `GET /v1/inapp/feed` and follows
   `GET /v1/inapp/feed/stream` with the token, or shows the ready-made
   `<sendgong-inbox>` element.

The inbox is new (see the [changelog](/changelog/)) and is switched on per
deployment. Until
it is on, every inbox route (tokens and the feed) and an `inapp` step answer
`422` `channel_unavailable` (operators: `OUTBOUND_INAPP_ENABLED`, off by
default).

## Send to the inbox

`content.inapp` takes:

| Field | |
| --- | --- |
| `body` | 1 to 4,000 characters of plain text, required |
| `title` | at most 256 characters |
| `actionUrl` | an `https` link the inbox opens when the item is chosen, at most 2,048 characters |
| `data` | at most 20 string pairs, 3,000 bytes in all, for your app |

```sh
curl https://api.sendgong.com/v1/outbound-messages \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  -d '{
    "clientRef": "order-KP-1042-shipped",
    "recipient": { "ref": "cust_8812" },
    "category": "utility",
    "channels": ["inapp"],
    "content": { "inapp": { "title": "Order shipped", "body": "Your order KP-1042 is on its way.",
                            "actionUrl": "https://kentepay.example/orders/KP-1042", "data": { "orderId": "KP-1042" } } }
  }'
```

The inbox chains with other channels like any of them: `["push", "inapp",
"sms"]` writes to the inbox only when [push](/guides/push/) could not be
handed over, and goes on to SMS only when the inbox step cannot be used.

A **sensitive** message, and every `authentication` message, cannot go to the
inbox: an inbox can be read later, on a shared screen, so codes and secrets
are refused (`422` `validation_failed`, on `content.inapp`). Use
[Verify](/guides/verify/) for codes.

## Mint a subscriber token

On your backend, with a key holding `inapp:manage`:

```sh
curl https://api.sendgong.com/v1/inapp/tokens \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  -d '{"recipientRef": "cust_8812", "ttlSeconds": 3600}'
# 201 {"token": "sgit_…", "recipientRef": "cust_8812", "expiresAt": "2026-12-14T10:00:00Z"}
```

| Field | Default | |
| --- | --- | --- |
| `recipientRef` | | the contact whose inbox the token opens; created when new |
| `ttlSeconds` | 3600 | 60 to 43,200 (12 hours) |

```ts
const { token, expiresAt } = await sendgong.inapp.mintToken("cust_8812", { ttlSeconds: 3600 })
```

```go
tok, err := client.InApp.MintToken(ctx, sendgong.MintInAppTokenBody{RecipientRef: "cust_8812", TtlSeconds: sendgong.Ptr[int64](3600)})
```

```python
tok = client.inapp.mint_token("cust_8812", ttl_seconds=3600)
```

Mint a token for the person your own sign-in identified, never for a
`recipientRef` the app sends you: the token opens whatever inbox you name.
Give the app a new one before `expiresAt`.

## Read the inbox

The app calls the feed routes with the subscriber token as its bearer:

```sh
curl "https://api.sendgong.com/v1/inapp/feed?limit=20&unread=true" \
  -H "Authorization: Bearer $SENDGONG_INBOX_TOKEN"
```

```json
{
  "data": [
    { "id": "0193b2c0-7b20-7c55-8d3e-2f4a6b8c0d12", "messageId": "0193b2c0-5d1f-7e02-9a6b-4c8d1f3e5a27",
      "category": "utility", "title": "Order shipped", "body": "Your order KP-1042 is on its way.",
      "actionUrl": "https://kentepay.example/orders/KP-1042", "data": { "orderId": "KP-1042" },
      "createdAt": "2026-12-14T09:00:00Z", "read": false }
  ],
  "nextCursor": "MTc2NTcwMjgwMDAwMDAwMC4wMTkzYjJjMA",
  "unreadCount": 1
}
```

| Query | |
| --- | --- |
| `limit` | 1 to 50, default 20 |
| `cursor` | the previous page's `nextCursor`; absent on the last page |
| `unread` | `true`: unread items only |

Items come newest first. `unreadCount` is capped at 999: show "999+".
`GET /v1/inapp/feed/unread-count` answers `{"unreadCount": 3}` alone, for a
badge.

Reads are paced per contact on each server: the feed and the unread count
together allow 30 calls at once, then one every two seconds. Past that the
answer is `429` with `Retry-After`: wait that long. Poll the unread count
no more than every few seconds, and prefer the stream for live updates.

Show `title` and `body` as plain text, never as HTML. Open `actionUrl`
only on the person's choice.

## Read and unread

| Route | Answer |
| --- | --- |
| `POST /v1/inapp/feed/{id}/read` | the item, `read: true` and `readAt` |
| `POST /v1/inapp/feed/{id}/unread` | the item, `read: false` |
| `POST /v1/inapp/feed/read-all` | `{"marked": 3, "more": false}` |

`read-all` marks up to 200 unread items per call, oldest first; call it
again while `more` is `true`. Another contact's item is `404`, never
someone else's data. A contact can make 60 of these changes a minute; past
that, `429` with `Retry-After`.

The first time an item is ever read, your endpoints receive
`inapp.message.read` (`itemId`, `messageId`, `recipientRef`, `readAt`;
never the text), once per item: marking it unread and read again records
nothing more.

## See a contact's inbox

Support can see what a person's app shows, without their token:

```bash
curl "$SENDGONG_URL/v1/contacts/cust_8812/inapp-items?limit=20" \
  -H "Authorization: Bearer $SENDGONG_API_KEY"
# 200 {"items": [{"id": "…", "title": "Order shipped", "read": false, …}],
#      "nextCursor": "…", "unreadCount": 1}
```

It takes `inapp:manage`, returns the feed's items newest first, pages with
`cursor` and `nextCursor` (1 to 50 a page), and marks nothing read: the
person's unread count and `inapp.message.read` stay theirs. An unknown
contact is `404`. In the portal, open the contact under **Audience**
(Contacts) and choose **Inbox**: owners, admins and developers see it, in
the portal's test or live mode, once the inbox is offered. Text is shown as
text, and an action link opens only when it is a web address.

## Follow it live

`GET /v1/inapp/feed/stream` is a stream of
[server-sent events](https://html.spec.whatwg.org/multipage/server-sent-events.html):

| Event | Data |
| --- | --- |
| `item` | an item, for every new item that arrives while the stream is open |
| `count` | `{"unreadCount": 4}`, whenever it changes |
| `ping` | `{"at": "…"}`, to keep an idle connection open |

Open it with `fetch` and the `Authorization` header. **Never put the token
in the URL**: URLs end up in logs, proxies and browser history.
`EventSource` cannot send headers, so it cannot open this stream.

A stream ends when its token expires or after 10 minutes. Reconnect, with a
fresh token from your backend once the old one has expired, and read the
feed again to catch anything you missed. A contact may hold at most 3
streams at once on one server.

Streams are shared fairly between workspaces: each may hold the larger of
50 streams and an equal share of a server's 2,000 among the workspaces
holding streams on it, and the last 50 of a server's streams are kept for
workspaces holding fewer than 50. Past that, or on a busy server, the answer
is `503` with `Retry-After` (30 seconds): poll
`GET /v1/inapp/feed/unread-count` until then. Opening a stream counts as a
read, paced with the feed and the unread count: reconnecting in a loop gets
`429` too.

A stream checks for new items every 3 seconds while there is activity, and
backs off to every 30 seconds when its inbox is quiet. So on a quiet stream
a new item can take up to about 30 seconds to arrive; any activity brings it
back to 3 seconds.

The TypeScript SDK's `Subscriber` does this with `fetch` in a browser,
React Native or a server. Give it a function that asks your backend for a
token: it is called again when Sendgong refuses an expired one.

```ts
import { Subscriber } from "@sendgong/sdk"

const inbox = new Subscriber({ token: async () => (await fetch("/me/inbox-token")).text() })
const { data, unreadCount, nextCursor } = await inbox.feed({ limit: 20 })
await inbox.markRead(data[0].id)
for await (const event of await inbox.stream()) {
  if (event.type === "item") showItem(event.item)
  if (event.type === "count") setBadge(event.unreadCount)
}
// the loop ends when the stream does: open it again
```

In Go, `sendgong.NewSubscriber(token)` reads the same routes (`Feed`,
`UnreadCount`, `MarkRead`, `MarkUnread`, `MarkAllRead`); it refuses an API
key. On `ErrAuthentication`, get a fresh token and make a new subscriber.

From a terminal: `curl -N https://api.sendgong.com/v1/inapp/feed/stream -H
"Authorization: Bearer $SENDGONG_INBOX_TOKEN"`.

On a slow or metered connection, read the unread count first and fetch the
feed only when the inbox opens; the stream sends only what changes.

## The inbox element

`@sendgong/sdk/inbox` is a ready-made inbox for web pages, without the
server SDK or a framework: the `<sendgong-inbox>` element. It reads the feed,
follows the stream (falling back to polling), pauses while the tab is hidden
or offline, and marks items read. It works with the keyboard and screen
readers, speaks English and French (`locale`, default the page's `lang`;
`labels` for other languages), follows `dir` for right-to-left pages, and
respects reduced motion. It shows message text as text and opens only
`https` action links.

```ts
import { defineSendgongInbox, type SendgongInboxElement } from "@sendgong/sdk/inbox"

defineSendgongInbox()
const el = document.querySelector<SendgongInboxElement>("sendgong-inbox")! // <sendgong-inbox locale="fr"></sendgong-inbox>
el.tokenProvider = async () => (await fetch("/me/inbox-token")).text()
el.addEventListener("sendgong-inbox-unread", (e) => updateBadge((e as CustomEvent<{ unreadCount: number }>).detail.unreadCount))
```

Set the token provider from script, never as an attribute. See
[TypeScript](/sdks/typescript/).

## Browsers and CORS

The feed routes accept calls from any origin, without cookies or credentials:
a browser app calls them directly with the token in the `Authorization`
header.

## Security model

- A subscriber token reads **one contact's inbox** and nothing else. It opens
  only the `/v1/inapp/feed` routes; anywhere else it is `401`. An API key is
  `403` `subscriber_token_required` on the feed routes (and a portal session
  `403` `member_not_allowed`), before anything else is checked.
- Tokens are short-lived (one hour by default, 12 hours at most). An expired
  or unknown token is `401`.
- Keep `inapp:manage` on your backend. A key with it can mint a token for any
  of your contacts, so it never belongs in an app or a browser.
- Never ship any API key in a mobile app, a web page or any other client:
  the app only ever holds an `sgit_` subscriber token, and the subscriber
  clients in the SDKs refuse anything else.
- Mint tokens only after your own sign-in, for the person it identified.

## Retention and erasure

Inbox items follow your content retention: they are kept for 90 days.
Erasing a contact (`DELETE /v1/recipients/{ref}`) removes its inbox items
along with its other data.

## Limits and pricing

| | |
| --- | --- |
| Feed page | 1 to 50 items |
| `unreadCount` | capped at 999 |
| `read-all` | 200 items per call |
| Feed and unread-count reads | 30 at once, then one every two seconds, per contact |
| Read, unread and read-all | 60 changes a minute per contact |
| Streams per contact | 3 per server, each at most 10 minutes |
| Streams per workspace | the larger of 50 and an equal share of a server's 2,000 |
| New item on a quiet stream | up to about 30 seconds (3 seconds while active) |
| Token lifetime | 60 seconds to 12 hours |

The inbox is **not billed** in this release.
