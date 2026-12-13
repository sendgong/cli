---
title: "Go"
description: "github.com/sendgong/sendgong-go: context-first, no dependencies, Go 1.23+."
sidebar:
  order: 2
---

```sh
go get github.com/sendgong/sendgong-go@latest
```

The package name is `sendgong`:

```go
import sendgong "github.com/sendgong/sendgong-go"
```

```go
client, err := sendgong.New(os.Getenv("SENDGONG_API_KEY"))
if err != nil {
	return err
}
sent, err := client.Messages.Send(ctx, sendgong.SendOutboundBody{
	ClientRef: "order-1042-shipped", // your id for this send: a retry never sends it twice
	Recipient: sendgong.OutboundRecipientBody{Ref: "cust_1", Phone: sendgong.Ptr("+233200000005")},
	Category:  sendgong.SendOutboundBodyCategoryUtility,
	Content:   sendgong.Content{Sms: &sendgong.SMSContent{SenderId: "YourSender", Text: sendgong.Ptr("Hello")}},
})
```

- Options: `WithBaseURL`, `WithHTTPClient`, `WithTimeout`, `WithMaxRetries`,
  `WithAPIVersion`, `WithOnRequest` (telemetry; never sees the key or bodies).
- Errors: `errors.Is(err, sendgong.ErrRateLimit)` and the other `Err*` kinds,
  or `errors.As` into `*sendgong.APIError` for the status, code, field
  errors, request id and `Retry-After`.
- Lists: `for m, err := range client.Messages.Iterate(ctx, params)`.
- Webhooks: `sendgong.VerifyWebhook(body, r.Header, secret)`.
- Any operation: `client.Do(ctx, method, path, query, body, &out)`.

The source is at [github.com/sendgong/sendgong-go](https://github.com/sendgong/sendgong-go).
