---
title: "TypeScript"
description: "@sendgong/sdk for Node, Deno, Bun, Cloudflare Workers and edge functions."
sidebar:
  order: 1
---

Install with your package manager:

```sh
npm install @sendgong/sdk
pnpm add @sendgong/sdk
yarn add @sendgong/sdk
bun add @sendgong/sdk
deno add jsr:@sendgong/sdk   # Deno, from JSR
```

The package has no dependencies and ships ESM and CommonJS with its types.
The same release is on [npm](https://www.npmjs.com/package/@sendgong/sdk)
and [JSR](https://jsr.io/@sendgong/sdk).

```ts
import { Sendgong, TestAddresses } from "@sendgong/sdk"

const sendgong = new Sendgong({ apiKey: process.env.SENDGONG_API_KEY })
const sent = await sendgong.messages.send({
  clientRef: "order-1042-shipped", // your id for this send: a retry never sends it twice
  recipient: { ref: "cust_1", phone: TestAddresses.sms.delivered },
  category: "utility",
  content: { sms: { senderId: "YourSender", text: "Your order is on its way." } },
})
```

- No dependencies; `fetch` only; ESM and CommonJS; Node 20+.
- Every operation is typed from the OpenAPI document; `sendgong.request(method,
  path, args)` reaches any of them.
- Typed errors with the stable `code`; retries with backoff for idempotent
  requests; `iterate()` for lists; `verifyWebhook()` for webhooks.
- Options: `baseUrl`, `timeoutMs`, `maxRetries`, `apiVersion`.

The package is published to npm and JSR once the release is cut.
