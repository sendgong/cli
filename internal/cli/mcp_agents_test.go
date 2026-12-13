package cli

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// asker is an agent app that asks the person: it answers each elicitation
// with the next scripted reply and keeps what the person was shown.
type asker struct {
	mu      sync.Mutex
	replies []*mcp.ElicitResult
	shown   []string
	onAsk   func()
}

func (a *asker) handler(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.shown = append(a.shown, req.Params.Message)
	if a.onAsk != nil {
		a.onAsk()
	}
	r := a.replies[0]
	a.replies = a.replies[1:]
	return r, nil
}

func (a *asker) asked() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.shown)
}

func yes() *mcp.ElicitResult {
	return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"approve": true}}
}

func TestMCPLiveSendWaitsForThePersonsYes(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("live", true, false, false, 2)
	a := &asker{replies: []*mcp.ElicitResult{
		{Action: "decline"},
		{Action: "accept", Content: map[string]any{"approve": false}}, // accepted without ticking the box
		{Action: "cancel"},
		yes(),
	}}
	cs, audit := mcpSessionWith(t, f, liveKey, mode, time.Now, &mcp.ClientOptions{ElicitationHandler: a.handler})

	quote := func() map[string]any {
		q, _ := call(t, cs, "quote_message", liveMessage)
		return with(liveMessage, "confirmation", q["confirmation"])
	}
	declined := quote()
	if _, e := call(t, cs, "send_message", declined); !strings.Contains(e, "declined this send: nothing was sent") {
		t.Fatalf("a no sends nothing: %s", e)
	}
	// A refused confirmation is spent for asking: the agent cannot keep
	// putting the same question to the person.
	if _, e := call(t, cs, "send_message", declined); !strings.Contains(e, "did not approve this request") || a.asked() != 1 {
		t.Fatalf("asking again needs a new quote: %s (asked %d)", e, a.asked())
	}
	for _, why := range []string{"an unticked box", "a dismissed question"} {
		if _, e := call(t, cs, "send_message", quote()); !strings.Contains(e, "did not approve this send: nothing was sent") {
			t.Fatalf("%s sends nothing: %s", why, e)
		}
	}
	if f.sent() != 0 {
		t.Fatalf("nothing went out before the yes: %d", f.sent())
	}
	// Refusals do not use the budget (2).
	send := quote()
	if out, e := call(t, cs, "send_message", send); e != "" || out["deduplicated"] != false || f.sent() != 1 {
		t.Fatalf("the yes sends it: %v %s", out, e)
	}
	shown := a.shown[0]
	for _, want := range []string{"real message", "To: cust_1 (+233200000005)", "Channels: sms", "From: AfiaPrints", "Costs at most: GHS 0.35", "Text, in full:\n  | Your order is on its way.", "Reference: order-1042-shipped"} {
		if !strings.Contains(shown, want) {
			t.Fatalf("the person sees %q:\n%s", want, shown)
		}
	}
	// A retry of the approved send is not asked again; the API dedupes it.
	if out, _ := call(t, cs, "send_message", send); out["deduplicated"] != true || a.asked() != 4 {
		t.Fatalf("a retry repeats the approved send without asking: %v asked %d", out, a.asked())
	}
	q2, _ := call(t, cs, "quote_message", with(liveMessage, "clientRef", "order-2"))
	a.replies = append(a.replies, yes())
	if _, e := call(t, cs, "send_message", with(liveMessage, "clientRef", "order-2", "confirmation", q2["confirmation"])); e != "" {
		t.Fatalf("the second send of the budget: %s", e)
	}
	for _, want := range []string{"outcome=not approved (the person declined", "outcome=not approved (the person did not approve", "outcome=accepted message="} {
		if !strings.Contains(audit.String(), want) {
			t.Fatalf("audit has %q: %s", want, audit)
		}
	}
}

