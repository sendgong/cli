package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	nm "github.com/sendgong/sendgong-go"
)

// sendgong logs tail: follow the workspace's API request log
// (GET /v1/request-logs?after=) from the moment it starts. The log is a
// few seconds behind by design, and reading it is never in it.

const logsIdle = 2 * time.Second

func logs(ctx context.Context, d Deps, args []string) error {
	if len(args) == 0 || args[0] != "tail" {
		return usageError{"the only logs command is: sendgong logs tail"}
	}
	fs := flags(d, "logs tail", "[options]")
	status := fs.String("status", "", "errors (4xx and 5xx) or server_errors (5xx)")
	key := fs.String("key", "", "only this key id's requests")
	after := fs.String("after", "", "resume after this entry id (default: from now)")
	apiFlag := fs.String("api-url", "", "API address")
	if err := parse(fs, args[1:]); err != nil {
		return err
	}
	if len(fs.Args()) > 0 {
		return usageError{"unexpected " + fs.Args()[0]}
	}
	if *status != "" && *status != "errors" && *status != "server_errors" {
		return usageError{"--status is errors or server_errors"}
	}
	s, err := signedIn(d, *apiFlag)
	if err != nil {
		return err
	}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	params := nm.ListRequestLogsParams{Limit: nm.Ptr(int64(100))}
	if *status != "" {
		params.Status = nm.Ptr(nm.ListRequestLogsParamsStatus(*status))
	}
	if *key != "" {
		params.KeyId = key
	}
	cursor := firstOf(*after, eventIDAt(d.Now()))
	fmt.Fprintf(d.Stdout, "Following %s API requests (a few seconds behind). Press Ctrl-C to stop.\n\n", s.env())

	for {
		params.After = &cursor
		page, err := c.RequestLogs.List(ctx, &params)
		switch {
		case ctx.Err() != nil:
			return nil
		case errors.Is(err, nm.ErrAuthentication), errors.Is(err, nm.ErrPermissionDenied):
			return fmt.Errorf("the key cannot read the request log: %w", err)
		case err != nil:
			fmt.Fprintf(d.Stderr, "sendgong logs tail: %s; retrying\n", describe(err))
			if d.Sleep(ctx, listenBackoff) != nil {
				return nil
			}
			continue
		}
		items := []nm.RequestLogView{}
		if page.Items != nil {
			items = *page.Items
		}
		for _, e := range items {
			fmt.Fprintln(d.Stdout, logLine(e))
		}
		if page.NextAfter != nil {
			cursor = *page.NextAfter
		} else if len(items) > 0 {
			cursor = items[len(items)-1].Id
		}
		if len(items) < 100 && d.Sleep(ctx, logsIdle) != nil {
			return nil
		}
	}
}

// logLine is one request: when, status, what, how long, which key, and
// the refusal's code or the idempotency key when there is one.
func logLine(e nm.RequestLogView) string {
	extra := []string{}
	if e.KeyName != nil && *e.KeyName != "" {
		extra = append(extra, "key="+*e.KeyName)
	} else {
		extra = append(extra, "key="+e.KeyId)
	}
	if e.ErrorCode != nil && *e.ErrorCode != "" {
		extra = append(extra, "code="+*e.ErrorCode)
	}
	if e.IdempotencyKey != nil && *e.IdempotencyKey != "" {
		extra = append(extra, "idempotency="+*e.IdempotencyKey)
	}
	return fmt.Sprintf("%s  %d  %-6s %-40s %7.1fms  %s", e.At.UTC().Format("15:04:05.000"), e.Status, e.Method, e.Route, e.LatencyMs, strings.Join(extra, " "))
}
