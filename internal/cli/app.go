// Package cli is the Sendgong command. Every effect (network, clock, files,
// the browser) comes in through Deps, so the commands are tested against
// fakes; the decisions (URLs, cursors, signatures, outcomes) are pure
// functions beside them.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	nm "github.com/sendgong/sendgong-go"
)

// Deps are the CLI's effects.
type Deps struct {
	// Stdin is read only by sendgong mcp, whose protocol it carries.
	Stdin          io.Reader
	Stdout, Stderr io.Writer
	Getenv         func(string) string
	HTTP           *http.Client
	Now            func() time.Time
	// Sleep waits d or until ctx ends.
	Sleep func(ctx context.Context, d time.Duration) error
	// OpenBrowser shows a URL to the person; an error only means they open it.
	OpenBrowser func(string) error
	Hostname    func() (string, error)
	// UserConfigDir is where the config directory goes unless SENDGONG_CONFIG names a file.
	UserConfigDir func() (string, error)
	Version       string
}

// SystemDeps are the real effects.
func SystemDeps(version string) Deps {
	return Deps{
		Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr, Getenv: os.Getenv,
		HTTP: &http.Client{Timeout: 30 * time.Second}, Now: time.Now, Sleep: sleep,
		OpenBrowser: openBrowser, Hostname: os.Hostname, UserConfigDir: os.UserConfigDir, Version: version,
	}
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func openBrowser(u string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", u).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", u).Start()
	default:
		return exec.Command("xdg-open", u).Start()
	}
}

// usageError is a mistake in the command line: exit status 2.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

type command struct {
	name, summary string
	run           func(ctx context.Context, d Deps, args []string) error
}

func commands() []command {
	return []command{
		{"login", "Sign in through the portal and store a CLI key", login},
		{"logout", "Revoke the stored CLI key and forget it", logout},
		{"whoami", "Show the workspace and mode of the stored key", whoami},
		{"keys", "Show the stored key; where to manage keys", keys},
		{"send", "Send a message", send},
		{"broadcasts", "Send one message to many people: broadcasts send, list, get", broadcasts},
		{"balance", "Show what each channel can spend", balance},
		{"trigger", "Send a test message with a known outcome", trigger},
		{"listen", "Forward test-mode webhook events to a local URL", listen},
		{"logs", "Follow the API request log: sendgong logs tail", logs},
		{"mcp", "Serve Sendgong to an AI agent (Model Context Protocol on stdio)", mcpCommand},
		{"version", "Print the version", func(_ context.Context, d Deps, _ []string) error {
			_, err := fmt.Fprintln(d.Stdout, "sendgong", d.Version)
			return err
		}},
	}
}

// Run runs one command line and returns the exit status.
func Run(ctx context.Context, args []string, d Deps) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		usage(d.Stdout)
		return 0
	}
	for _, c := range commands() {
		if c.name != args[0] {
			continue
		}
		err := c.run(ctx, d, args[1:])
		var u usageError
		switch {
		case err == nil, errors.Is(err, flag.ErrHelp):
			return 0
		case errors.As(err, &u):
			fmt.Fprintf(d.Stderr, "Sendgong %s: %s\nRun Sendgong %s -h for its options.\n", c.name, u.msg, c.name)
			return 2
		default:
			fmt.Fprintf(d.Stderr, "Sendgong %s: %s\n", c.name, describe(err))
			return 1
		}
	}
	fmt.Fprintf(d.Stderr, "sendgong: unknown command %q\n\n", args[0])
	usage(d.Stderr)
	return 2
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "sendgong: the Sendgong command line\n\nUsage: Sendgong <command> [options]\n\nCommands:")
	for _, c := range commands() {
		fmt.Fprintf(w, "  %-10s %s\n", c.name, c.summary)
	}
	fmt.Fprintln(w, "\nEnvironment: SENDGONG_API_KEY overrides the stored key, SENDGONG_API_URL the API address,\nSENDGONG_CONFIG the config file.")
}

// describe turns an error into one line a person can act on.
func describe(err error) string {
	var api *nm.APIError
	if errors.As(err, &api) {
		return err.Error()
	}
	var conn *nm.ConnectionError
	if errors.As(err, &conn) {
		return "could not reach the API: " + err.Error()
	}
	return err.Error()
}

// flags is a command's flag set: errors come back, never exit.
func flags(d Deps, name, args string) *flag.FlagSet {
	fs := flag.NewFlagSet("Sendgong "+name, flag.ContinueOnError)
	fs.SetOutput(d.Stderr)
	fs.Usage = func() {
		fmt.Fprintf(d.Stderr, "Usage: Sendgong %s %s\n\nOptions:\n", name, args)
		fs.PrintDefaults()
	}
	return fs
}

// parse reads flags wherever they stand, before or after the arguments
// (sendgong trigger fallback --sender X); "--" ends the flags. The
// arguments are left in fs.Args().
func parse(fs *flag.FlagSet, args []string) error {
	var positional []string
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return err
			}
			return usageError{err.Error()}
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		if consumed := len(args) - len(rest); consumed > 0 && args[consumed-1] == "--" {
			positional = append(positional, rest...)
			break
		}
		positional, args = append(positional, rest[0]), rest[1:]
	}
	return fs.Parse(append([]string{"--"}, positional...))
}

// apiURL is the API address: the flag, else SENDGONG_API_URL, else the
// stored one, else the SDK's default. Only https, or http to this machine.
func apiURL(flagValue string, d Deps, cfg Config) (string, error) {
	raw := firstOf(flagValue, d.Getenv("SENDGONG_API_URL"), cfg.APIURL, nm.DefaultBaseURL)
	u, err := url.Parse(strings.TrimRight(raw, "/"))
	if err != nil || u.Host == "" || (u.Scheme != "https" && !(u.Scheme == "http" && isLoopback(u.Hostname()))) {
		return "", usageError{"the API address must be an https URL (http only for this machine): " + raw}
	}
	return u.String(), nil
}

func isLoopback(host string) bool { return host == "localhost" || host == "127.0.0.1" || host == "::1" }

func firstOf(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

// session is the key and API address a command runs with.
type session struct {
	key, api string
	cfg      Config
}

// env is the key's mode, read from its prefix.
func (s session) env() string {
	switch {
	case strings.HasPrefix(s.key, "sg_test_"):
		return "test"
	case strings.HasPrefix(s.key, "sg_live_"):
		return "live"
	default:
		return ""
	}
}

func (s session) client(d Deps) (*nm.Client, error) {
	return nm.New(s.key, nm.WithBaseURL(s.api), nm.WithHTTPClient(d.HTTP), nm.WithUserAgent("sendgong-cli/"+d.Version))
}

// signedIn loads the key: SENDGONG_API_KEY, else the stored one.
func signedIn(d Deps, apiFlag string) (session, error) {
	path, err := configPath(d)
	if err != nil {
		return session{}, err
	}
	cfg, err := loadConfig(path)
	if err != nil {
		return session{}, err
	}
	key := firstOf(d.Getenv("SENDGONG_API_KEY"), cfg.APIKey)
	if key == "" {
		return session{}, errors.New("not signed in: run sendgong login (or set SENDGONG_API_KEY)")
	}
	api, err := apiURL(apiFlag, d, cfg)
	if err != nil {
		return session{}, err
	}
	return session{key: key, api: api, cfg: cfg}, nil
}

// requireTest refuses a live key for a test-mode command.
func requireTest(s session, what string) error {
	if s.env() != "test" {
		return fmt.Errorf("%s works in test mode only, and this key is not a test key: switch the portal to Test and run sendgong login", what)
	}
	return nil
}