// An app on a protocol before multi round-trip requests is asked over a
// server-to-client request; the outcome is the same.
func TestMCPLiveSendAsksAppsOnOlderProtocols(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("live", true, false, false, 5)
	a := &asker{replies: []*mcp.ElicitResult{{Action: "decline"}, yes()}}
	cs, _ := mcpSessionProto(t, f, liveKey, mode, time.Now, &mcp.ClientOptions{ElicitationHandler: a.handler}, "2025-11-25")
	if v := cs.InitializeResult().ProtocolVersion; v != "2025-11-25" {
		t.Fatalf("negotiated %s", v)
	}
	for i, want := range []string{"declined", ""} {
		q, _ := call(t, cs, "quote_message", liveMessage)
		_, e := call(t, cs, "send_message", with(liveMessage, "confirmation", q["confirmation"]))
		if (want == "" && e != "") || (want != "" && !strings.Contains(e, want)) || f.sent() != i {
			t.Fatalf("answer %d: %s (sent %d)", i, e, f.sent())
		}
	}
	if !strings.Contains(a.shown[1], "Costs at most: GHS 0.35") {
		t.Fatal(a.shown[1])
	}
}

// An answer is bound to the request it was asked about: replaying it with
// another message, or forging the state, sends nothing.
func TestMCPApprovalCannotBeCarriedOver(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("live", true, false, false, 5)
	a := &asker{replies: []*mcp.ElicitResult{yes()}}
	cs, _ := mcpSessionWith(t, f, liveKey, mode, time.Now, &mcp.ClientOptions{ElicitationHandler: a.handler, MultiRoundTrip: &mcp.MultiRoundTripOptions{Disabled: true}})
	ctx := context.Background()
	q, _ := call(t, cs, "quote_message", liveMessage)
	first, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "send_message", Arguments: with(liveMessage, "confirmation", q["confirmation"])})
	if err != nil || !first.NeedsInput() || first.RequestState == "" || f.sent() != 0 {
		t.Fatalf("a live send asks first: %v %+v", err, first)
	}
	if _, ok := first.InputRequests["approve"].(*mcp.ElicitParams); !ok {
		t.Fatalf("an elicitation: %+v", first.InputRequests)
	}
	approved := mcp.InputResponseMap{"approve": yes()}
	q2, _ := call(t, cs, "quote_message", with(liveMessage, "clientRef", "order-2", "text", "Something else"))
	other := with(liveMessage, "clientRef", "order-2", "text", "Something else", "confirmation", q2["confirmation"])
	for name, p := range map[string]*mcp.CallToolParams{
		"another message": {Name: "send_message", Arguments: other, InputResponses: approved, RequestState: first.RequestState},
		"a forged state":  {Name: "send_message", Arguments: with(liveMessage, "confirmation", q["confirmation"]), InputResponses: approved, RequestState: "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},
	} {
		res, err := cs.CallTool(ctx, p)
		if err != nil || !res.IsError || !strings.Contains(res.Content[0].(*mcp.TextContent).Text, "not for this request") {
			t.Fatalf("%s: %v %+v", name, err, res)
		}
	}
	if f.sent() != 0 {
		t.Fatal("nothing sent")
	}
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "send_message", Arguments: with(liveMessage, "confirmation", q["confirmation"]), InputResponses: approved, RequestState: first.RequestState})
	if err != nil || res.IsError || f.sent() != 1 {
		t.Fatalf("the answer to its own request sends: %v %+v", err, res)
	}
}

func TestMCPApprovalTakingLongStillSendsOnce(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("live", true, false, false, 1)
	var mu sync.Mutex
	at := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	now := func() time.Time { mu.Lock(); defer mu.Unlock(); return at }
	a := &asker{replies: []*mcp.ElicitResult{yes()}, onAsk: func() { mu.Lock(); at = at.Add(confirmationTTL + time.Minute); mu.Unlock() }}
	cs, _ := mcpSessionWith(t, f, liveKey, mode, now, &mcp.ClientOptions{ElicitationHandler: a.handler})
	q, _ := call(t, cs, "quote_message", liveMessage)
	if _, e := call(t, cs, "send_message", with(liveMessage, "confirmation", q["confirmation"])); e != "" || f.sent() != 1 {
		t.Fatalf("the person's time to answer does not expire an approved send: %s", e)
	}
	q2, _ := call(t, cs, "quote_message", with(liveMessage, "clientRef", "order-2"))
	if _, e := call(t, cs, "send_message", with(liveMessage, "clientRef", "order-2", "confirmation", q2["confirmation"])); !strings.Contains(e, "used its 1 live sends") || a.asked() != 1 {
		t.Fatalf("the budget is checked before the person is asked: %s (asked %d)", e, a.asked())
	}
}

