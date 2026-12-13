package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"

	nm "github.com/sendgong/sendgong-go"
)

func send(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "send", "--to PHONE --text TEXT [options]")
	to := fs.String("to", "", "recipient phone in E.164, e.g. +233200000000 (test mode: a synthetic address)")
	text := fs.String("text", "", "message text")
	channels := fs.String("channel", "sms", "channels in preference order, comma-separated: sms, whatsapp")
	sender := fs.String("sender", "", "SMS sender ID (default: the workspace's first)")
	ref := fs.String("ref", "sendgong-cli", "your recipient reference")
	clientRef := fs.String("client-ref", "", "idempotency key (default: a fresh one)")
	category := fs.String("category", "utility", "utility, marketing or authentication")
	apiFlag := fs.String("api-url", "", "API address")
	if err := parse(fs, args); err != nil {
		return err
	}
	if strings.TrimSpace(*to) == "" || strings.TrimSpace(*text) == "" {
		return usageError{"--to and --text are required"}
	}
	cat := nm.SendOutboundBodyCategory(*category)
	if !cat.Valid() {
		return usageError{"--category must be utility, marketing or authentication"}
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
	body, err := message(ctx, c, *to, *text, chs, *sender, *ref, firstOf(*clientRef, "cli-"+randomHex(8)), cat)
	if err != nil {
		return err
	}
	out, err := c.Messages.Send(ctx, body)
	if err != nil {
		return err
	}
	fmt.Fprintf(d.Stdout, "Message %s %s (%s mode).\n", out.MessageId, out.Status, firstOf(s.env(), "unknown"))
	return nil
}

func trigger(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "trigger", "OUTCOME [--sender ID]\n\nOutcomes: delivered, failed, timeout, unknown, rate-limited, fallback")
	sender := fs.String("sender", "", "SMS sender ID (default: the workspace's first)")
	apiFlag := fs.String("api-url", "", "API address")
	if err := parse(fs, args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return usageError{"name one outcome, e.g. sendgong trigger delivered"}
	}
	o, err := outcomeNamed(fs.Arg(0))
	if err != nil {
		return err
	}
	s, err := signedIn(d, *apiFlag)
	if err != nil {
		return err
	}
	if err := requireTest(s, "sendgong trigger"); err != nil {
		return err
	}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	body, err := message(ctx, c, o.syntheticPhone(), "Test event from the Sendgong CLI: "+o.name, o.channels, *sender, "sendgong-cli-trigger", "cli-trigger-"+randomHex(8), nm.SendOutboundBodyCategoryUtility)
	if err != nil {
		return err
	}
	out, err := c.Messages.Send(ctx, body)
	if err != nil {
		return err
	}
	fmt.Fprintf(d.Stdout, "Sent test message %s to %s: expect %s.\nIts message.* and attempt.* events show up in sendgong listen.\n", out.MessageId, o.syntheticPhone(), o.summary)
	return nil
}

// message builds a send. SMS needs a sender ID: the one given, else the
// workspace's first approved one.
func message(ctx context.Context, c *nm.Client, to, text string, channels []string, sender, ref, clientRef string, cat nm.SendOutboundBodyCategory) (nm.SendOutboundBody, error) {
	if len(channels) == 0 {
		return nm.SendOutboundBody{}, usageError{"name at least one channel"}
	}
	content := nm.Content{}
	for _, ch := range channels {
		switch ch {
		case "sms":
			if sender == "" {
				acc, err := c.Account.Get(ctx)
				if err != nil {
					return nm.SendOutboundBody{}, err
				}
				if acc.SenderIds == nil || len(*acc.SenderIds) == 0 {
					return nm.SendOutboundBody{}, errors.New("the workspace has no SMS sender ID yet: pass --sender or add one in the portal")
				}
				sender = (*acc.SenderIds)[0]
			}
			content.Sms = &nm.SMSContent{SenderId: sender, Text: nm.Ptr(text)}
		case "whatsapp":
			content.Whatsapp = &nm.WhatsAppContent{Text: nm.Ptr(text)}
		default:
			return nm.SendOutboundBody{}, usageError{"the CLI sends text by sms and whatsapp; use the API for " + ch}
		}
	}
	return nm.SendOutboundBody{ClientRef: clientRef, Category: cat, Channels: &channels, Content: content, Recipient: nm.OutboundRecipientBody{Ref: ref, Phone: nm.Ptr(to)}}, nil
}

func splitList(raw string) []string {
	out := []string{}
	for _, s := range strings.Split(raw, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}
