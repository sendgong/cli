---
title: "Push notifications"
description: "Send push notifications to Android, iOS and web apps with your own Firebase and Apple keys, and fall back to the in-app inbox and SMS."
sidebar:
  order: 11
---

The `push` channel sends a notification to every device registered for one
of your contacts, through Firebase Cloud Messaging (Android, web, and iOS
through Firebase) or the Apple Push Notification service (iOS). It is a
channel like any other: list it in `channels` and the router falls back to
the next one when push cannot reach the person.

```sh
curl https://api.sendgong.com/v1/outbound-messages \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  -d '{
    "clientRef": "order-KP-1042-shipped",
    "recipient": { "ref": "cust_8812", "phone": "+233200000005" },
    "category": "utility",
    "channels": ["push", "inapp", "sms"],
    "content": {
      "push":  { "title": "Order shipped", "body": "Your order KP-1042 is on its way.", "data": { "orderId": "KP-1042" } },
      "inapp": { "title": "Order shipped", "body": "Your order KP-1042 is on its way.", "actionUrl": "https://kentepay.example/orders/KP-1042" },
      "sms":   { "senderId": "KentePay", "text": "Your order KP-1042 is on its way." }
    }
  }'
```

## The steps

1. **Keys.** Save your Firebase service account, your Apple `.p8` key, or
   both (`PUT /v1/push/credentials/fcm`, `PUT /v1/push/credentials/apns`).
2. **Devices.** When a signed-in person's app gets a push token, your backend
   registers it against that contact (`POST /v1/push/devices`).
3. **Send.** `POST /v1/outbound-messages` with `content.push`.

Push and the [in-app inbox](/guides/inapp-inbox/) are new (see the
[changelog](/changelog/)) and are switched on per deployment. Until push is on, every push route (devices
and keys) and a `push` step answer `422` `channel_unavailable` (operators:
`OUTBOUND_PUSH_ENABLED`, off by default). `GET /v1/channels` shows push
enabled only once your workspace has a usable key.

## Your push keys

Sendgong sends with your own keys, so notifications come from your app and
your Firebase or Apple account keeps its own limits and reports. Saving or
removing a key needs an API key with `channels:manage`, or in the portal an
owner or admin who confirms with their passkey (developers can read the keys,
not change them); each change is audited. Keys are stored encrypted and never returned: reads show only their
ids.

### Firebase (FCM)