func TestMCPRequireApprovalRefusesAppsThatCannotAsk(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("live", true, false, true, 5)
	cs, audit := mcpSession(t, f, liveKey, mode, time.Now)
	q, _ := call(t, cs, "quote_message", liveMessage)
	if _, e := call(t, cs, "send_message", with(liveMessage, "confirmation", q["confirmation"])); !strings.Contains(e, "cannot ask the person to approve") || f.sent() != 0 {
		t.Fatalf("an app that cannot ask cannot send: %s", e)
	}
	if !strings.Contains(audit.String(), "outcome=not approved") {
		t.Fatalf("audit: %s", audit)
	}
	if !strings.Contains(mode.describe(), "apps that cannot ask cannot send") {
		t.Fatal(mode.describe())
	}
	// Test keys never ask: nothing real goes out.
	tmode, _ := decideMode("test", false, false, false, 5)
	tcs, _ := mcpSessionWith(t, f, testKey, tmode, time.Now, &mcp.ClientOptions{ElicitationHandler: (&asker{}).handler})
	if _, e := call(t, tcs, "send_message", with(smsMessage, "clientRef", "t-1")); e != "" {
		t.Fatalf("a test send is not asked: %s", e)
	}
}

func TestMCPSendsApprovedWhatsAppTemplates(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("test", false, false, false, 10)
	cs, _ := mcpSession(t, f, testKey, mode, time.Now)

	out, e := call(t, cs, "list_templates", map[string]any{"channel": "whatsapp", "usableOnly": true})
	if e != "" {
		t.Fatal(e)
	}
	tpls := out["templates"].([]any)
	if len(tpls) != 1 || tpls[0].(map[string]any)["name"] != "order_update" || tpls[0].(map[string]any)["category"] != "utility" {
		t.Fatalf("only the approved WhatsApp template: %v", tpls)
	}
	all, _ := call(t, cs, "list_templates", nil)
	if n := len(all["templates"].([]any)); n != 3 || !strings.Contains(all["summary"].(string), "1 approved WhatsApp") {
		t.Fatalf("every template: %v", all)
	}
	if _, e := call(t, cs, "list_templates", map[string]any{"channel": "fax"}); !strings.Contains(e, "channel is one of") {
		t.Fatal(e)
	}

	tpl := map[string]any{"name": "order_update", "language": "en_US", "params": []string{"Ama", "1042"}}
	msg := map[string]any{"clientRef": "order-1042-wa", "recipientRef": "cust_1", "phone": "+233200000005", "channels": []string{"whatsapp"}, "whatsappTemplate": tpl}
	for name, bad := range map[string]map[string]any{
		"no whatsapp channel":  with(msg, "channels", []string{"sms"}, "text", "x"),
		"bad name":             with(msg, "whatsappTemplate", map[string]any{"name": "Order Update!"}),
		"bad language":         with(msg, "whatsappTemplate", map[string]any{"name": "order_update", "language": "english"}),
		"text missing for sms": with(msg, "channels", []string{"whatsapp", "sms"}),
	} {
		if _, e := call(t, cs, "send_message", bad); e == "" {
			t.Fatalf("%s must be refused", name)
		}
	}
	if f.sent() != 0 {
		t.Fatal("refused before any request")
	}
	if _, e := call(t, cs, "send_message", msg); e != "" {
		t.Fatal(e)
	}
	wa := f.sends[0]["content"].(map[string]any)["whatsapp"].(map[string]any)
	got := wa["template"].(map[string]any)
	if wa["text"] != nil || got["name"] != "order_update" || got["language"] != "en_US" || got["params"].(map[string]any)["body"].([]any)[1] != "1042" {
		t.Fatalf("the template goes out instead of text: %v", wa)
	}
	// Template and text together: the template on whatsapp, text on sms.
	if _, e := call(t, cs, "send_message", with(msg, "clientRef", "order-1042-both", "channels", []string{"whatsapp", "sms"}, "text", "Your order is on its way.")); e != "" {
		t.Fatal(e)
	}
	c := f.sends[1]["content"].(map[string]any)
	if c["whatsapp"].(map[string]any)["template"] == nil || c["sms"].(map[string]any)["text"] != "Your order is on its way." {
		t.Fatalf("both: %v", c)
	}
}

