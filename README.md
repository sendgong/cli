# Sendgong

The command line for [sendgong](https://docs.sendgong.com):
sign in from a terminal, send test messages, forward test-mode webhook events
to your machine, follow your API request log, and let an AI agent use your
workspace through the Model Context Protocol.

## Install

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/sendgong/cli/main/install.sh | sh
```

The script downloads the release for your system, checks it against the
release's `SHA256SUMS` and installs `sendgong` in `~/.local/bin`
(`SENDGONG_INSTALL_DIR` to choose another place, `SENDGONG_VERSION=v0.1.0` for a
given release). Read it first if you like: it is short.

With Go 1.25 or later:

```sh
go install github.com/sendgong/cli/cmd/sendgong@latest
```

Or download an archive for macOS, Linux or Windows (amd64 and arm64) from
[Releases](https://github.com/sendgong/cli/releases) and check it:
`shasum -a 256 -c SHA256SUMS --ignore-missing`.

## Use

```sh
sendgong login                                   # approve the sign-in in the portal
sendgong trigger delivered                       # a test message with a known outcome
sendgong listen --forward-to localhost:3000/webhooks
sendgong logs tail --status errors
claude mcp add sendgong -- sendgong mcp          # serve your workspace to an AI agent
```

`sendgong help` lists every command; `sendgong <command> -h` its options. The
guide: [CLI](https://docs.sendgong.com/sdks/cli/) and
[AI agents](https://docs.sendgong.com/guides/ai-agents/).

## About this repository

Each release is a snapshot of the CLI's source from the Sendgong monorepo,
published here so `go install` works and the binaries can be checked against
the code. Report problems to info@codeinsyt.com.

MIT licensed.
