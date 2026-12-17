---
title: "Support"
description: "How to get help, what to include so it is quick, and what support can see."
---

Email **[support@sendgong.com](mailto:support@sendgong.com)**, in English or
French, from the address of a member of your workspace.

If sending stops working for everyone at once, check
[status.sendgong.com](https://status.sendgong.com) first: it shows the API,
the dashboard, these docs and the SMS networks we send through, checked every
minute, with their recent history.

Before you write, the [request log](/guides/request-logs/) in the portal
shows every request your keys made in the last 30 days, with its answer:
the cause is often there.

When you contact Sendgong support, include:

- the `X-Request-Id` of the answer (also `requestId` in every error body);
- the error `code` and status;
- the message id or `clientRef` of a send;
- whether it was a test or a live key. **Never send the key itself.**
- your workspace's name, what you expected and what happened instead.

Sendgong support can see your workspace, but changes it only while one of
its staff has opened access, with a reason, for at most an hour. The
portal's **Settings → Support access** lists every opening, and a member who
manages the account can end one at once. Every change support makes is in your audit log.
