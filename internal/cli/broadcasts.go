package cli

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	nm "github.com/sendgong/sendgong-go"
)

// sendgong broadcasts: send one message to many people (/v1/broadcasts).
// send previews first and starts only a broadcast with no problems; a live
// one also needs --yes, as it reaches real people and spends credit.

func broadcasts(ctx context.Context, d Deps, args []string) error {
	if len(args) == 0 {
		return usageError{"name a broadcasts command: send, list or get"}
	}
	switch args[0] {
	case "send":
		return broadcastSend(ctx, d, args[1:])
	case "list":
		return broadcastList(ctx, d, args[1:])
	case "get":
		return broadcastGet(ctx, d, args[1:])
	default:
		return usageError{fmt.Sprintf("unknown broadcasts command %q: use send, list or get", args[0])}
	}
}

// broadcastSource is where the recipients come from: exactly one of a CSV
// file, a contact group (tag) or a saved segment.
type broadcastSource struct {
	list, region, tag, segment string
}

func (b broadcastSource) check() error {
	n := 0
	for _, v := range []string{b.list, b.tag, b.segment} {
		if strings.TrimSpace(v) != "" {
			n++
		}
	}
	if n != 1 {
		return usageError{"name the recipients with one of --list FILE.csv, --tag GROUP or --segment ID"}
	}
	return nil
}

func broadcastSend(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "broadcasts send", "--text TEXT (--list FILE.csv | --tag GROUP | --segment ID) [options]")
	text := fs.String("text", "", "message text; {{variable}} or {{variable|fallback}} for what changes per person")
	src := broadcastSource{}
	fs.StringVar(&src.list, "list", "", "CSV file of recipients (- for stdin): a header row with phone, email, ref, and any variables")
	fs.StringVar(&src.region, "region", "GH", "country national numbers in the list are read for (ISO 3166, e.g. GH)")
	fs.StringVar(&src.tag, "tag", "", "send to your contacts in this group (by its key)")
	fs.StringVar(&src.segment, "segment", "", "send to your contacts in this saved segment (smart group id)")
	channels := fs.String("channel", "sms", "channels in preference order, comma-separated: sms, whatsapp")
	sender := fs.String("sender", "", "SMS sender ID (default: the workspace's first)")
	category := fs.String("category", "marketing", "marketing or utility")
	clientRef := fs.String("client-ref", "", "names the broadcast, so a retry never sends it twice (default: a fresh one, printed)")
	at := fs.String("at", "", "start at this time (RFC 3339, e.g. 2026-12-24T09:00:00Z; at most 30 days ahead)")
	skipMissing := fs.Bool("skip-missing", false, "skip list rows missing a variable's value instead of refusing to start")
	dryRun := fs.Bool("dry-run", false, "preview only: count, price and check, then stop")
	yes := fs.Bool("yes", false, "start a live broadcast once its preview has no problems")
	asJSON := fs.Bool("json", false, "print the preview and the broadcast as JSON")
	apiFlag := fs.String("api-url", "", "API address")
	if err := parse(fs, args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return usageError{"unexpected " + fs.Arg(0)}
	}
	if strings.TrimSpace(*text) == "" {
		return usageError{"--text is required"}
	}
	if err := src.check(); err != nil {
		return err
	}
	cat := nm.BroadcastSpecBodyCategory(*category)
	if !cat.Valid() {
		return usageError{"--category must be marketing or utility"}
	}
	var schedule *nm.BroadcastScheduleBody
	if *at != "" {
		when, err := time.Parse(time.RFC3339, *at)
		if err != nil {
			return usageError{"--at must be an RFC 3339 time, e.g. 2026-12-24T09:00:00Z"}
		}
		schedule = &nm.BroadcastScheduleBody{Mode: nm.Ptr(nm.BroadcastScheduleBodyModeAt), At: &when}
	}
	var rows []nm.RecipientRowBody
	if src.list != "" {
		var err error
		if rows, err = readRecipientFile(d, src.list); err != nil {
			return err
		}
	}

	s, err := signedIn(d, *apiFlag)
	if err != nil {
		return err
	}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	chs := splitList(*channels)
	msg, err := message(ctx, c, "", *text, chs, *sender, "", "", nm.SendOutboundBodyCategory(cat))
	if err != nil {
		return err
	}
	source := nm.BroadcastSourceBody{}
	switch {
	case rows != nil:
		list, err := c.Broadcasts.UploadList(ctx, strings.ToUpper(strings.TrimSpace(src.region)), rows)
		if err != nil {
			return fmt.Errorf("upload the list: %w", err)
		}
		source.List = &list.Id
	case src.tag != "":
		source.Audience = &nm.AudienceBody{Tag: nm.Ptr(strings.TrimSpace(src.tag))}
	default:
		source.Audience = &nm.AudienceBody{Segment: nm.Ptr(strings.TrimSpace(src.segment))}
	}
	spec := nm.BroadcastSpecBody{Category: cat, Channels: &chs, Content: msg.Content, Source: source, Schedule: schedule}
	if *skipMissing {
		spec.SkipMissing = nm.Ptr(true)
	}
	preview, err := c.Broadcasts.Preview(ctx, spec)
	if err != nil {
		return contactsHint(err, source)
	}
	mode := firstOf(s.env(), "unknown")
	if !*asJSON {
		printPreview(d.Stdout, preview, mode)
	}
	if problems := previewProblems(preview); problems != "" {
		if *asJSON {
			_ = printJSON(d.Stdout, map[string]any{"mode": mode, "preview": preview})
		}
		return errors.New("the broadcast cannot start: " + problems)
	}
	if *dryRun {
		if *asJSON {
			return printJSON(d.Stdout, map[string]any{"mode": mode, "preview": preview})
		}
		_, err := fmt.Fprintln(d.Stdout, "Preview only (--dry-run): nothing was sent.")
		return err
	}
	if s.env() != "test" && !*yes {
		if *asJSON {
			_ = printJSON(d.Stdout, map[string]any{"mode": mode, "preview": preview})
		}
		return fmt.Errorf("this %s broadcast reaches %d people and spends credit: check the preview, then run it again with --yes", mode, preview.Sendable)
	}
	ref := firstOf(*clientRef, "cli-broadcast-"+randomHex(8))
	start := nm.StartBroadcastBody{
		ClientRef: ref, Category: nm.StartBroadcastBodyCategory(cat), Channels: spec.Channels, Content: spec.Content,
		Source: spec.Source, Schedule: spec.Schedule, SkipMissing: spec.SkipMissing,
	}
	b, err := c.Broadcasts.Create(ctx, start)
	if err != nil {
		return contactsHint(err, source)
	}
	if *asJSON {
		return printJSON(d.Stdout, map[string]any{"mode": mode, "preview": preview, "broadcast": b})
	}
	_, err = fmt.Fprintf(d.Stdout, "Broadcast %s %s: %d planned (%s mode, clientRef %s).\nFollow it: sendgong broadcasts get %s\n", b.Id, b.Status, b.Planned, mode, b.ClientRef, b.Id)
	return err
}