1. In the [Firebase console](https://console.firebase.google.com), open your
   project, then **Project settings › Service accounts**.
2. Choose **Generate new private key**. A JSON file downloads: it is the key,
   so keep it out of source control.
3. Make sure **Cloud Messaging API (V1)** is enabled under **Project
   settings › Cloud Messaging** (it is for new projects).

Send the file's text, as a string, in `serviceAccountJson` (at most 16 KiB):

```sh
curl -X PUT https://api.sendgong.com/v1/push/credentials/fcm \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  --data "$(jq -n --rawfile sa service-account.json '{serviceAccountJson: $sa}')"
# 200 {"provider": "fcm", "version": 1, "status": "active",
#      "hint": {"projectId": "kente-pay", "clientEmail": "push@kente-pay.iam.gserviceaccount.com", "keyId": "3f1c…"}, "updatedAt": "…"}
```

The file's `token_uri` is ignored: access tokens are always minted at
Google's own endpoint. For iOS apps that use the Firebase SDK, upload your
APNs key to Firebase (**Project settings › Cloud Messaging › Apple app
configuration**) and register their tokens as `fcm`. Web apps get their
token from the Firebase JavaScript SDK, with your project's web push
certificate (VAPID key), and are registered as `fcm` with platform `web`.

### Apple (APNs)

1. In [Apple Developer](https://developer.apple.com/account), open
   **Certificates, Identifiers & Profiles › Keys** and add a key with
   **Apple Push Notifications service (APNs)** enabled.
2. Download `AuthKey_<KEYID>.p8`. Apple lets you download it only once.
3. Note the **Key ID** (10 characters, shown with the key) and your **Team
   ID** (10 characters, under **Membership details**).

```sh
curl -X PUT https://api.sendgong.com/v1/push/credentials/apns \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  --data "$(jq -n --rawfile pk AuthKey_ABC123DEFG.p8 \
    '{keyId: "ABC123DEFG", teamId: "TEAM123456", bundleId: "com.kentepay.app", environment: "production", privateKey: $pk}')"
```

| Field | |
| --- | --- |
| `keyId`, `teamId` | 10 characters each |
| `bundleId` | your app's bundle id, sent as `apns-topic` |
| `environment` | `sandbox` for builds run from Xcode, `production` for TestFlight and the App Store |
| `privateKey` | the `.p8` file's text (PEM) |

With the SDKs:

```ts
import { readFile } from "node:fs/promises"

await sendgong.pushCredentials.setFcm(await readFile("service-account.json", "utf8"))
await sendgong.pushCredentials.setApns({
  keyId: "ABC123DEFG", teamId: "TEAM123456", bundleId: "com.kentepay.app",
  environment: "production", privateKey: await readFile("AuthKey_ABC123DEFG.p8", "utf8"),
})
```

```go
sa, err := os.ReadFile("service-account.json")
if err != nil {
	return err
}
if _, err := client.PushCredentials.SetFCM(ctx, string(sa)); err != nil {
	return err
}
p8, err := os.ReadFile("AuthKey_ABC123DEFG.p8")
if err != nil {
	return err
}
_, err = client.PushCredentials.SetAPNs(ctx, sendgong.PutAPNsCredentialBody{
	KeyId: "ABC123DEFG", TeamId: "TEAM123456", BundleId: "com.kentepay.app",
	Environment: "production", PrivateKey: string(p8),
})
```

```python
from pathlib import Path

client.push_credentials.set_fcm(Path("service-account.json").read_text())
client.push_credentials.set_apns({
    "keyId": "ABC123DEFG", "teamId": "TEAM123456", "bundleId": "com.kentepay.app",
    "environment": "production", "privateKey": Path("AuthKey_ABC123DEFG.p8").read_text(),
})
```

### Read and remove

`GET /v1/push/credentials` shows where keys come from (`source`) and each
provider's `version`, `status` and `hint`:

```json
{
  "source": "tenant",
  "allowSensitive": false,
  "credentials": [
    { "provider": "apns", "version": 1, "status": "active",
      "hint": { "keyId": "ABC123DEFG", "teamId": "TEAM123456", "bundleId": "com.kentepay.app", "environment": "production" },
      "updatedAt": "2026-12-14T09:00:00Z" }
  ]
}
```

`DELETE /v1/push/credentials/{provider}` (`fcm` or `apns`) removes a key:
push through that provider stops, and the router skips it as
`channel_unavailable`. Its sending state (back-off after provider errors,
rate pacing) goes with it, so a key saved later starts afresh.

The read also carries `allowSensitive`: see
[Sensitive messages](#sensitive-messages).

### Rotate a key

Save the new key with the same `PUT`. It replaces the old one and raises
`version`. Versions never repeat: removing a key and saving one later
continues the count. Every send that starts afterwards uses the new key; a send
already under way finishes with the key it started with, and a refusal of
the old key can never mark the new one invalid. Revoke the old key in the
Firebase or Apple console once the new one is saved.

### A refused key

When Firebase or Apple refuses your key (revoked, wrong team, deleted
service account), it becomes `status: "invalid"` with `invalidAt`, push
through that provider is skipped as `channel_unavailable` so the message
falls back, and your endpoints receive `push.credentials.invalid`
(`provider`, `version`, `at`). It stays invalid until you save a new key.

### Codeinsyt products: the platform push app

Codeinsyt's own products can send through the platform's push app instead
of their own keys. Only a Sendgong operator can switch a workspace to it;
there is no API key route for it. `GET /v1/push/credentials` then answers
`source: "platform"`, with `platform` naming the providers the platform app
has keys for. Every other workspace uses its own keys (`source: "tenant"`).

## Register devices

Your app gets a token from Firebase (`getToken()`) or Apple
(`registerForRemoteNotifications`) and sends it to **your backend**, after
your own sign-in. Your backend registers it with a key holding
`push:manage`. Never put that key in an app: it can register a device for
anyone.

```sh
curl https://api.sendgong.com/v1/push/devices \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  -d '{"recipientRef": "cust_8812", "provider": "fcm", "platform": "android",
       "token": "fYk2Rq0xSyuthetic-fcm-registration-token-for-docs_0123456789", "appId": "com.kentepay.app"}'
# 201 {"id": "…", "recipientRef": "cust_8812", "provider": "fcm", "platform": "android",
#      "tokenHint": "…456789", "appId": "com.kentepay.app", "createdAt": "…", "lastSeenAt": "…"}
```

| Field | |
| --- | --- |
| `recipientRef` | your id for the contact; created when new |
| `provider` | `fcm` (Android, web, iOS through Firebase) or `apns` (iOS) |
| `platform` | `android`, `ios` or `web` |
| `token` | the provider's registration token (an APNs token as hex), 32 to 4,096 characters |
| `appId` | optional: your app or bundle id, for your own bookkeeping |

```ts
const device = await sendgong.pushDevices.register({
  recipientRef: "cust_8812", provider: "fcm", platform: "android", token: fcmToken, appId: "com.kentepay.app",
})
// signing out
await sendgong.pushDevices.unregister("fcm", fcmToken)
```

```go
device, err := client.PushDevices.Register(ctx, sendgong.RegisterPushDeviceBody{
	RecipientRef: "cust_8812",
	Provider:     sendgong.RegisterPushDeviceBodyProviderFcm,
	Platform:     sendgong.RegisterPushDeviceBodyPlatformAndroid,
	Token:        fcmToken,
	AppId:        sendgong.Ptr("com.kentepay.app"),
})
```

```python
device = client.push_devices.register({
    "recipientRef": "cust_8812", "provider": "fcm", "platform": "android",
    "token": fcm_token, "appId": "com.kentepay.app",
})
client.push_devices.unregister("fcm", fcm_token)  # signing out
```

A new token answers `201`. A token Sendgong already knows answers `200`:
it is refreshed (`lastSeenAt`), and moved to this contact if another one
held it, as when someone else signs in on the same phone. Register again
whenever the app starts or the provider rotates its token.

A contact keeps at most **10 devices**; registering an eleventh forgets the
least recently seen. The token is stored encrypted and never returned:
`tokenHint` is its last six characters.

| | |
| --- | --- |
| `GET /v1/push/devices?recipientRef=cust_8812` | the contact's devices, most recently seen first |
| `DELETE /v1/push/devices/{id}` | forget one device (`204`) |
| `POST /v1/push/devices/unregister` | forget a device by `provider` and `token` (`204`), for an app signing out; an unknown token is `404` |

Another workspace's contact or device is `404`.

## Send

`content.push` takes:

| Field | |
| --- | --- |
| `body` | 1 to 2,048 characters, required |
| `title` | at most 256 characters |
| `data` | at most 20 string pairs, 3,000 bytes in all, handed to your app |
| `imageUrl` | a public `https` image, shown where the platform supports it |
| `collapseKey` | at most 64 characters: a newer push with the same key replaces an undelivered older one |
| `sound` | `true` plays the default sound |
| `badge` | iOS app icon badge, 0 to 99,999 |
| `ttlSeconds` | how long the provider keeps it for an offline device, 0 to 2,419,200; default the provider's (four weeks) |

Firebase and Apple cap a notification at 4 KiB, so the notification as they
receive it (`title`, `body`, `data` and `imageUrl`, measured as the JSON
sent to each provider, escaping included) must fit in **4,096 bytes**;
otherwise the send is refused `422` `validation_failed` on `content.push`.
Characters that JSON escapes (quotes, backslashes, some symbols) count for more
than one byte, so keep a margin. With `trackLinks`, links in `title` and
`body` become tracked links, which can be longer than yours: the limit holds
for the notification after that, and `data` values are never rewritten (your
app routes on them), except `{{opt_out_url}}` where you put it.

`data` keys are letters, digits, `_`, `.` and `-`. Firebase and Apple
reserve some names, so these are refused (`422`), in any mix of upper and
lower case:

- keys starting `google` or `gcm` (Firebase's reserved words; `googleId`
  too), or `aps`;
- `from`, `notification`, `message_type` and `collapse_key`.

Values are strings: encode anything else yourself.

### What "sent" means

A push goes to every registered device of the contact at once. Firebase and
Apple confirm that they **accepted** it, not that it reached the screen, so
push has no delivery receipt: once a provider accepts it for at least one
device, the message ends **`sent`** and the chain stops there.

The next channel starts only when push could not be handed over:

| Push step | Outcome |
| --- | --- |
| the contact has no device | skipped `no_address`, no charge |
| no usable key for any of the contact's devices | skipped `channel_unavailable` |
| every device's token is dead | failed, and the next channel starts; the devices are forgotten (below) |
| the provider refuses the push (such as a set-up mistake, below) | failed `provider_rejected` with the provider's code, and the next channel starts |
| a provider accepted it | `sent`, final |

So `["push", "inapp", "sms"]` reaches a person with the app installed by
push, someone who signed in on the web but never allowed notifications by
the [in-app inbox](/guides/inapp-inbox/), and everyone else by SMS. To put a
message in the inbox **and** push it, send two messages.

[Webhooks](/guides/webhooks/) report the push attempt as `attempt.sent`,
never `attempt.delivered`.

## Sensitive messages

A push notification shows on a lock screen, to whoever holds the phone. So
by default Sendgong refuses to push a **sensitive** message or any
`authentication` message (one-time codes): a send of one with
`content.push` answers `422` `validation_failed` on `content.push`. Leave
push out of such a send, or use [Verify](/guides/verify/) for codes.

If your app hides notification content on the lock screen and you accept
the risk, turn it on with a key holding `channels:manage`, or in the portal as
an owner or admin with a passkey confirmation (each change is audited):

```sh
curl -X PUT https://api.sendgong.com/v1/push/settings \
  -H "Authorization: Bearer $SENDGONG_API_KEY" -H "Content-Type: application/json" \
  -d '{"allowSensitive": true}'
# 200 {"source": "tenant", "allowSensitive": true, "credentials": [ … ]}
```

```ts
await sendgong.pushCredentials.setSettings({ allowSensitive: true })
```

```go
_, err := client.PushCredentials.SetSettings(ctx, sendgong.PushSettingsBody{AllowSensitive: true})
```

```python
client.push_credentials.set_settings(allow_sensitive=True)
```

It answers the same body as `GET /v1/push/credentials`. Turning it off again
(`{"allowSensitive": false}`) applies at once: a sensitive message already
queued skips its push step if it has not been sent yet, and goes on to the
next channel. The [in-app inbox](/guides/inapp-inbox/) never takes sensitive
messages, whatever this setting.

### In the portal

Open a contact under **Audience** (Contacts) and choose **Devices** to see
the phones and browsers its app registered: platform, provider, app, the
token's last six characters, when it was added and last seen. Tokens never
reach the browser. Anyone on the team can look (the API takes
`push:manage` or `contacts:read` for `GET /v1/push/devices`); owners,
admins and developers can remove a device, and the audit log records who
did. The tab follows the portal's test or live mode, and shows only once
push is offered.

## Dead tokens

Only a definitive answer that a token is gone forgets a device:

| Provider | Answer |
| --- | --- |
| Firebase | `UNREGISTERED`; `INVALID_ARGUMENT` naming the registration token |
| Apple | `410` `Unregistered`, or `ExpiredToken` |

A Firebase `404` without `UNREGISTERED` is not about the token: it means the
project or address is wrong, so no device is forgotten (see
[Set-up mistakes](#set-up-mistakes)).

Apple dates a `410` with the time it last found the token invalid. A device
registered again after that time is kept: the app has renewed the token
since. (A push accepted after that time does not count; only a registration
does.)

Sendgong then forgets that device at once and sends
`push.device.invalidated`:

```json
{ "deviceId": "0193b2c0-6a10-7b44-9c2d-1e3f5a7b9c01", "recipientRef": "cust_8812",
  "provider": "fcm", "platform": "android", "reason": "push_token_invalid", "at": "2026-12-14T09:00:00Z" }
```

Nothing for you to clean up: the app registers a fresh token the next time
it runs. An accepted push or a registration keeps a device (its
`lastSeenAt` moves on, at most once a day for pushes); a device with neither
for 270 days is forgotten.

### Set-up mistakes

These answers mean the token and the key do not match, not that the token
is dead. The device is kept, your key stays `active`, and the push step
fails `provider_rejected` with the provider's code, so the message falls
back to the next channel. Fix the set-up:

| Code | Check |
| --- | --- |
| `SENDER_ID_MISMATCH` (Firebase) | the token comes from another Firebase project than your service account's |
| `404` without `UNREGISTERED` (Firebase) | the service account's `project_id`: a wrong or deleted Firebase project; no device is forgotten |
| `THIRD_PARTY_AUTH_ERROR` (Firebase) | the APNs key or web push certificate uploaded to Firebase |
| `BadDeviceToken` (Apple) | `environment`: a development build needs `sandbox`, TestFlight and the App Store `production` |
| `DeviceTokenNotForTopic` (Apple) | `bundleId`: the token belongs to another app |

## Webhooks

| Event | Data |
| --- | --- |
| `push.device.invalidated` | `deviceId`, `recipientRef`, `provider`, `platform`, `reason`, `at`; never the token |
| `push.credentials.invalid` | `provider`, `version`, `at` |

Subscribe to them with `POST /v1/webhook-endpoints` like any other event.

## Limits and pricing

| | |
| --- | --- |
| Devices per contact | 10; one more forgets the least recently seen |
| `data` | 20 pairs, 3,000 bytes |
| Notification as sent | 4,096 bytes (`title`, `body`, `data`, `imageUrl`, JSON escaping included) |
| Sensitive and `authentication` messages | refused unless `allowSensitive` is on |
| Service account file | 16 KiB |
| Unseen device | forgotten after 270 days with no registration and no accepted push |

Push is **not billed** in this release: a push attempt costs nothing. With a
test key, push is simulated and never reaches a device.

## Privacy

Tokens and keys are stored encrypted and never returned. Erasing a contact
(`DELETE /v1/recipients/{ref}`) removes its devices at once.
