---
title: "Webhook events"
description: "Every event Sendgong sends to your webhook endpoints, and the fields of each."
sidebar:
  order: 2
---

<!-- Generated from apps/sendgong/internal/adapters/httpapi; do not edit. -->

Subscribe an endpoint to events by name (`eventTypes` on `POST /v1/webhook-endpoints`); `payment.refund.*` and `payment.dispute.*` take a whole group. How to verify, dedupe and retry: [Webhooks](/guides/webhooks/). The API document has each event's schema under `webhooks`.

Every event since `message.status` is sent in an envelope:

```json
{
  "id": "0193b9a2-7c4e-7d10-9a6f-2b51c0d3e4f5",
  "type": "message.delivered",
  "version": 1,
  "occurredAt": "2026-12-14T09:30:00.000Z",
  "data": { }
}
```

The `payment.*` events are `{"event", "version", "data"}`, and the deprecated `message.status` is a flat body of its own.

| Event | When | Data |
| --- | --- | --- |
| `attempt.sent` | An attempt on one channel was accepted by the provider. | [AttemptEventPayload](#attempteventpayload) |
| `attempt.delivered` | The provider reports the attempt delivered. | [AttemptEventPayload](#attempteventpayload) |
| `attempt.read` | The recipient read the attempt (channels with read receipts). | [AttemptEventPayload](#attempteventpayload) |
| `attempt.failed` | The attempt failed; `attempt.willFallback` says whether the next channel is tried. | [AttemptEventPayload](#attempteventpayload) |
| `message.delivered` | The message is final: delivered on `finalChannel`. | [MessageEventPayload](#messageeventpayload) |
| `message.failed` | The message is final: every allowed channel failed, or it was cancelled or expired. | [MessageEventPayload](#messageeventpayload) |
| `message.status` | Deprecated: the flat status body of the single legacy webhook. Subscribe to attempt.* and message.* instead. | [MessageStatusEventPayload](#messagestatuseventpayload) |
| `inbound.received` | A customer wrote on WhatsApp or Telegram. Telegram messages omit `detail` and the media's `sha256` and `url`. | [InboundEventPayload](#inboundeventpayload) |
| `conversation.opened` | An inbox conversation opened. | [ConversationEventPayload](#conversationeventpayload) |
| `conversation.reopened` | A closed conversation reopened. | [ConversationEventPayload](#conversationeventpayload) |
| `conversation.closed` | A conversation was closed. | [ConversationEventPayload](#conversationeventpayload) |
| `conversation.assigned` | A conversation was assigned, or unassigned (`assigneeId` null). | [ConversationEventPayload](#conversationeventpayload) |
| `channel.bound` | A Telegram chat bound to a recipient through their deep link. | [ChannelBoundEventPayload](#channelboundeventpayload) |
| `channel.unbound` | A recipient's Telegram chat unbound (`reason` says why). | [ChannelUnboundEventPayload](#channelunboundeventpayload) |
| `channel.health_changed` | A sender's circuit opened (sends through it paused after repeated failures) or closed again. | [ChannelHealthEventPayload](#channelhealtheventpayload) |
| `channel.connection_changed` | One of your WhatsApp (linked device) numbers changed connection state, `from` to `to` (`reason` when there is one). | [ConnectionChangeEventPayload](#connectionchangeeventpayload) |
| `template.updated` | A WhatsApp template's status, category or quality changed at Meta. | [TemplateEventPayload](#templateeventpayload) |
| `verification.approved` | The recipient entered the right code. | [VerificationEventPayload](#verificationeventpayload) |
| `verification.expired` | The verification expired before a right code. | [VerificationEventPayload](#verificationeventpayload) |
| `verification.failed` | Too many wrong codes: the verification failed. | [VerificationEventPayload](#verificationeventpayload) |
| `payment_link.paid` | The pay link was paid (`late` when after it expired or was cancelled). | [PayLinkEventPayload](#paylinkeventpayload) |
| `payment_link.expired` | The pay link expired unpaid. | [PayLinkEventPayload](#paylinkeventpayload) |
| `payment_link.failed` | The payment failed at Paystack (`failure` says why). | [PayLinkEventPayload](#paylinkeventpayload) |
| `payment_link.mismatch` | Paystack reported a payment that does not match the link (amount or currency): check it in Paystack. | [PayLinkEventPayload](#paylinkeventpayload) |
| `push.device.invalidated` | A push provider reported a device's token dead and it was forgotten (never the token itself): the app should register a fresh one when it next runs. | [PushDeviceEventPayload](#pushdeviceeventpayload) |
| `push.credentials.invalid` | A push provider refused your own key (`provider`, key `version`): pushes through it stop until a new key is saved. | [PushCredentialsEventPayload](#pushcredentialseventpayload) |
| `email.domain.verified` | A sending domain was verified: email may now come from any address at it. | [SendingDomainEventPayload](#sendingdomaineventpayload) |
| `email.domain.failed` | A sending domain failed verification, or its records went missing for 72 hours: email from it is refused until a recheck verifies it again. | [SendingDomainEventPayload](#sendingdomaineventpayload) |
| `inapp.message.read` | A contact first read an in-app inbox message (once per item; never its text). | [InAppReadEventPayload](#inappreadeventpayload) |
| `account.balance_low` | A channel's posted balance fell below the workspace's low-balance warning level (once each time it falls through it; a top-up above the level re-arms it). | [BalanceLowEventPayload](#balanceloweventpayload) |
| `payment.fulfilled` | A credit purchase was paid and the credit added. | [PaymentFulfilledEventPayload](#paymentfulfilledeventpayload) |
| `payment.refund.pending` | A refund of a credit purchase started. | [PaymentReversalEventPayload](#paymentreversaleventpayload) |
| `payment.refund.processed` | A refund was paid out. | [PaymentReversalEventPayload](#paymentreversaleventpayload) |
| `payment.refund.failed` | A refund failed or was cancelled. | [PaymentReversalEventPayload](#paymentreversaleventpayload) |
| `payment.refund.review_required` | A refund needs Sendgong's review. | [PaymentReversalEventPayload](#paymentreversaleventpayload) |
| `payment.dispute.open` | The payer disputed a credit purchase. | [PaymentReversalEventPayload](#paymentreversaleventpayload) |
| `payment.dispute.won` | A dispute was decided for you. | [PaymentReversalEventPayload](#paymentreversaleventpayload) |
| `payment.dispute.lost` | A dispute was decided for the payer. | [PaymentReversalEventPayload](#paymentreversaleventpayload) |
| `payment.dispute.review_required` | A dispute needs Sendgong's review. | [PaymentReversalEventPayload](#paymentreversaleventpayload) |
| `webhook.test` | A test you sent (POST /v1/webhook-endpoints/{id}/test). Never sent otherwise. | [WebhookTestEventPayload](#webhooktesteventpayload) |

## AttemptEventPayload

| Field | Type | |
| --- | --- | --- |
| `attempt` | AttemptView | always |
| `clientRef` | string | always |
| `messageId` | string | always |
| `metadata` | object |  |
| `recipientRef` | string | always |
| `sequence` | integer | always |

## MessageEventPayload

| Field | Type | |
| --- | --- | --- |
| `attempts` | AttemptSummary[] | always |
| `clientRef` | string | always |
| `cost` | Cost | always |
| `failureReason` | string |  |
| `finalAttemptId` | string |  |
| `finalChannel` | string |  |
| `messageId` | string | always |
| `metadata` | object |  |
| `recipientRef` | string | always |
| `sequence` | integer | always |
| `status` | string | always |

## MessageStatusEventPayload

| Field | Type | |
| --- | --- | --- |
| `batchId` | string | always |
| `channel` | string | always |
| `messageId` | string | always |
| `reason` | string |  |
| `recipient` | string | always |
| `ref` | string |  |
| `smsId` | string | always |
| `status` | string | always |
| `timestamp` | string | always |

## InboundEventPayload

| Field | Type | |
| --- | --- | --- |
| `channel` | string | always |
| `detail` | any |  |
| `from` | string | always |
| `inboundId` | string | always |
| `media` | MediaView | always |
| `receivedAt` | string | always |
| `recipientRef` | string or null | always |
| `replyTo` | ReplyTo | always |
| `sender` | string | always |
| `serviceWindowExpiresAt` | string or null | always |
| `text` | string or null | always |
| `type` | string | always |

## ConversationEventPayload

| Field | Type | |
| --- | --- | --- |
| `assigneeId` | string or null | always |
| `channel` | string | always |
| `conversationId` | string | always |
| `occurredAt` | string | always |
| `recipientRef` | string or null | always |
| `status` | string | always |

## ChannelBoundEventPayload

| Field | Type | |
| --- | --- | --- |
| `address` | string | always |
| `bot` | string | always |
| `boundAt` | string | always |
| `channel` | string | always |
| `recipientRef` | string | always |
| `tokenId` | string | always |

## ChannelUnboundEventPayload

| Field | Type | |
| --- | --- | --- |
| `address` | string | always |
| `at` | string | always |
| `channel` | string | always |
| `reason` | string | always |
| `recipientRef` | string | always |

## ChannelHealthEventPayload

| Field | Type | |
| --- | --- | --- |
| `channel` | string | always |
| `circuit` | string | always |
| `messagingTier` | string or null | always |
| `qualityRating` | string or null | always |
| `sender` | string | always |
| `tierUsage` | number |  |

## ConnectionChangeEventPayload

| Field | Type | |
| --- | --- | --- |
| `channel` | string | always |
| `from` | string | always |
| `number` | string | always |
| `phone` | string |  |
| `reason` | string |  |
| `to` | string | always |

## TemplateEventPayload

| Field | Type | |
| --- | --- | --- |
| `category` | string | always |
| `language` | string | always |
| `name` | string | always |
| `qualityScore` | string or null | always |
| `reason` | string or null | always |
| `status` | string | always |
| `wabaId` | string | always |

## VerificationEventPayload

| Field | Type | |
| --- | --- | --- |
| `attempts` | integer | always |
| `channel` | string |  |
| `channels` | string[] | always |
| `createdAt` | string | always |
| `settledAt` | string | always |
| `status` | string | always |
| `verificationId` | string | always |

## PayLinkEventPayload

| Field | Type | |
| --- | --- | --- |
| `amountMinor` | integer | always |
| `broadcastId` | string | The broadcast that sent the message, if one did |
| `channel` | string | How it was paid (card, mobile_money), for paid |
| `createdAt` | string | always |
| `currency` | string | always |
| `expiresAt` | string | always |
| `failure` | string |  |
| `late` | boolean | Paid after the link expired or was cancelled |
| `messageId` | string |  |
| `payLinkId` | string | always |
| `reference` | string | always |
| `settledAt` | string | always |
| `status` | string | always |
| `transactionId` | string | Paystack's transaction id, for paid |

## PushDeviceEventPayload

| Field | Type | |
| --- | --- | --- |
| `at` | string | always |
| `deviceId` | string | always |
| `platform` | string | always |
| `provider` | string | always |
| `reason` | string | always |
| `recipientRef` | string | always |

## PushCredentialsEventPayload

| Field | Type | |
| --- | --- | --- |
| `at` | string | always |
| `provider` | string | always |
| `version` | integer | always |

## SendingDomainEventPayload

| Field | Type | |
| --- | --- | --- |
| `at` | string | always |
| `domainId` | string | always The sending domain's id |
| `failedReason` | string | Why it failed: not_verified_in_time, dkim_failed or records_missing |
| `name` | string | always The domain, in ASCII |
| `status` | string | always |

## InAppReadEventPayload

| Field | Type | |
| --- | --- | --- |
| `itemId` | string | always |
| `messageId` | string | always |
| `readAt` | string | always |
| `recipientRef` | string | always |

## BalanceLowEventPayload

| Field | Type | |
| --- | --- | --- |
| `balanceMinor` | integer | always The channel's posted balance after the capture, in minor units (pesewas for GHS). |
| `channel` | string | always The channel whose balance fell below the level. |
| `currency` | string | always ISO 4217 currency of the amounts. |
| `thresholdMinor` | integer | always The workspace's warning level, in minor units. |

## PaymentFulfilledEventPayload

| Field | Type | |
| --- | --- | --- |
| `channel` | string | always |
| `creditMinor` | string | always |
| `currency` | string | always |
| `eventId` | string | always |
| `feeMinor` | string | always |
| `occurredAt` | string | always |
| `priceMinor` | string | always |
| `purchaseId` | string | always |
| `quoteId` | string | always |
| `totalMinor` | string | always |
| `unitCount` | string | always |

## PaymentReversalEventPayload

| Field | Type | |
| --- | --- | --- |
| `amountMinor` | string | always |
| `channel` | string | always |
| `currency` | string | always |
| `entityId` | string | always The refund or dispute |
| `eventId` | string | always |
| `occurredAt` | string | always |
| `purchaseId` | string | always |
| `quantity` | string | always |
| `state` | string | always |

## WebhookTestEventPayload

| Field | Type | |
| --- | --- | --- |
| `endpointId` | string | always |
| `sentAt` | string | always |