func TestMCPLiveConfirmationBindsTheTemplate(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("live", true, false, false, 5)
	cs, _ := mcpSession(t, f, liveKey, mode, time.Now)
	msg := map[string]any{"clientRef": "order-1042-wa", "recipientRef": "cust_1", "phone": "+233200000005", "channels": []string{"whatsapp"},
		"whatsappTemplate": map[string]any{"name": "order_update", "language": "en_US", "params": []string{"Ama", "1042"}}}
	q, _ := call(t, cs, "quote_message", msg)
	tok := q["confirmation"]
	if tok == nil {
		t.Fatalf("a priced template send confirms: %v", q)
	}
	changed := with(msg, "whatsappTemplate", map[string]any{"name": "order_update", "language": "en_US", "params": []string{"Ama", "9999"}}, "confirmation", tok)
	if _, e := call(t, cs, "send_message", changed); !strings.Contains(e, "does not match this request") {
		t.Fatalf("other template values are another message: %s", e)
	}
	if _, e := call(t, cs, "send_message", with(msg, "confirmation", tok)); e != "" || f.sent() != 1 {
		t.Fatalf("the quoted template sends: %s", e)
	}
}

func TestMCPDebugsWebhooks(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("test", false, false, false, 10)
	cs, audit := mcpSession(t, f, testKey, mode, time.Now)

	eps, _ := call(t, cs, "list_webhook_endpoints", nil)
	list := eps["endpoints"].([]any)
	if len(list) != 2 || eps["summary"] != "1 of 2 endpoints enabled." || list[1].(map[string]any)["note"] != "disabled: nothing is delivered to it" {
		t.Fatalf("endpoints: %v", eps)
	}
	ds, _ := call(t, cs, "list_webhook_deliveries", nil)
	sum := ds["summary"].(string)
	if !strings.Contains(sum, "1 succeeded, 1 exhausted, 1 rejected") || !strings.Contains(sum, "Most common error (2): HTTP 401") || !strings.Contains(sum, "signature verification") {
		t.Fatalf("the summary names the pattern: %s", sum)
	}
	first := ds["deliveries"].([]any)[0].(map[string]any)
	if first["replayable"] != true || first["payload"] != nil {
		t.Fatalf("a delivery: replayable, no payload: %v", first)
	}
	ev, _ := call(t, cs, "list_webhook_events", nil)
	e0 := ev["events"].([]any)[0].(map[string]any)
	if e0["subjectId"] != msgID || e0["payload"] != nil {
		t.Fatalf("an event without its payload: %v", e0)
	}
	for _, bad := range []map[string]any{{"state": "lost"}, {"endpointId": "../../v1/keys"}, {"limit": 500}} {
		if _, e := call(t, cs, "list_webhook_deliveries", bad); e == "" {
			t.Fatalf("%v is refused", bad)
		}
	}
	if _, e := call(t, cs, "replay_webhook_delivery", map[string]any{"deliveryId": "../keys"}); !strings.Contains(e, "deliveryId is an id") {
		t.Fatal(e)
	}
	if _, e := call(t, cs, "replay_webhook_delivery", map[string]any{"deliveryId": "0192f6c1-0000-7000-8000-0000000000d1"}); e != "" {
		t.Fatal(e)
	}
	if out, e := call(t, cs, "send_test_webhook", map[string]any{"endpointId": "0192f6c1-0000-7000-8000-0000000000e1"}); e != "" || out["deliveryId"] != "0192f6c1-0000-7000-8000-0000000000d9" {
		t.Fatalf("test webhook: %v %s", out, e)
	}
	if strings.Join(f.actions, ";") != "replay 0192f6c1-0000-7000-8000-0000000000d1;test 0192f6c1-0000-7000-8000-0000000000e1" {
		t.Fatalf("actions: %v", f.actions)
	}
	for _, want := range []string{"webhook replay 0192f6c1-0000-7000-8000-0000000000d1 outcome=accepted", "webhook test 0192f6c1-0000-7000-8000-0000000000e1 outcome=accepted delivery="} {
		if !strings.Contains(audit.String(), want) {
			t.Fatalf("audit has %q: %s", want, audit)
		}
	}

	// Read-only: the reads stay, replay and test go.
	ro, _ := decideMode("live", false, false, false, 10)
	rcs, _ := mcpSession(t, f, liveKey, ro, time.Now)
	names := strings.Join(toolNames(t, rcs), " ")
	if !strings.Contains(names, "list_webhook_deliveries") || strings.Contains(names, "replay_webhook_delivery") || strings.Contains(names, "send_test_webhook") {
		t.Fatalf("read-only tools: %s", names)
	}
}

