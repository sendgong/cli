---
title: "Supabase"
description: "Send Supabase Auth's codes and emails through Sendgong, and message people when a row changes."
sidebar:
  order: 9
---

Sendgong works with Supabase in three ways. Use any of them.

## Auth hooks: sign-in codes and auth emails

Supabase Auth can hand its SMS passcodes and its emails (confirmations,
magic links, password resets, email changes, security notices) to an HTTPS
hook instead of sending them itself. Sendgong answers those hooks.

1. In the portal, **Developers › Integrations › Connect a project**. Choose
   the SMS hook, the Email hook or both, the SMS sender ID and email address
   to send from, and the language of the built-in wording.
2. In Supabase, **Authentication › Hooks**: add a *Send SMS* or *Send Email*
   hook of type **HTTPS** and generate its secret. Paste the secret and your
   project's URL into the portal.
3. Paste the hook URL the portal shows back into Supabase and save.

- **Signed calls only.** Sendgong checks Supabase's signature (Standard
  Webhooks) on every call and refuses anything older than five minutes.
- **Your channel order.** Codes go out as `authentication` messages: by
  WhatsApp first if you name an approved WhatsApp authentication template,
  SMS otherwise or if it does not arrive. They are stored sealed and never
  shown, like [one-time passcodes](/guides/otp/).
- **Once per call.** Supabase retries a call that timed out; Sendgong sends
  it once. A number gets at most five codes in ten minutes from one project.
- **Your words.** A message of your own must contain `{code}`. Emails use
  Sendgong's wording for each of Supabase's 14 email types, in English or
  French, or your stored email templates, which may use `{{code}}`,
  `{{link}}`, `{{email}}`, `{{old_email}}` and `{{old_phone}}`. A secure
  email change sends to both addresses, each with its own link.
- **Test first.** A project connected in test mode sends only to
  [test addresses](/start/test-mode/), from test credit.
- **Replacing the secret.** Paste a new one in the portal; the old one keeps
  working for an hour while you update Supabase.

## Database Webhooks: a message when a row changes

The `@sendgong/supabase` package has an Edge Function template: a
Database Webhook calls it after a row changes, and it sends the message you
build from the row with `POST /v1/outbound-messages`.

```ts
import { clientRefFor, databaseWebhookHandler } from "../_shared/sendgong.ts"

Deno.serve(databaseWebhookHandler<Order>({
  apiKey: Deno.env.get("SENDGONG_API_KEY") ?? "",
  secret: Deno.env.get("SENDGONG_WEBHOOK_SECRET") ?? "",
  toMessage: async (hook) =>
    hook.record?.status === "shipped" && hook.old_record?.status !== "shipped"
      ? {
          clientRef: await clientRefFor(hook, hook.record.id, "shipped"),
          recipient: { ref: hook.record.customer_id, phone: hook.record.phone },
          category: "utility",
          content: { sms: { senderId: "YourSender", text: "Your order is on its way." } },
        }
      : null,
}))
```

Give the webhook the header `Authorization: Bearer <SENDGONG_WEBHOOK_SECRET>`;
the function refuses any caller without it. The `clientRef` makes one
change send one message, however often the webhook fires.

## From SQL with pg_net

The package's migration adds `sendgong.send(message jsonb)`, which reads
your API key from Vault and queues the request with pg_net. pg_net sends it
after your transaction commits, so a rolled-back change sends nothing.

```sql
select vault.create_secret('sg_test_...', 'sendgong_api_key');

select sendgong.send(jsonb_build_object(
  'clientRef', 'order-shipped:42',
  'recipient', jsonb_build_object('ref', 'cust_1', 'phone', '+233200000005'),
  'category', 'utility',
  'content', jsonb_build_object('sms', jsonb_build_object('senderId', 'YourSender', 'text', 'Your order is on its way.'))
));
```

`sendgong.send` is closed to Supabase's `anon` and `authenticated`
roles, and `sendgong.responses` shows what Sendgong answered.
