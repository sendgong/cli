---
title: "Inbox"
description: "Two-way conversations over WhatsApp and Telegram: read what people send, reply within the WhatsApp window, assign and close."
sidebar:
  order: 3
---

The **inbox** threads what people send you on WhatsApp (through Meta or a
linked number) and Telegram into **conversations**, one per person per
channel, with your replies alongside. Read and answer it in the portal under
**Inbox**, or through `/v1/conversations`.

SMS replies are not in the inbox yet.

## What becomes a conversation

| Channel | Comes in when |
| --- | --- |
| WhatsApp through Meta | anyone messages your connected number |
| WhatsApp, linked number | anyone messages the linked number |
| Telegram | a chat already bound to one of your recipients writes to your bot |

A person's first message opens a conversation. Later messages land in it,
and a message to a closed conversation reopens it. Text, captions and media
details are kept; media from Telegram and linked numbers is listed but not
downloadable.

## Scopes

| Scope | Grants |
| --- | --- |
| `conversations:read` | conversations, their messages, counts, assignees, the live stream. This includes what people wrote and their numbers or chat ids: give it only to keys that work the inbox |
| `conversations:manage` | close, reopen, mark read, assign; a reply also needs `messages:send` |

Owners, admins and developers have both. Everything outside your workspace is
`404`.

## Read

- `GET /v1/conversations`: latest activity first. Filter with `status`
  (`open` by default, or `closed`), `channel`, `assignee` (`none`, `me`
  or a member id) and `unread=true`. Page with `nextCursor` → `cursor`.
- `GET /v1/conversations/{id}/messages`: the thread, newest first, both
  directions. Outbound messages carry their delivery status.
- `GET /v1/conversations/summary`: open, unread and assigned-to-you counts.
- `GET /v1/conversations/stream`: server-sent `conversation` events as
  conversations change, and a `ping` at once and every 15 seconds. A key
  without `conversations:read` is refused with `403` before the stream
  opens. A stream ends after ten minutes; reconnect with `Last-Event-ID` to
  pick up where you left off. At most five streams per key on each API
  server: the limit is not shared between servers. On a slow connection,
  poll the list every 30 seconds instead.

## Reply

`POST /v1/conversations/{id}/messages` with `text`, on the conversation's
channel. Send a `clientRef` so a retry never sends twice: a retry with the
same `clientRef` and the same reply answers `200` with the first
`messageId`, even after the window or the conversation has closed since;
the same `clientRef` with a different reply is `409` `client_ref_conflict`.

```ts
await sendgong.conversations.reply(id, { clientRef: "order-1042-reply-1", text: "It left our warehouse this morning." })
```

```python
client.conversations.reply(conversation_id, {"clientRef": "order-1042-reply-1", "text": "It left our warehouse this morning."})
```

### The WhatsApp 24-hour window

On WhatsApp through Meta, free text may only be sent within **24 hours of
the person's last message**. Each conversation says what can be sent now:

```json
"window": { "freeText": false, "templateRequired": true, "expiresAt": "2026-12-15T09:12:00Z" }
```

Outside the window a text reply is `409` `whatsapp_window_closed`. Send one
of your approved templates instead:

```json
{ "clientRef": "order-1042-follow-up", "template": { "name": "order_update", "language": "en", "params": {} }, "category": "utility" }
```

### Where a reply goes

A reply goes only to the number or chat that wrote, from the number or bot
they wrote to, whatever your recipients hold now. On WhatsApp every reply
goes through a recipient of the conversation's own (`conv_` and the
conversation's id, holding that WhatsApp number only; it is not a contact),
so a recipient changing number later never redirects a reply still waiting
to be sent. Only the inbox writes it: a `PUT`, contact write or send that
names it is `409` `recipient_ref_reserved`. On Telegram a reply goes to
the recipient the chat is bound to through that bot.

Opt-outs still apply. A WhatsApp reply honours the opt-outs of every
recipient holding the number now and of the conversation's `recipientRef`
(`422` `recipient_opted_out` at the reply, or the step skipped as
`opted_out` if they opt out before it is sent). Authentication replies
are exempt, as for any send.

A reply is `409` `conversation_unreachable` when the number or bot the
person wrote to is no longer connected (a removed linked number, a replaced
Meta number or bot), when the Telegram chat is no longer bound to one of
your recipients through that bot, or when WhatsApp reported the number
cannot receive messages. A reply never revives a number WhatsApp refused;
setting it again on one of your recipients does. The person can be reached
again once they write anew.

Linked numbers and Telegram have no window. Templates are WhatsApp-through-Meta
only (`422` `template_not_supported` elsewhere). A closed conversation
takes no reply (`409` `conversation_closed`): reopen it first.

## Work the inbox

- `POST /v1/conversations/{id}/read` clears the unread count.
- `POST /v1/conversations/{id}/assign` with `{"assigneeId": "…"}` gives it
  to a member (`null`: to nobody). `GET /v1/conversations/assignees` lists
  who can take one.
- `POST /v1/conversations/{id}/close` and `/reopen`.

## Webhooks

| Event | When |
| --- | --- |
| `inbound.received` | a message arrives (`channel` says where) |
| `conversation.opened`, `conversation.reopened` | a conversation starts or starts again |
| `conversation.closed`, `conversation.assigned` | someone closes or assigns it |

Conversation events name the conversation, its channel, status, assignee and
`recipientRef`, never the person's number, name or words: read those
through the API.

## Retention and erasure

Received messages are kept 30 days. A conversation with no activity for 30
days is deleted; your replies stay in your message history. Erasing a
recipient deletes the conversations with their numbers and chats, and
erases the conversations' own recipients made for those numbers, even once
retention has deleted the conversation: the replies' content is erased and
their delivery addresses are kept only as a keyed hash.