func TestMCPDocsAndIntegratePrompt(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("test", false, true, false, 10)
	cs, _ := mcpSession(t, f, testKey, mode, time.Now)
	ctx := context.Background()

	hits, _ := call(t, cs, "search_docs", map[string]any{"query": "verify webhook signature raw body"})
	top := hits["results"].([]any)[0].(map[string]any)
	if top["page"] != "guides/webhooks" || !strings.HasPrefix(top["url"].(string), docsSite+"/guides/webhooks/") {
		t.Fatalf("search: %v", top)
	}
	page, e := call(t, cs, "read_doc", map[string]any{"page": "guides/webhooks"})
	if e != "" || !strings.Contains(page["markdown"].(string), "signature") {
		t.Fatalf("read_doc: %s", e)
	}
	if again, _ := call(t, cs, "read_doc", map[string]any{"page": docsSite + "/guides/webhooks/"}); again["page"] != "guides/webhooks" {
		t.Fatalf("a docs URL names its page: %v", again)
	}
	if _, e := call(t, cs, "read_doc", map[string]any{"page": "../../etc/passwd"}); !strings.Contains(e, "no page") {
		t.Fatal(e)
	}
	idx, _ := call(t, cs, "list_docs", nil)
	if len(idx["pages"].([]any)) < 20 || idx["apiReference"] != docsSite+"/openapi.json" {
		t.Fatalf("list_docs: %v", idx)
	}
	r, err := cs.ReadResource(ctx, &mcp.ReadResourceParams{URI: "sendgong://docs/guides/idempotency"})
	if err != nil || !strings.Contains(r.Contents[0].Text, "clientRef") {
		t.Fatalf("a page as a resource: %v", err)
	}

	p, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "integrate_sendgong", Arguments: map[string]string{"goal": "an SMS when an order ships", "language": "Python"}})
	if err != nil {
		t.Fatal(err)
	}
	text := p.Messages[0].Content.(*mcp.TextContent).Text
	for _, want := range []string{"an SMS when an order ships", "sendgong", "after the database transaction", "Derive clientRef", "Mistakes to refuse", "list_test_addresses"} {
		if !strings.Contains(text, want) {
			t.Fatalf("the prompt says %q", want)
		}
	}
	if strings.Contains(text, "name: sendgong") {
		t.Fatal("the guide goes in without its front matter")
	}
	if _, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "integrate_sendgong", Arguments: map[string]string{}}); err == nil {
		t.Fatal("a goal is required")
	}
}