// contactsHint explains the one refusal an older CLI key meets: a contacts
// audience needs contacts:read, which keys from before it was added lack.
func contactsHint(err error, source nm.BroadcastSourceBody) error {
	if source.Audience != nil && errors.Is(err, nm.ErrPermissionDenied) {
		return fmt.Errorf("%w\nSending to contacts needs the contacts:read scope: run sendgong login again for a key that has it", err)
	}
	return err
}

func previewProblems(p *nm.BroadcastPreviewView) string {
	if p.Problems == nil || len(*p.Problems) == 0 {
		return ""
	}
	out := []string{}
	for _, pr := range *p.Problems {
		out = append(out, pr.Code+": "+pr.Detail)
	}
	return strings.Join(out, "; ")
}

func printPreview(w io.Writer, p *nm.BroadcastPreviewView, mode string) {
	fmt.Fprintf(w, "Preview (%s mode): %d recipients, %d sendable, %d blocked, %d skipped.\n", mode, p.Recipients, p.Sendable, p.Blocked, p.Skipped)
	if p.Quotes != nil {
		for _, q := range *p.Quotes {
			note := ""
			if q.Simulated {
				note = " (simulated: test mode)"
			}
			if q.Unpriced != nil && *q.Unpriced > 0 {
				note += fmt.Sprintf(", %d unpriced", *q.Unpriced)
			}
			fmt.Fprintf(w, "  %s: up to %s if every message goes this way%s\n", q.Channel, moneyOf(q.AmountMinor, q.Currency).Text, note)
		}
	}
	for issue, n := range p.Issues {
		if n > 0 {
			fmt.Fprintf(w, "  %d rows: %s\n", n, issue)
		}
	}
	if p.Quiet > 0 {
		fmt.Fprintf(w, "  %d start between 21:00 and 08:00 their time\n", p.Quiet)
	}
}

// readRecipientFile reads a CSV list: a header row naming phone, email and
// ref, every other column a {{variable}}. Empty cells are left out.
func readRecipientFile(d Deps, path string) ([]nm.RecipientRowBody, error) {
	var r io.Reader
	if path == "-" {
		r = d.Stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("read the list: %w", err)
		}
		defer f.Close()
		r = f
	}
	return parseRecipients(r)
}

