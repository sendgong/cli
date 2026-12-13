---
title: "AI agents"
description: "Give coding agents Sendgong's docs and rules, and let an agent use your workspace through the Sendgong MCP server."
sidebar:
  order: 10
---

Agents such as Claude Code, Cursor, Codex and Copilot write much of today's
integration code, and some act for you directly. Sendgong gives them three
things: the docs in a form they read well, a short set of rules that keeps
their code correct, and an MCP server for using a workspace.

## Docs for agents

- [`/llms.txt`](/llms.txt): an index of these docs for language models
  ([llmstxt.org](https://llmstxt.org)); `/llms-full.txt` is every page in one
  file, `/llms-small.txt` a shorter version.
- Every page is also plain Markdown: add `.md` to its address
  (`/guides/webhooks.md`), or use **Copy page as Markdown** under its title.
- [`/openapi.json`](/openapi.json): the developer API, with examples.

## The Sendgong skill

A one-page set of rules covering the mistakes agents make most: a stable
`clientRef` on every send, safe retries, `recipient.ref` as your own id,
test keys and synthetic addresses, webhook verification on the raw body, and
never sending inside a database transaction.

- **Claude Code:** save it as a skill in your project.

  ```sh
  mkdir -p .claude/skills/sendgong
  curl -fsSL https://docs.sendgong.com/agents/sendgong/SKILL.md -o .claude/skills/sendgong/SKILL.md
  ```

- **Any other agent:** paste the same file into your `AGENTS.md` (or
  `CLAUDE.md`, `.cursor/rules`), below its front matter.

## The MCP server

`sendgong mcp` runs a [Model Context Protocol](https://modelcontextprotocol.io)
server on your machine with the key [`sendgong login`](/sdks/cli/) stored, so
nobody pastes an API key into an agent's settings. Add it once:

```sh
claude mcp add sendgong -- sendgong mcp          # Claude Code
codex mcp add sendgong -- sendgong mcp           # Codex
```

Other hosts take the same command in their MCP settings:
`{"command": "sendgong", "args": ["mcp"]}`.

| Tool | Does |
| --- | --- |
| `get_account` | workspace, mode (test or live), sender IDs, balances |
| `list_channels` | which channels messages may use, and why not |
| `list_test_addresses` | synthetic addresses and their outcomes |
| `list_templates` | templates on every channel; which WhatsApp ones are approved |
| `quote_message` | the price of a message before sending it |
| `send_message` | send one message, with text or an approved WhatsApp template (test mode, or live with `--live`) |
| `get_message`, `list_messages` | status, attempts and cost |
| `cancel_message` | stop a message's further channels |
| `list_request_logs` | the last 30 days of API requests, to debug errors |
| `list_webhook_endpoints`, `list_webhook_deliveries`, `list_webhook_events` | why a webhook did not arrive: endpoints, each attempt and the endpoint's error, the event log |
| `replay_webhook_delivery`, `send_test_webhook` | send a failed delivery again, or a test event |
| `search_docs`, `read_doc`, `list_docs` | these docs, built into the CLI, for code the agent writes |

It also serves the skill as the resource `sendgong://guide/agents`, every
docs page as `sendgong://docs/…`, and a prompt, `integrate_sendgong`,
that has the agent plan and write an integration in your repository the
right way (in Claude Code: `/mcp__sendgong__integrate_sendgong`).

### Safety

What an agent may do follows the key:

- **Test key:** everything the key allows. Nothing real is sent.
- **Live key:** read-only, unless you start the server with
  `sendgong mcp --live`. Then:
  - Every send needs the confirmation that `quote_message` returns for
    exactly that message, `clientRef` included, valid ten minutes. A quote
    confirms only when it could price every channel, so the agent has to show
    you the recipient, the sender and the price first. Give `phone` or
    `email` for that; Telegram cannot be priced in advance, so live Telegram
    sends go through your own code, not the agent.
  - **You approve each send yourself** when your agent app can ask
    (MCP elicitation, which Claude Code supports): the app shows you the
    recipient, channels, sender, the signed price and the whole text (every
    WhatsApp template value too), and nothing goes out unless you tick
    **Send this message**. A message too long to show in full (over 2,000
    characters) is refused rather than shown in part, and once you say no
    the agent needs a fresh quote to ask again. The agent never sees the
    question and cannot answer it for you. Add `--require-approval` to
    refuse live sends in apps that cannot ask.
  - Webhook tools show endpoint addresses without credentials or query
    strings, and never show payloads.
  - One confirmation can only ever become one message: it binds the
    `clientRef`, and retrying with it returns the original.
  - A session makes at most ten live sends (`--max-live-sends`), refused ones
    included.
  - `cancel_message` reaches only messages the session sent.
- `--read-only` turns sending off whatever the key.

Every send needs a `clientRef`, the agent's id for that message: after a
timeout it retries with the same one and never sends twice.

The CLI's key can send and read messages but never read their content or
full numbers, manage keys, members or billing. Replaying a webhook delivery
or sending a test event needs a server that may act (not read-only). Every
send, cancel, replay and test is written to the server's log (your agent host keeps it) with its
`clientRef` or id and outcome, never content or addresses. Webhook payloads
are never shown to the agent.
