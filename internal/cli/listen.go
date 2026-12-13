package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	nm "github.com/sendgong/sendgong-go"
)

// sendgong listen: read the test workspace's webhook event log
// (GET /v1/webhook-events) from the moment it starts and POST each event to
// a local URL, signed exactly as Sendgong signs a delivery but with this
// session's own secret, so the receiver's verification code runs unchanged.
// The log is the source, so a restart misses nothing it can resume: pass
// --after with the last event id printed.

const (
	listenPage    = 100
	listenIdle    = 2 * time.Second
	listenBackoff = 5 * time.Second
	forwardWait   = 10 * time.Second
)

func listen(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "listen", "--forward-to URL [options]")
	target := fs.String("forward-to", "", "where to POST events, e.g. localhost:3000/webhooks")
	only := fs.String("events", "", "event types to forward, comma-separated (default: all)")
	secret := fs.String("secret", "", "signing secret (default: a fresh one, printed at start)")
	after := fs.String("after", "", "resume after this event id (default: from now)")
	apiFlag := fs.String("api-url", "", "API address")
	if err := parse(fs, args); err != nil {
		return err
	}
	to, err := forwardURL(*target)
	if err != nil {
		return err
	}
	s, err := signedIn(d, *apiFlag)
	if err != nil {
		return err
	}
	if err := requireTest(s, "sendgong listen"); err != nil {
		return err
	}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	key := firstOf(*secret, newSecret())
	cursor := firstOf(*after, eventIDAt(d.Now()))
	wanted := eventFilter(*only)
	fmt.Fprintf(d.Stdout, "Forwarding test-mode events to %s\nSigning secret for this session: %s\nPress Ctrl-C to stop.\n\n", to, key)

	for {
		page, err := c.Webhook.Events(ctx, &nm.ListWebhookEventsParams{After: &cursor, Limit: nm.Ptr(int64(listenPage))})
		switch {
		case ctx.Err() != nil:
			return nil
		case errors.Is(err, nm.ErrAuthentication), errors.Is(err, nm.ErrPermissionDenied):
			return fmt.Errorf("the key cannot read webhook events: %w", err)
		case err != nil:
			fmt.Fprintf(d.Stderr, "sendgong listen: %s; retrying\n", describe(err))
			if d.Sleep(ctx, listenBackoff) != nil {
				return nil
			}
			continue
		}
		for _, ev := range page.Items {
			cursor = ev.ID
			if !wanted(ev.Type) {
				continue
			}
			fmt.Fprintln(d.Stdout, forwardLine(ev, forward(ctx, d, to, key, ev)))
		}
		if len(page.Items) < listenPage {
			if d.Sleep(ctx, listenIdle) != nil {
				return nil
			}
		}
	}
}

// delivery is how one forward went.
type delivery struct {
	status int
	err    error
}

func forwardLine(ev nm.WebhookEvent, r delivery) string {
	result := strconv.Itoa(r.status)
	if r.err != nil {
		result = "failed: " + r.err.Error()
	}
	return fmt.Sprintf("%s  %-28s %s  -> %s", ev.OccurredAt, ev.Type, ev.ID, result)
}

// forward POSTs one event with the headers Sendgong sends.
func forward(ctx context.Context, d Deps, to, secret string, ev nm.WebhookEvent) delivery {
	ctx, cancel := context.WithTimeout(ctx, forwardWait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, to, bytes.NewReader(ev.Payload))
	if err != nil {
		return delivery{err: err}
	}
	ts := d.Now().Unix()
	for k, v := range map[string]string{
		"Content-Type":        "application/json",
		"User-Agent":          "sendgong-cli/" + d.Version,
		"X-Webhook-Id":        ev.ID,
		"X-Webhook-Event":     ev.Type,
		"X-Webhook-Timestamp": strconv.FormatInt(ts, 10),
		"X-Webhook-Signature": sign(secret, ts, ev.Payload),
		"X-Webhook-Attempt":   "1",
		"X-Webhook-Delivery":  "cli-" + ev.ID,
	} {
		req.Header.Set(k, v)
	}
	res, err := d.HTTP.Do(req)
	if err != nil {
		return delivery{err: err}
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16)) // drain to reuse the connection
	return delivery{status: res.StatusCode}
}
