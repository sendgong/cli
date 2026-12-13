package cli

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// A quote's confirmation proves the agent was shown the price, not that the
// person agreed: a careless or manipulated agent could quote and send
// without asking. Elicitation asks the person through the agent app itself;
// the model neither sees the question nor answers it. So when the app
// supports it, a first live send goes out only on the person's explicit yes.
//
// On the current protocol (SEP-2322) the send answers with an input request
// and a signed request state; the app asks the person and calls send_message
// again with their answer. The state binds the answer to the confirmation and
// the exact request, so an answer cannot be carried over to another message.
// The SDK asks apps on older protocol versions directly, the same way.

// approvalWait bounds how long after asking an answer still counts.
const approvalWait = 30 * time.Minute

const approvalInput = "approve"

var (
	errDeclined    = errors.New("the person declined this send: nothing was sent. Do not send it again unless they ask")
	errNotApproved = errors.New("the person did not approve this send: nothing was sent")
	errCannotAsk   = errors.New("this agent app cannot ask the person to approve a send, and the server was started with --require-approval: nothing was sent. Use an app that supports MCP elicitation, or send from the portal")
	errBadApproval = errors.New("this approval is not for this request, or came too late: nothing was sent. Quote the request again")
)

// approvalSchema asks for an explicit yes: a host that accepts without the
// person ticking the box sends nothing.
var approvalSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"approve": map[string]any{"type": "boolean", "title": "Send this message", "description": "Tick to send this real message; leave it to send nothing.", "default": false},
	},
	"required": []string{"approve"},
}

// canAsk reports whether the agent app on the other end supports form
// elicitation.
func canAsk(ss *mcp.ServerSession) bool {
	if ss == nil {
		return false
	}
	p := ss.InitializeParams()
	if p == nil || p.Capabilities == nil || p.Capabilities.Elicitation == nil {
		return false
	}
	e := p.Capabilities.Elicitation
	return e.Form != nil || e.URL == nil
}

// askState signs the moment the person was asked, the confirmation and the
// request.
func (c *confirmer) askState(token string, in sendIntent) string {
	var ts [8]byte
	binary.BigEndian.PutUint64(ts[:], uint64(c.now().Unix()))
	return base64.RawURLEncoding.EncodeToString(append(ts[:], c.askMAC(ts[:], token, in)...))
}

func (c *confirmer) askMAC(ts []byte, token string, in sendIntent) []byte {
	m := hmac.New(sha256.New, c.key)
	m.Write([]byte("approve\x00"))
	m.Write(ts)
	m.Write([]byte(token))
	m.Write([]byte{0})
	m.Write(in.digest())
	return m.Sum(nil)[:16]
}

// checkAskState verifies a returned state: this server asked about this
// confirmation and request while the confirmation was valid, not long ago.
func (c *confirmer) checkAskState(state, token string, in sendIntent) error {
	raw, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil || len(raw) != 8+16 || !hmac.Equal(raw[8:], c.askMAC(raw[:8], token, in)) {
		return errBadApproval
	}
	asked := time.Unix(int64(binary.BigEndian.Uint64(raw[:8])), 0)
	tok, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(tok) != tokenLen {
		return errBadApproval
	}
	expires := time.Unix(tokenExpiry(tok), 0)
	if asked.After(expires) || c.now().Sub(asked) > approvalWait {
		return errBadApproval
	}
	return nil
}

// What the question can show in full. The person approves exactly what is
// sent, so a message longer than this is not asked about: it is refused.
const (
	maxShownText  = 2000
	maxShownField = 300 // subject, each template value
)

var errTooLongToShow = fmt.Errorf("this message is too long to show the person in full for approval (text over %d characters, or a subject or template value over %d): nothing was sent. Send it from your own code", maxShownText, maxShownField)

// showable reports whether the question can show all of it.
func showable(it sendIntent) bool {
	n := func(s string) int { return utf8.RuneCountInString(s) }
	if n(it.Text) > maxShownText || n(it.Subject) > maxShownField {
		return false
	}
	if t := it.Template; t != nil {
		for _, v := range t.Params {
			if n(v) > maxShownField {
				return false
			}
		}
		for k, v := range t.Named {
			if n(k) > maxShownField || n(v) > maxShownField {
				return false
			}
		}
	}
	return true
}

// approvalRequest is the question for the person.
func approvalRequest(it sendIntent, cost money) mcp.InputRequestMap {
	return mcp.InputRequestMap{approvalInput: &mcp.ElicitParams{Mode: "form", Message: approvalMessage(it, cost), RequestedSchema: approvalSchema}}
}

// approvalAnswer reads the person's answer from the retried call.
func approvalAnswer(resp mcp.InputResponseMap) error {
	r, ok := resp[approvalInput].(*mcp.ElicitResult)
	switch {
	case !ok || r == nil:
		return errNotApproved
	case r.Action == "decline":
		return errDeclined
	case r.Action == "accept" && r.Content["approve"] == true:
		return nil
	default:
		return errNotApproved
	}
}

// approvalMessage is what the person reads: who, how, from whom, what it
// costs and what it says. Agent-written values are kept on their own
// indented lines, so they cannot pass for one of the fields.
func approvalMessage(it sendIntent, cost money) string {
	var b strings.Builder
	b.WriteString("An AI agent wants to send a real message through sendgong.\n\n")
	to := it.RecipientRef
	if addr := strings.Join(nonEmpty(it.Phone, it.Email), ", "); addr != "" {
		to += " (" + addr + ")"
	}
	fmt.Fprintf(&b, "To: %s\n", to)
	fmt.Fprintf(&b, "Channels: %s\n", strings.Join(it.Channels, " then "))
	if from := senders(it); len(from) > 0 {
		fmt.Fprintf(&b, "From: %s\n", strings.Join(from, ", "))
	}
	fmt.Fprintf(&b, "Category: %s\n", it.Category)
	fmt.Fprintf(&b, "Costs at most: %s\n", cost.Text)
	if t := it.Template; t != nil {
		fmt.Fprintf(&b, "WhatsApp template: %s (%s)\n", t.Name, t.Language)
		for i, v := range t.Params {
			fmt.Fprintf(&b, "  | {{%d}}: %s\n", i+1, oneLine(v))
		}
		for _, k := range slices.Sorted(maps.Keys(t.Named)) {
			fmt.Fprintf(&b, "  | {{%s}}: %s\n", oneLine(k), oneLine(t.Named[k]))
		}
	}
	if it.Subject != "" {
		fmt.Fprintf(&b, "Subject:\n  | %s\n", oneLine(it.Subject))
	}
	if it.Text != "" {
		b.WriteString("Text, in full:\n")
		for _, line := range strings.Split(strings.ReplaceAll(it.Text, "\r\n", "\n"), "\n") {
			fmt.Fprintf(&b, "  | %s\n", strings.ReplaceAll(line, "\r", " ⏎ "))
		}
	}
	fmt.Fprintf(&b, "Reference: %s", it.ClientRef)
	return b.String()
}

// oneLine is s on one line, its line breaks shown.
func oneLine(s string) string {
	return strings.NewReplacer("\r\n", " ⏎ ", "\n", " ⏎ ", "\r", " ⏎ ").Replace(s)
}

func nonEmpty(ss ...string) []string {
	out := []string{}
	for _, s := range ss {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}
