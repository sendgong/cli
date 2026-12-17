---
title: "Error codes"
description: "Every code an API error can carry, its status and what to do."
sidebar:
  order: 1
---

<!-- Generated from apps/sendgong/internal/adapters/httpapi; do not edit. -->

Every error is an [RFC 9457 problem](/guides/errors/) with a `code`. Branch on the code, never on `detail`: codes are stable within an API version, and a new one can be added at any time, so treat an unknown code by its status.

## Generic codes

A problem carries its status's own code when nothing more specific applies.

| Code | Status | Meaning |
| --- | --- | --- |
| `bad_request` | 400 | The request could not be read: the body is not JSON, or a header or parameter is malformed. Fix the request; repeating it unchanged fails again. |
| `unauthenticated` | 401 | No API key was sent, or the key is wrong, revoked or expired. Send `Authorization: Bearer <api key>` with a current key. |
| `insufficient_balance` | 402 | The channel's balance cannot pay for this send. Top up the channel, or send on another. |
| `forbidden` | 403 | The credential may not do this: an API key without the scope the operation needs (`detail` names it), or an operation not open to this kind of credential. |
| `not_found` | 404 | Nothing with this id exists in your workspace, in this mode. Another workspace's ids are not found either: the answer never says whether they exist. |
| `method_not_allowed` | 405 | The path exists but not with this method. |
| `not_acceptable` | 406 | The `Accept` header asks for a format the operation does not produce. Accept `application/json`. |
| `conflict` | 409 | The request conflicts with the current state of what it changes. Read it again, then decide. |
| `validation_failed` | 409, 422 | A value is missing, malformed or out of range. `errors[]` names each refused field by `location` (for example `body.recipient.phone`) with a `message`. |
| `request_too_large` | 413 | The body is larger than the operation accepts (the operation's description gives its limit). Send less per request. |
| `unsupported_media_type` | 415 | The body's `Content-Type` is not one the operation accepts. |
| `rate_limited` | 429 | Too many requests for now: your API key's request rate, or a limit on what the request asks for. Wait `Retry-After` seconds, then retry the same request. |
| `internal_error` | 500 | Something failed on Sendgong's side. Retry with the same `Idempotency-Key` or `clientRef`; quote `requestId` to support if it persists. |
| `unavailable` | 503 | Sendgong or something it depends on cannot answer now. Retry with backoff, with the same `Idempotency-Key` or `clientRef`. |

## Specific codes

| Code | Status | Meaning |
| --- | --- | --- |
| `api_key_network_refused` | 403 | The API key has an IP allowlist and this request came from outside it. Call from an allowed network, or change the key's allowed networks in the portal (API keys). |
| `assignee_invalid` | 422 | The assignee must be an active member of this workspace whose role reads the inbox. |
| `batch_jobs_busy` | 429 | Your account has as many background batch jobs running as it may. Wait for one to finish. |
| `batch_quota_exceeded` | 429 | The batch would go over your messages-per-minute quota. Wait `Retry-After` seconds or send fewer at a time. |
| `billing_blocked` | 409 | Buying credit is blocked for this account. Contact support. |
| `broadcast_held_for_review` | 409 | The broadcast is held for review: a new workspace's message that looks like a login or payment lure waits until an operator releases or rejects it. It cannot be resumed meanwhile; contact support@sendgong.com. |
| `broadcast_not_cancellable` | 409 | The broadcast has finished or failed: nothing is left to cancel. |
| `broadcast_not_resumable` | 409 | Only a stopped broadcast resumes. |
| `broadcast_pay_links_expiring` | 409 | The broadcast's pay links would expire less than 15 minutes after the last of its remaining messages can start, so it cannot resume. Cancel it and start another with a later payLink.expiresAt. |
| `broadcasts_busy` | 429 | Your account has as many broadcasts sending as it may. Wait for one to finish. |
| `bulk_email_needs_dmarc` | 403 | Bulk email needs a DMARC record on the sending domain: publish the one shown on the domain, then recheck it. |
| `bulk_email_needs_opt_out` | 403 | Bulk email needs an opt-out link in every email: turn on optOutLink, or send the list as a broadcast. |
| `bulk_email_not_enabled` | 403 | Broadcasts and batches over 100 recipients from the workspace's own domains need bulk email switched on: ask support. |
| `channel_not_configured` | 422 | None of the requested channels is set up for your account (no provider, bot or connected number). Connect the channel first. |
| `channel_unavailable` | 409, 422 | The channel is not offered on this deployment or for this account right now. |
| `client_ref_conflict` | 409 | This `clientRef` was already used for a different message, batch job or broadcast. Look the original up by `clientRef`, or use a new one for a new send. |
| `contact_field_invalid` | 409, 422 | The contact field definition is not valid, or the field is being removed (its key is free once its values are cleared). A field's type cannot change. |
| `contact_field_limit` | 409, 422 | A workspace has at most 50 contact fields. |
| `contact_field_unknown` | 422 | No contact field has this key. |
| `contact_group_in_use` | 409 | A smart group tests this group: change or delete those smart groups (named in the detail) first. |
| `contact_group_invalid` | 409, 422 | The group is not valid: a name another group has (ignoring case), a name or description out of bounds, a group being removed, or refs and an audience given together. |
| `contact_group_limit` | 409 | A workspace has at most 500 named groups. |
| `contact_tag_invalid` | 422 | A group key (tag) is 1 to 32 of `a-z 0-9 _ -`, starting with a letter or digit; a contact is in at most 50 groups. |
| `content_without_channel` | 422 | The content names a channel the send may not use (for example `content.email` without `email` in `channels`). |
| `conversation_closed` | 409 | The conversation is closed. Reopen it to reply. |
| `conversation_unreachable` | 409 | This person can no longer be reached from this conversation: the number or bot they wrote to is no longer connected, or WhatsApp refused the number. |
| `cursor_expired` | 422 | The page the cursor points after no longer exists (its message was deleted under the retention policy). List again from the first page. |
| `domain_claimed` | 409 | This workspace already has the domain, or another workspace has verified it. A domain is verified for one workspace at a time; contact support if it is yours. |
| `domain_invalid` | 422 | The domain name is not one that can send email: use a full domain such as example.com, not an address, an IP address or a public suffix such as co.uk. |
| `domain_limit_reached` | 409 | The workspace has as many sending domains as it may: remove one first, or ask support to raise the limit. |
| `domain_not_verified` | 403 | The from address is not at a verified sending domain of the workspace, nor an approved sender. Verify the domain under Domains first. |
| `domains_live_only` | 409 | Sending domains are managed in live mode: use a live API key or switch the portal to live. |
| `email_daily_cap_reached` | 429 | Today's limit for email from the workspace's own domains is reached while sending warms up. Retry-After says when it resets (midnight UTC); the limit rises step by step while bounces and complaints stay low. |
| `email_sending_paused` | 403 | Email from the workspace's own domains is paused after too many bounces or spam complaints. Clean the list, then ask support to reinstate it; email from Sendgong's addresses still works. |
| `export_rate_limited` | 429 | Too many subject-access exports from this workspace this hour (at most 120). Retry after Retry-After seconds. |
| `gateway_unavailable` | 409, 503 | Payments are not available right now on this deployment. Try again later. |
| `idempotency_conflict` | 409 | This `Idempotency-Key` started a checkout for a different quote or payer. Use a new key for a new checkout. |
| `idempotency_key_conflict` | 409 | This `Idempotency-Key` was used in the last 24 hours with a different request (another operation or body). Use a new key for a new request. |
| `idempotency_key_invalid` | 422 | `Idempotency-Key` must be 1 to 255 printable ASCII characters. |
| `idempotency_request_in_progress` | 409 | A request with this `Idempotency-Key` is still running. Wait `Retry-After` seconds and retry: you will get its answer. |
| `media_duplicate` | 409 | This file is already stored. |
| `media_too_large` | 413, 422 | The file is larger than 100 MiB, or than the channel accepts. |
| `media_unavailable` | 409, 422 | The mediaId names no file of this account in this mode, or the file has expired: upload it again with POST /v1/media. 409 when resuming a broadcast whose attachment has expired meanwhile. |
| `media_unsupported` | 415, 422 | The file is empty, or its content is not a supported type (the type is read from the bytes, not from `Content-Type`). |
| `media_unsupported_by_channel` | 422 | A channel that would send the file does not take its type or size, or a caption on it. `detail` says which channel and limit. |
| `message_not_cancellable` | 409 | The message has finished (delivered, failed or expired): there is nothing left to stop. |
| `no_deliverable_channel` | 422 | None of the channels the send may use has an address for this recipient. Give the recipient an address on one of them, or allow another channel. |
| `no_recipients` | 422 | No one can be sent to: no contact matches the audience, or no row of the list can be sent to. |
| `opt_out_link_off` | 422 | The text asks for `{{opt_out_url}}` but the opt-out link is off. Turn `optOutLink` on. |
| `opt_out_required` | 422 | Marketing SMS must carry an opt-out link: send it with optOutLink true (the link goes where the text says {{opt_out_url}}, or on its own line at the end), or choose the utility category if the message is transactional. |
| `otp_cooldown` | 429 | A passcode was already sent to this destination. Wait `Retry-After` seconds. |
| `paylink_missing` | 422 | The text asks for `{{pay_link}}`: say what to ask each recipient for in `payLink`. |
| `paylink_not_cancellable` | 409 | The pay link is already paid, expired or cancelled. |
| `paylink_payer_email_needed` | 422 | Paystack's checkout here needs each payer's email: send to a list with an email column. |
| `paylink_reference_conflict` | 409, 422 | This reference was already used for another pay link. |
| `paylink_sensitive_message` | 422 | A sensitive or authentication message cannot carry a pay link. |
| `paylink_token_missing` | 422 | A message with a pay link needs `{{pay_link}}` in its text, where the link goes. |
| `paylinks_not_connected` | 409, 422 | Connect a Paystack account that Paystack has accepted first. |
| `paystack_key_environment` | 409, 422 | The connected Paystack key is for the other mode (test or live). |
| `paystack_not_connected` | 404 | No Paystack account is connected. An owner or admin connects one in the portal. |
| `push_credentials_invalid` | 422 | The push key is not one the provider issues: a Firebase service account JSON file, or an APNs .p8 key with its 10-character key and team ids and the app's bundle id. `detail` says which part. |
| `push_not_configured` | 422 | The platform's push app has no keys on this deployment: save your own FCM or APNs key instead. |
| `push_token_invalid` | 422 | The device token is not one the provider issues (an FCM registration token, or an APNs device token as hex). Register the token the app got from the provider. |
| `quote_expired` | 422 | The quote's time to buy has passed. Ask for a new quote. |
| `receipt_timeout_unsupported` | 422 | Email has no delivery receipts, so a receipt timeout would fall back after every successful send: omit it for email. |
| `recipient_erased` | 409 | The event is about a recipient who was erased, so it is not sent again. |
| `recipient_list_unavailable` | 409, 422 | This list was already sent or has expired. Upload it again. |
| `recipient_opted_out` | 422 | The recipient opted out of every channel this send could use. |
| `recipient_ref_invalid` | 422 | A recipient `ref` is 1 to 128 of `A-Z a-z 0-9 _ : . -`, and never an email address or a phone number: refs must not carry personal data. |
| `recipient_ref_reserved` | 409 | This recipient belongs to an inbox conversation: reply in the conversation instead (POST /v1/conversations/{id}/messages). |
| `report_content_forbidden` | 403 | The report holds message text and full addresses, which your role cannot read: ask for a report of your own. |
| `report_expired` | 409 | Reports are kept 7 days: ask for a new one. |
| `report_not_ready` | 409 | The report's files are still being made: poll GET /v1/reports/{id} until state is ready. |
| `report_period_invalid` | 422 | Choose a report period that starts before it ends, is not in the future and covers at most 93 days. |
| `report_render_failed` | 422 | As a failed report's errorCode: the files could not be made. Ask again; if it keeps failing, contact support. |
| `report_too_large` | 422 | As a failed report's errorCode: the period holds more than 200,000 messages. Choose a shorter period or narrow the filters. |
| `reports_busy` | 409 | Three reports are already being made: wait for one to finish, then ask again. |
| `reports_unavailable` | 422, 503 | Delivery reports are not available on this deployment right now. As a failed report's errorCode: try again later. |
| `risk_not_acknowledged` | 409 | Accept the current WhatsApp (linked device) risk notice first (GET /v1/whatsapp-unofficial/risk-notice). |
| `rows_missing_values` | 422 | Some rows have no value for a variable the text uses. Fill them, or skip them. |
| `sandbox_address_required` | 422 | A test key sends only to synthetic addresses: use those from GET /v1/test-addresses. |
| `sandbox_mode_changed` | 409 | Your account switched between test and live while the request ran. Retry it. |
| `schedule_invalid` | 422 | The schedule cannot be kept: an unknown time zone, a start in the past or too far ahead, a malformed local time, or a throttle out of range. `errors[].location` names the field. |
| `segment_invalid` | 409, 422 | The segment is not valid: a name already used, too many segments (at most 100), or a condition that cannot be met. |
| `sender_id_not_allowed` | 422 | The SMS sender ID (or email sender) is not registered and approved for your account. Use an approved one, or request it in the portal. |
| `spend_cap_reached` | 429 | The workspace's daily spend cap is reached. It resets at midnight UTC (`Retry-After`), or when an owner raises the cap in the portal. |
| `stray_braces` | 422 | The text has braces that are not a variable: they would be sent as typed. |
| `subscriber_token_required` | 403 | The in-app inbox feed takes a subscriber token (`sgit_`, from POST /v1/inapp/tokens) only, never an API key: mint one on your backend and give it to the contact's app. |
| `telegram_binding_only` | 422 | A Telegram address is set only when the person starts your bot through their deep link (POST /v1/telegram/link-tokens), never directly. |
| `telegram_link_rate_limited` | 429 | Too many Telegram links issued for this recipient. Wait `Retry-After` seconds. |
| `telegram_not_configured` | 409 | No Telegram bot is connected to your account. |
| `template_exists` | 409 | A template with this name already exists on this channel. |
| `template_field_unknown` | 422 | The text uses a variable no recipient has. Add it to the list or contacts, or give it a fallback as `{{name\|…}}`. |
| `template_managed_at_meta` | 422 | This WhatsApp template is held by Meta: delete it in WhatsApp Manager, and the next sync removes it here. |
| `template_not_supported` | 422 | Templates exist only on WhatsApp numbers connected through Meta. Reply with text. |
| `template_params_invalid` | 422 | The template's variables do not match what it needs: a missing, unknown, too long or malformed value. `detail` says which. |
| `template_unavailable` | 422 | The template does not exist on this channel, or is not approved for sending yet. |
| `test_credit_live_mode` | 409 | Test credit is for test mode only. Use a test key. |
| `unsupported_api_version` | 400, 422 | `Sendgong-Version` (or a key's pinned version) names a version the API does not have. `detail` lists the supported ones. |
| `verification_bad_code_ceiling` | 429 | Too many wrong codes for this number. Wait `Retry-After` seconds. |
| `verification_channel_unavailable` | 422 | No channel of the verify settings can reach this recipient, or the settings' sender ID is not allowed for your account. |
| `verification_country_not_allowed` | 403 | Verifications to this country are not allowed for your account (verify settings). |
| `verification_not_pending` | 409 | The verification is no longer waiting for a code: approved, expired, failed or cancelled. Start a new one. |
| `verification_number_velocity` | 429 | Too many verifications to this number. Wait `Retry-After` seconds. |
| `verification_resend_cooldown` | 429 | A code was sent to this number moments ago. Wait `Retry-After` seconds before sending another. |
| `verification_tenant_velocity` | 429 | Too many verifications for your account. Wait `Retry-After` seconds. |
| `webhook_endpoint_limit` | 409 | A workspace has at most 10 webhook endpoints. Remove one first. |
| `whatsapp_live_only` | 409 | WhatsApp Business is connected in live mode. Use a live key. |
| `whatsapp_number_taken` | 409 | This WhatsApp Business number is already connected to another account. |
| `whatsapp_unofficial_live_only` | 409 | WhatsApp numbers are connected in live mode. Use a live key. |
| `whatsapp_unofficial_not_configured` | 409 | Connect a WhatsApp (linked device) number first. |
| `whatsapp_unofficial_number_limit` | 409 | Your account has its maximum number of WhatsApp (linked device) numbers. |
| `whatsapp_unofficial_number_mismatch` | 409 | The phone that was linked is not the number being connected. Link it from the right phone. |
| `whatsapp_unofficial_number_taken` | 409 | This number is already connected, to your account or another. |
| `whatsapp_window_closed` | 409 | The person last wrote more than 24 hours ago: WhatsApp allows only an approved template until they write again. |
