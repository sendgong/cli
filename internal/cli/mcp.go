package cli

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// sendgong mcp: a Model Context Protocol server on stdin/stdout, so an AI
// agent (Claude Code, Cursor, Codex, …) can use Sendgong with the key
// sendgong login stored. The safety rules are in mcp_policy.go; the tools in
// mcp_tools.go. Nothing but protocol may reach stdout: diagnostics and the
// audit line of each send go to stderr, which agent hosts keep as the
// server's log.

func mcpCommand(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "mcp", "[--live [--require-approval]] [--read-only] [--max-live-sends N]\n\nAdd it to an agent, e.g. claude mcp add Sendgong -- sendgong mcp")
	live := fs.Bool("live", false, "allow sends with a live key (each needs a quote_message confirmation)")
	readOnly := fs.Bool("read-only", false, "never send or cancel, whatever the key")
	maxSends := fs.Int("max-live-sends", 10, "live sends allowed per session")
	mustApprove := fs.Bool("require-approval", false, "with --live: refuse sends when the agent app cannot ask you to approve each one")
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
	if *mustApprove && !*live {
		return usageError{"--require-approval goes with --live"}
	}
	mode, err := decideMode(s.env(), *live, *readOnly, *mustApprove, *maxSends)
	if err != nil {
		return err
	}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return fmt.Errorf("no randomness for confirmations: %w", err)
	}
	logger := slog.New(slog.NewTextHandler(d.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	srv := newMCPServer(mcpServer{api: c, mode: mode, confirm: newConfirmer(key, d.Now), audit: d.Stderr, version: d.Version, now: d.Now}, logger)
	fmt.Fprintf(d.Stderr, "sendgong mcp: %s\n", mode.describe())
	err = srv.Run(ctx, &mcp.IOTransport{Reader: io.NopCloser(d.Stdin), Writer: nopWriteCloser{d.Stdout}})
	if ctx.Err() != nil || errors.Is(err, io.EOF) {
		return nil // the host closed the session or the person pressed Ctrl-C
	}
	return err
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

// describe is the mode in one line, for the person and for the agent.
func (m mcpMode) describe() string {
	switch {
	case !m.Live && m.ReadOnly:
		return "test mode, read-only"
	case !m.Live:
		return "test mode: sends are simulated, nothing real goes out"
	case m.ReadOnly:
		return "LIVE key, read-only: sending needs sendgong mcp --live"
	default:
		approval := "you approve each send in your agent app when it can ask"
		if m.MustApprove {
			approval = "you approve each send in your agent app; apps that cannot ask cannot send"
		}
		return fmt.Sprintf("LIVE: real messages, real money; each send needs a quote confirmation and %s; at most %d sends this session", approval, m.MaxSends)
	}
}
