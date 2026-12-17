---
title: "Personal data and closing a workspace"
description: "Export everything held about one person, erase a person, and close a workspace: what each does, who can do it and how long it takes."
sidebar:
  order: 15
---

The people you message have rights over their data: to get a copy, and to
have it erased. Sendgong gives you a tool for each, and a way to close the
whole workspace when you stop using it.

## Export one person's data

`GET /v1/recipients/{ref}/export` answers with everything your workspace
holds about one contact, as JSON, so you can answer a subject-access
request:

- the profile: name, language, field values, groups, every address in
  full, and their opt-outs;
- suppressions of their addresses (bounces, complaints and your own);
- the messages sent to them: time, channel, status, sender and failure
  reason, plus the text while your retention still keeps it. The text of
  an authentication message (a passcode) is never included;
- the messages they sent in (WhatsApp, Telegram);
- verifications and passcodes sent to them, never a code;
- push devices, never a token.

Each list is newest first and holds at most 1,000 entries; `truncated`
names a list that was cut. Add `?download=true` to get the same JSON as a
file to save.

```sh
curl -H "Authorization: Bearer $SENDGONG_API_KEY" \
  "https://api.sendgong.com/v1/recipients/cust_1042/export?download=true" \
  -o cust_1042.json
```

The export uses the existing scopes: `contacts:read` and
`messages:content`, the same pair the contacts CSV export needs, because
it carries full addresses and message text. No new scope is needed, and a
key without either is refused with `403`. A signed-in member must have
confirmed it is them in the last few minutes (`403 step_up_required`).
Each export is recorded in the audit log as `recipient.exported`, and a
workspace can make at most 120 an hour (`429 export_rate_limited`).

In the portal, open the contact and choose **Export data**. The file holds
the person's personal data: send it only to them.

## Erase one person

`DELETE /v1/recipients/{ref}` (or **Erase person** in the portal) deletes
every address at once and scrubs the text of their messages within
minutes. Costs and delivery times stay for your records. It cannot be
undone. See [errors](/guides/errors/) for the codes it can answer.

## Close the workspace

An owner closes the workspace from **Settings › Account › Close
workspace**. It needs a fresh passkey confirmation and the workspace's name
typed again. What happens:

| When | What |
| --- | --- |
| At once | Every API key, session and invitation stops working. Scheduled and repeating sends stop. Webhook endpoints are deleted. Connected channels (WhatsApp, Telegram, your own SMS or email accounts, push credentials) are disconnected and their stored secrets deleted. Nothing more is sent and nobody can sign in (`401 workspace_closed`). |
| For 30 days | Nothing is erased yet. Write to support@sendgong.com to reopen it; keys, sessions, webhooks and connections stay revoked and are set up again. |
| After 30 days | The erasure runs: contacts and their addresses, message text, inbound messages, files, reports, groups, templates and conversations are deleted, and members who belong to no other workspace are anonymised. It runs in the background and usually finishes within hours. |
| Kept | Invoices, payments and the ledger, because tax law requires them, with personal details (payer emails, descriptions) removed. The audit log keeps who closed the workspace and when. |

Unused credit is forfeited when you close: credit never expires, but it is
not refunded in cash. The confirmation shows the amount and asks you to
acknowledge it.

Sendgong's operators can also close a workspace, for example on the
owner's written request. Both closing and reopening are recorded in the
audit log (`workspace.closed`, `workspace.reopened`, then
`workspace.erased`).
