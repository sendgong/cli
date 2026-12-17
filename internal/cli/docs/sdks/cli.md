---
title: "CLI"
description: "sendgong: sign in from a terminal, send messages and broadcasts, check your balance, and forward test-mode webhook events to your machine."
sidebar:
  order: 4
---

`sendgong` is a single binary for macOS, Linux and Windows.

```sh
curl -fsSL https://raw.githubusercontent.com/sendgong/cli/main/install.sh | sh
```

The script installs the latest release in `~/.local/bin`
(`SENDGONG_INSTALL_DIR` for another place) after checking it against the
release's `SHA256SUMS`. With Go: `go install github.com/sendgong/cli/cmd/sendgong@latest`.
On Windows, or to check a download yourself, take the archive from
[the releases](https://github.com/sendgong/cli/releases).

## Sign in

```sh
sendgong login
```

The CLI opens the portal on a page that shows a code; check it matches the
one in your terminal, then approve. Only owners, admins and developers can
approve. The terminal receives a key of the mode your portal session is in
(switch the portal to **Test** first for a test key) that:

- carries only `messages:send`, `messages:read`, `account:read`,
  `webhooks:manage` and `contacts:read` (never key, team or billing
  management); a key from before `contacts:read` was added cannot send a
  broadcast to contacts until you sign in again;
- expires after 30 days;
- is stored in your user config directory, readable by you alone.

Approving a live sign-in asks you to confirm it is you, as creating any live
key does. On a machine without a browser, `sendgong login --no-browser` prints
the link to open elsewhere.

`sendgong whoami` shows the workspace and mode; `sendgong keys` shows the stored
key's prefix and expiry. `sendgong logout` revokes the key
(`DELETE /v1/cli/session`) and forgets it.

## Send

```sh
sendgong send --to +233200000000 --text "Your order 1042 has shipped."
```

`--channel whatsapp,sms` sets the order to try, `--sender` the SMS sender ID
(default: your workspace's first), `--client-ref` the idempotency key.

## Check your balance

```sh
sendgong balance
```

`balance` shows what each channel can spend now
(`GET /v1/account/balances`): the available, held and owed amounts, the
bundle units left, and whether the channel is blocked, then the total
available. Credit belongs to its channel: the total is for reading, not one
pot to spend from. `--json` prints the API's answer for scripts.

## Send a broadcast

```sh
sendgong broadcasts send --list members.csv --text "Hi {{first_name|there}}, see you Sunday." --client-ref sunday-reminder-2026-12-20
```

`broadcasts send` sends one message to many people
([Broadcasts](/guides/broadcasts/)). Name the recipients with one of:

- `--list FILE.csv` (`-` reads standard input): a header row naming
  `phone`, `email` or `ref`, every other column a `{{variable}}`;
  national numbers are read for `--region` (default `GH`);
- `--tag GROUP`: your contacts in a [contact group](/guides/groups/);
- `--segment ID`: your contacts in a saved segment.

It always previews first and prints the recipients, what each channel would
cost, and any rows with problems. A broadcast with problems does not start.
In test mode it then starts; in live mode it stops after the preview until
you run it again with `--yes`. `--dry-run` only previews.
`--client-ref` names the broadcast so a retry never sends it twice (default:
a fresh one, printed). `--channel`, `--sender` and `--category`
(`marketing` by default, or `utility`) work as for `send`; `--at` takes
an RFC 3339 time to start later, and `--skip-missing` skips list rows
missing a variable's value.

`sendgong broadcasts list` shows your latest 50 broadcasts and
`sendgong broadcasts get <id>` one broadcast's progress. Every broadcasts
command takes `--json`.

## Trigger a known outcome

In test mode, `sendgong trigger <outcome>` sends to the
[synthetic address](/start/test-mode/) that produces it:

| Outcome | Address | What happens |
| --- | --- | --- |
| `delivered` | `+233200000000` | delivered, with a receipt |
| `failed` | `+233200000001` | refused at submit |
| `timeout` | `+233200000002` | the attempt times out |
| `unknown` | `+233200000003` | `submission_unknown` |
| `rate-limited` | `+233200000004` | retried, then failed |
| `fallback` | `+233200000006` | WhatsApp times out, SMS delivers |

## Forward webhooks to your machine

```sh
sendgong listen --forward-to localhost:3000/webhooks
```

`listen` reads your test workspace's event log from the moment it starts and
POSTs each event to the URL, with the same headers and signature Sendgong
sends, signed with a secret printed at start (or your own with `--secret`).
Your [verification code](/guides/webhooks/) runs unchanged: give it that
secret while you develop. `--events message.delivered,message.failed` forwards
only those types; `--after <event id>` resumes where a previous run stopped.
It works with test keys only.

## Follow your requests

```sh
sendgong logs tail --status errors
```

`logs tail` follows the [request log](/guides/request-logs/) of the stored
key's workspace and mode: one line per request made with any of its API
keys, with the status, route, latency, key, and the problem code or
idempotency key when there is one. It runs a few seconds behind, so batched
writes from every API server are in order. `--status errors` (4xx and 5xx)
or `server_errors` (5xx) narrows it, `--key <key id>` keeps one key's
requests, and `--after <entry id>` resumes. It works in test and live mode.

## Use it from an AI agent

```sh
claude mcp add sendgong -- sendgong mcp
```

`sendgong mcp` serves your workspace to an AI agent over the Model Context
Protocol, with the stored key: quote, send and follow messages (WhatsApp
templates included), read the request log, find out why webhooks do not
arrive, and search these docs. With a live key it is read-only unless
started with `--live`; then every send needs the price confirmed first and,
where your agent app can ask, your own approval (`--require-approval` to
insist on it). See [AI agents](/guides/ai-agents/).

## Environment

| Variable | Use |
| --- | --- |
| `SENDGONG_API_KEY` | a key to use instead of the stored one (CI) |
| `SENDGONG_API_URL` | another API address (https, or http on this machine) |
| `SENDGONG_CONFIG` | another config file |
