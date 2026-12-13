// Command Sendgong is the Sendgong CLI: sign in from a terminal, send test
// messages, forward test-mode webhook events to a local server, and serve
// Sendgong to AI agents (sendgong mcp).
package main

import (
	"context"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/sendgong/cli/internal/cli"
)

// version is set by release builds: -ldflags "-X main.version=1.0.0".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := cli.Run(ctx, os.Args[1:], cli.SystemDeps(buildVersion()))
	stop()
	os.Exit(code)
}

// buildVersion is the release's version, else the module version go install
// recorded (go install github.com/sendgong/cli/cmd/sendgong@v1.0.0), else dev.
func buildVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return version
}