func parseRecipients(r io.Reader) ([]nm.RecipientRowBody, error) {
	cr := csv.NewReader(io.LimitReader(r, 32<<20))
	cr.TrimLeadingSpace = true
	header, err := cr.Read()
	if err != nil {
		return nil, usageError{"the list needs a header row, e.g. phone,first_name"}
	}
	cols := make([]string, len(header))
	known := false
	for i, h := range header {
		cols[i] = strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, string(rune(0xFEFF)))))
		known = known || cols[i] == "phone" || cols[i] == "email" || cols[i] == "ref"
	}
	if !known {
		return nil, usageError{"the list's header must name a phone, email or ref column"}
	}
	rows := []nm.RecipientRowBody{}
	for line := 2; ; line++ {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, usageError{fmt.Sprintf("the list's line %d: %v", line, err)}
		}
		row := nm.RecipientRowBody{}
		vars := map[string]string{}
		for i, v := range rec {
			if v = strings.TrimSpace(v); v == "" || i >= len(cols) || cols[i] == "" {
				continue
			}
			switch cols[i] {
			case "phone":
				row.Phone = nm.Ptr(v)
			case "email":
				row.Email = nm.Ptr(v)
			case "ref":
				row.Ref = nm.Ptr(v)
			default:
				vars[cols[i]] = v
			}
		}
		if len(vars) > 0 {
			row.Vars = &vars
		}
		rows = append(rows, row)
	}
	if len(rows) == 0 {
		return nil, usageError{"the list has no rows under its header"}
	}
	if len(rows) > nm.MaxListRows {
		return nil, usageError{fmt.Sprintf("a list holds at most %d rows, this one %d", nm.MaxListRows, len(rows))}
	}
	return rows, nil
}

func broadcastList(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "broadcasts list", "[--json]")
	asJSON := fs.Bool("json", false, "print the API's answer as JSON")
	apiFlag := fs.String("api-url", "", "API address")
	if err := parse(fs, args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return usageError{"unexpected " + fs.Arg(0)}
	}
	s, err := signedIn(d, *apiFlag)
	if err != nil {
		return err
	}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	res, err := c.Broadcasts.List(ctx)
	if err != nil {
		return err
	}
	items := []nm.BroadcastView{}
	if res.Items != nil {
		items = *res.Items
	}
	if *asJSON {
		return printJSON(d.Stdout, map[string]any{"items": items})
	}
	if len(items) == 0 {
		_, err := fmt.Fprintf(d.Stdout, "No broadcasts yet (%s mode).\n", firstOf(s.env(), "unknown"))
		return err
	}
	tw := tabwriter.NewWriter(d.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tSTATUS\tPROCESSED\tACCEPTED\tSTARTED\tCLIENT REF")
	for _, b := range items {
		fmt.Fprintf(tw, "%s\t%s\t%d/%d\t%d\t%s\t%s\n", b.Id, b.Status, b.Processed, b.Planned, b.Accepted, b.StartedAt.Local().Format("2 Jan 2006 15:04"), b.ClientRef)
	}
	return tw.Flush()
}

func broadcastGet(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "broadcasts get", "ID [--json]")
	asJSON := fs.Bool("json", false, "print the API's answer as JSON")
	apiFlag := fs.String("api-url", "", "API address")
	if err := parse(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 1 || !uuidPattern.MatchString(fs.Arg(0)) {
		return usageError{"name one broadcast id, e.g. sendgong broadcasts get 0192f6c1-0000-7000-8000-000000000b01"}
	}
	s, err := signedIn(d, *apiFlag)
	if err != nil {
		return err
	}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	b, err := c.Broadcasts.Get(ctx, fs.Arg(0))
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSON(d.Stdout, b)
	}
	fmt.Fprintf(d.Stdout, "Broadcast:  %s\nStatus:     %s\nClient ref: %s\nCategory:   %s\nSource:     %s\nPlanned:    %d\nProcessed:  %d\nAccepted:   %d\nSkipped:    %d\nRefused:    %d\nStarted:    %s\n",
		b.Id, b.Status, b.ClientRef, b.Category, b.Source, b.Planned, b.Processed, b.Accepted, b.Skipped, b.Refused, b.StartedAt.Local().Format("2 Jan 2006 15:04"))
	if b.StopCode != nil {
		fmt.Fprintf(d.Stdout, "Stopped:    %s (resume it in the portal or with the API once there is room)\n", *b.StopCode)
	}
	if b.FinishedAt != nil {
		fmt.Fprintf(d.Stdout, "Finished:   %s\n", b.FinishedAt.Local().Format("2 Jan 2006 15:04"))
	}
	return nil
}
