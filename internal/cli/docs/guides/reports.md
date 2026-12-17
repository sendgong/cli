---
title: "Delivery reports"
description: "A PDF and an Excel workbook of how every message of a period fared, made on the server."
sidebar:
  order: 9
---

A **delivery report** answers "how did our messages do?" for a period of up
to 93 days: how many were delivered, sent, failed, expired or still on their
way, the delivery rate and cost, day by day and by channel and kind, how
often a fallback channel saved a message, how long delivery took, and why
messages failed. It comes as two files:

- a **PDF**, to read or forward: the figures, then the first 2,000 messages;
- an **Excel workbook**, to sort and filter: every message and every
  channel attempt, with the figures on their own sheets. A failed attempt's
  row says why in plain words and what to do
  ([Why a message failed](/guides/delivery-failures/)).

sendgong makes them in the background, usually within a minute, and keeps
a report and its files for 7 days. The portal makes the same reports under
**Reports**, and from a view of **Messages** or a broadcast's results.

Every call needs a key with `messages:read` and `billing:manage`. The files
carry message text and full addresses only when the key (or member) may
read content (`messages:content`); a recipient whose data was erased never
appears. Asking for and downloading reports is audited.

## Ask for a report

`POST /v1/reports` takes the period as two instants, `from` (included) and
`to` (excluded), and optionally the same filters as
`GET /v1/outbound-messages`: `channel`, `status`, `category` and
`broadcastId`. `timeZone` (an IANA name, default `UTC`) sets the days the
report counts in; `language` (`en` or `fr`) the language of the files.

```sh
curl https://api.sendgong.com/v1/reports \
  -H "Authorization: Bearer $SENDGONG_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{ "from": "2026-11-01T00:00:00Z", "to": "2026-12-01T00:00:00Z", "timeZone": "Africa/Accra", "category": "utility" }'
```

It answers `202` with the report, `queued`:

```json
{ "id": "0193f6a2-7c1e-7d3a-9a55-2b8c4d1e0f11", "state": "queued", "from": "2026-11-01T00:00:00Z", "to": "2026-12-01T00:00:00Z", "timeZone": "Africa/Accra", "language": "en", "filters": { "category": "utility" }, "withContent": true, "messages": 0, "files": null, "createdAt": "2026-12-01T08:00:00Z", "expiresAt": "2026-12-08T08:00:00Z" }
```

A workspace makes three reports at a time; a fourth is `409` `reports_busy`.

## Follow it

`GET /v1/reports/{id}` reads it. Its `state` goes `queued`, `running`, then
`ready` or `failed`. From `running` on it has a `summary` (totals, by day,
channel and kind, attempts, fallback, time to delivery and failure reasons),
so you can show figures before the files exist. Once `ready`, `files` lists
the PDF and the workbook with their size. A failed report has an
`errorCode`: `report_too_large` past 200,000 messages (choose a shorter
period or narrow it), else `report_render_failed` or `reports_unavailable`
(ask again later).

`GET /v1/reports` lists the reports still kept, newest first, 20 to a page
(`limit` up to 100; pass `nextCursor` back as `cursor`).

## Download the files

`GET /v1/reports/{id}/files/pdf` and `.../files/xlsx` stream a ready
report's files with a file name (`Content-Disposition`).
`?disposition=inline` shows the PDF in a browser instead of saving it.

```sh
curl -OJ https://api.sendgong.com/v1/reports/0193f6a2-7c1e-7d3a-9a55-2b8c4d1e0f11/files/xlsx \
  -H "Authorization: Bearer $SENDGONG_API_KEY"
```

Before the files are ready, `409` `report_not_ready`; after 7 days,
`409` `report_expired`. A report made with message content cannot be
downloaded by a member who may not read content (`403`
`report_content_forbidden`): ask them to make their own, which leaves the
content out.

## In the SDKs

The SDKs wait for a report and stream its files to disk, so a large
workbook never has to fit in memory. The client's timeout covers the wait
for an answer, not the download itself.

```ts
import { writeFile } from "node:fs/promises"

const report = await sendgong.reports.create({
  from: new Date("2026-11-01T00:00:00Z"),
  to: new Date("2026-12-01T00:00:00Z"),
  timeZone: "Africa/Accra",
})
const done = await sendgong.reports.wait(report.id)
if (done.state === "ready") {
  const file = await sendgong.reports.download(done.id, "xlsx")
  await writeFile(file.filename ?? "report.xlsx", file.body)
}
```

```go
report, err := client.Reports.Create(ctx, sendgong.CreateReportBody{
	From:     time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
	To:       time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
	TimeZone: sendgong.Ptr("Africa/Accra"),
})
if err != nil {
	return err
}
done, err := client.Reports.Wait(ctx, report.Id, 2*time.Second)
if err != nil {
	return err
}
if done.State != sendgong.ReportViewStateReady {
	return fmt.Errorf("report failed: %v", done.ErrorCode)
}
out, err := os.Create("report.xlsx")
if err != nil {
	return err
}
defer out.Close()
if _, err := client.Reports.Download(ctx, done.Id, sendgong.ReportXLSX, out); err != nil {
	return err
}
```

```python
report = client.reports.create(
    {"from": "2026-11-01T00:00:00Z", "to": "2026-12-01T00:00:00Z", "timeZone": "Africa/Accra"}
)
done = client.reports.wait(str(report.id))
if done.state == "ready":
    client.reports.download(str(done.id), "xlsx", "report.xlsx")
```

## Errors

| Code | When |
| --- | --- |
| `report_period_invalid` | the period is empty, reversed, longer than 93 days or in the future |
| `reports_busy` | three reports are being made already |
| `report_not_ready` | the files are not made yet |
| `report_expired` | the report is older than 7 days and its files are gone |
| `report_content_forbidden` | the files carry message content you may not read |
| `reports_unavailable` | reports are not offered here right now |
