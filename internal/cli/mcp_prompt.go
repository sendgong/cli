package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// integrate_sendgong: a prompt the person picks in their agent app ("/mcp
// Sendgong integrate_sendgong" in Claude Code) to have the agent add
// Sendgong to the code base in front of it, the right way.

var sdkFor = map[string]string{
	"typescript": "@sendgong/sdk (npm install @sendgong/sdk; also on JSR)",
	"python":     "Sendgong (pip install Sendgong; import Sendgong; sync and async clients)",
	"go":         "github.com/sendgong/sendgong-go (go get github.com/sendgong/sendgong-go)",
}

func addIntegratePrompt(srv *mcp.Server) {
	srv.AddPrompt(&mcp.Prompt{Name: "integrate_sendgong", Title: "Add Sendgong to this code base",
		Description: "Plan and write a Sendgong integration in the current repository: the SDK, idempotent sends from your own events, webhooks verified and deduped, tested in test mode.",
		Arguments: []*mcp.PromptArgument{
			{Name: "goal", Title: "What to send", Description: "e.g. an SMS when an order ships, login codes, invoice emails", Required: true},
			{Name: "language", Title: "Language", Description: "typescript, python or go (another language uses the HTTP API)"},
		}}, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		goal := strings.TrimSpace(req.Params.Arguments["goal"])
		if goal == "" {
			return nil, fmt.Errorf("goal is required: what should the code send, and when?")
		}
		return &mcp.GetPromptResult{Description: "Integrate sendgong: " + clip(goal, 80),
			Messages: []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: integratePrompt(goal, req.Params.Arguments["language"])}}}}, nil
	})
}

func integratePrompt(goal, language string) string {
	lang := strings.ToLower(strings.TrimSpace(language))
	sdk, ok := sdkFor[lang]
	if !ok {
		langs := []string{}
		for l := range sdkFor {
			langs = append(langs, l)
		}
		slices.Sort(langs)
		sdk = "the SDK for the repository's language if there is one (" + strings.Join(langs, ", ") + "), otherwise the HTTP API with the rules below"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Add Sendgong to this repository so that it can: %s\n\n", goal)
	b.WriteString("Work in this order, and show me the plan before writing code:\n\n")
	fmt.Fprintf(&b, "1. Read the repository: where the triggering event happens, how it stores data and runs background work, how it is configured and tested. Use %s.\n", sdk)
	b.WriteString("2. Call get_account and list_channels to see the workspace, its mode, sender IDs and which channels are on; list_templates if WhatsApp is involved. Use search_docs and read_doc for anything below you are unsure of.\n")
	b.WriteString("3. Send after the database transaction that records the event commits, never inside it; if the repository has an outbox or a job queue, send from there. Derive clientRef from the event (e.g. order-<id>-shipped) so a retry repeats it.\n")
	b.WriteString("4. recipient.ref is the repository's own id for the person; pass phone or email beside it. Choose the category (utility, authentication for codes, marketing) and the channel order, with content for every channel listed. For login codes use the OTP endpoints instead.\n")
	b.WriteString("5. Read the API key from the environment (SENDGONG_API_KEY), server-side only; document it in the repository's example env file without a value.\n")
	b.WriteString("6. If the repository needs to know outcomes, add a webhook route: verify the signature on the raw body with the SDK, answer 2xx at once, dedupe on the event id, ignore an older sequence, and do the work afterwards.\n")
	b.WriteString("7. Handle errors by status and code: retry only no answer, 408, 425, 429 (Retry-After) and 5xx, with the same clientRef; log the request id, never message text or full numbers.\n")
	b.WriteString("8. Test with a test key and the synthetic addresses from list_test_addresses, covering delivered, failed and timeout. Use send_message here to try a real request in test mode, and get_message or list_request_logs to see what happened. No real phone numbers or emails in tests or fixtures.\n\n")
	b.WriteString("The rules in full (the Sendgong agent guide):\n\n")
	b.WriteString(agentGuideBody())
	return b.String()
}

// agentGuideBody is the guide without its front matter.
func agentGuideBody() string {
	if m := frontMatter.FindStringIndex(agentGuide); m != nil {
		return strings.TrimSpace(agentGuide[m[1]:])
	}
	return agentGuide
}
