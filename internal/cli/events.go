package cli

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Pure helpers for listen and trigger.

// sign is Sendgong's webhook signature: hex HMAC-SHA256 of
// "<timestamp>.<body>" under the endpoint's secret.
func sign(secret string, ts int64, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(strconv.FormatInt(ts, 10) + "."))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// eventIDAt is the smallest UUIDv7 of instant t: as an event-log cursor it
// reads every event logged at t or later, and none before.
func eventIDAt(t time.Time) string {
	var b [16]byte
	ms := uint64(t.UnixMilli())
	for i := 0; i < 6; i++ {
		b[i] = byte(ms >> (40 - 8*i))
	}
	b[6], b[8] = 0x70, 0x80
	h := hex.EncodeToString(b[:])
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
}

// forwardURL reads --forward-to: "localhost:3000/webhooks" means
// http://localhost:3000/webhooks. Only http and https, with a host.
func forwardURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", usageError{"--forward-to is required, e.g. --forward-to localhost:3000/webhooks"}
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", usageError{"--forward-to must be an http or https URL: " + raw}
	}
	return u.String(), nil
}

// newSecret is a signing secret for one listen session.
func newSecret() string { return "whsec_cli_" + randomHex(24) }

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("crypto/rand unavailable: " + err.Error())
	}
	return hex.EncodeToString(b)
}

// outcome is a test-mode result sendgong trigger can produce.
type outcome struct {
	name, digit, summary string
	channels             []string
}

// outcomes follow the synthetic addresses: the last digit of
// +23320000000d picks what happens (docs: Test mode).
var outcomes = []outcome{
	{"delivered", "0", "delivered, with a delivery receipt", []string{"sms"}},
	{"failed", "1", "refused at submit", []string{"sms"}},
	{"timeout", "2", "accepted, never reported: the attempt times out", []string{"sms"}},
	{"unknown", "3", "outcome unknown (submission_unknown)", []string{"sms"}},
	{"rate-limited", "4", "rate limited, retried, then failed", []string{"sms"}},
	{"fallback", "6", "WhatsApp times out, then SMS delivers", []string{"whatsapp", "sms"}},
}

// outcomeNamed accepts "delivered" or "message.delivered".
func outcomeNamed(name string) (outcome, error) {
	name = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(name)), "message.")
	for _, o := range outcomes {
		if o.name == name {
			return o, nil
		}
	}
	names := make([]string, len(outcomes))
	for i, o := range outcomes {
		names[i] = o.name
	}
	return outcome{}, usageError{fmt.Sprintf("unknown outcome %q; one of: %s", name, strings.Join(names, ", "))}
}

// syntheticPhone is the test address for an outcome.
func (o outcome) syntheticPhone() string { return "+23320000000" + o.digit }

// eventFilter is --events: empty passes everything.
func eventFilter(raw string) func(string) bool {
	want := map[string]bool{}
	for _, t := range strings.Split(raw, ",") {
		if t = strings.TrimSpace(t); t != "" {
			want[t] = true
		}
	}
	return func(t string) bool { return len(want) == 0 || want[t] }
}
