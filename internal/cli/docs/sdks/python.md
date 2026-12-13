---
title: "Python"
description: "sendgong: sync and async (asyncio or trio), httpx and pydantic v2, typed, Python 3.10+."
sidebar:
  order: 3
---

Install with your package manager:

```sh
pip install sendgong
uv add sendgong
poetry add sendgong
```

The package is `sendgong` on [PyPI](https://pypi.org/project/sendgong/);
you import it as `sendgong`.

```python
import os
from sendgong import Client

with Client(os.environ["SENDGONG_API_KEY"]) as client:
    sent = client.messages.send({
        "clientRef": "order-1042-shipped",  # your id for this send: a retry never sends it twice
        "recipient": {"ref": "cust_1", "phone": "+233200000005"},
        "category": "utility",
        "content": {"sms": {"senderId": "YourSender", "text": "Hello"}},
    })
```

`AsyncClient` has the same calls, awaited: `await client.messages.get(id)`,
`async for m in client.messages.iterate(status="delivered")`.

- Options: `base_url`, `timeout`, `max_retries`, `api_version`,
  `http_client` (your own httpx client), `on_request` (telemetry; never sees
  the key or bodies).
- Inputs: a model from `sendgong.models` or a dict with the API's names.
  Responses are pydantic models that keep fields added later.
- Errors: `except sendgong.RateLimitError as e` and one class per kind, all
  `APIError` with `status`, `code`, `fields`, `request_id` and
  `retry_after`.
- Webhooks: `sendgong.verify_webhook(raw_body, request.headers, secret)`.
- Any operation: `client.request("GET", sendgong.path("/v1/outbound-messages/{id}", message_id))`.

The package is published with the first release.