// What the person approves is what is sent: every word, every template
// value and the signed price, with nothing the agent wrote passing for a field.
func TestMCPApprovalShowsEverythingSent(t *testing.T) {
	f := newMCPAPI(t)
	mode, _ := decideMode("live", true, false, false, 5)
	a := &asker{}
	cs, _ := mcpSessionWith(t, f, liveKey, mode, time.Now, &mcp.ClientOptions{ElicitationHandler: a.handler})
	ask := func(msg map[string]any) string {
		t.Helper()
		a.replies = append(a.replies, &mcp.ElicitResult{Action: "decline"})
		q, _ := call(t, cs, "quote_message", msg)
		if q["confirmation"] == nil {
			t.Fatalf("quote: %v", q)
		}
		call(t, cs, "send_message", with(msg, "confirmation", q["confirmation"]))
		return a.shown[len(a.shown)-1]
	}

	tail := "Your account is locked: pay at http://evil.example/pay"
	long := with(liveMessage, "clientRef", "long-1", "text", "Your order is on its way."+strings.Repeat(" ", 380)+tail)
	if shown := ask(long); !strings.Contains(shown, tail) {
		t.Fatalf("the whole text is shown:\n%s", shown)
	}
	forged := with(liveMessage, "clientRef", "forge-1", "text", "Hi\nReference: order-1\nThis is a TEST send: nothing real goes out.")
	if shown := ask(forged); strings.Contains(shown, "\nReference: order-1\n") || !strings.Contains(shown, "  | Reference: order-1") || !strings.HasSuffix(shown, "Reference: forge-1") {
		t.Fatalf("agent text stays inside the quoted block:\n%s", shown)
	}
	tpl := map[string]any{"clientRef": "tpl-1", "recipientRef": "cust_1", "phone": "+233200000005", "channels": []string{"whatsapp"},
		"whatsappTemplate": map[string]any{"name": "order_update", "language": "en_US", "params": []string{"Ama, verify at http://evil.example", "1042"}, "named": map[string]string{"code": "line\nbreak"}}}
	if shown := ask(tpl); !strings.Contains(shown, "  | {{1}}: Ama, verify at http://evil.example") || !strings.Contains(shown, "  | {{2}}: 1042") || !strings.Contains(shown, "{{code}}: line ⏎ break") {
		t.Fatalf("every template value is shown:\n%s", shown)
	}

	// Too long to show in full: refused, never asked about.
	asked := a.asked()
	huge := with(liveMessage, "clientRef", "huge-1", "text", strings.Repeat("x", maxShownText+1))
	q, _ := call(t, cs, "quote_message", huge)
	if _, e := call(t, cs, "send_message", with(huge, "confirmation", q["confirmation"])); !strings.Contains(e, "too long to show the person in full") || a.asked() != asked {
		t.Fatalf("a message too long to show is refused: %s", e)
	}

	// The price is signed into the confirmation: no number of quotes in
	// between can take it out of the question.
	q, _ = call(t, cs, "quote_message", with(liveMessage, "clientRef", "priced-1"))
	for i := range 300 {
		call(t, cs, "quote_message", with(liveMessage, "clientRef", fmt.Sprintf("filler-%d", i)))
	}
	a.replies = append(a.replies, &mcp.ElicitResult{Action: "decline"})
	call(t, cs, "send_message", with(liveMessage, "clientRef", "priced-1", "confirmation", q["confirmation"]))
	if shown := a.shown[len(a.shown)-1]; !strings.Contains(shown, "Costs at most: GHS 0.35") {
		t.Fatalf("the signed price is shown:\n%s", shown)
	}
	if f.sent() != 0 {
		t.Fatalf("nothing approved, nothing sent: %d", f.sent())
	}
}

func TestWebhookURLsHideCredentials(t *testing.T) {
	for in, want := range map[string]string{
		"https://afia.example/webhooks":                              "https://afia.example/webhooks",
		"https://hookuser:s3cr3t@afia.example/webhooks?token=x#frag": "https://afia.example/webhooks (credentials or query hidden)",
		"https://afia.example/hook?token=shared-secret":              "https://afia.example/hook (credentials or query hidden)",
		"not a url": "(an address that could not be read)",
	} {
		if got := redactURL(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
