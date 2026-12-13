package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	nm "github.com/sendgong/sendgong-go"
)

// Synthetic workspace, keys and addresses only.

const (
	testKey = "sg_test_AbCdEf12_syntheticSecretValueForTestsOnly0000000000"
	liveKey = "sg_live_AbCdEf12_syntheticSecretValueForTestsOnly0000000000"
)

// fakeAPI is a scripted sendgong.
type fakeAPI struct {
	mu       sync.Mutex
	srv      *httptest.Server
	polls    []map[string]any // answers to successive token polls
	pollSeen int
	events   [][]nm.WebhookEvent // pages served to successive reads
	afters   []string
	sent     []map[string]any
	auth     []string
	revoked  int
	revoke   int              // status for DELETE /v1/cli/session
	logPages []map[string]any // request-log pages served to successive reads
	logReads []string         // their query strings
}

func newFakeAPI(t *testing.T) *fakeAPI {
	f := &fakeAPI{revoke: http.StatusNoContent}
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	mux.HandleFunc("POST /v1/cli/device-codes", func(w http.ResponseWriter, r *http.Request) {
		var b map[string]string
		_ = json.NewDecoder(r.Body).Decode(&b)
		if b["clientName"] != "afia-laptop" || r.Header.Get("Authorization") != "" {
			reply(w, 422, map[string]any{"status": 422, "detail": "bad start"})
			return
		}
		reply(w, 201, map[string]any{"deviceCode": "device-synthetic", "userCode": "BCDF-GHJK", "verificationUri": "https://portal.example.test/cli", "verificationUriComplete": "https://portal.example.test/cli?code=BCDF-GHJK", "expiresIn": 600, "interval": 5})
	})
	mux.HandleFunc("POST /v1/cli/device-codes/token", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		var b map[string]string
		_ = json.NewDecoder(r.Body).Decode(&b)
		if b["deviceCode"] != "device-synthetic" || f.pollSeen >= len(f.polls) {
			reply(w, 401, map[string]any{"status": 401, "code": "device_code_refused", "detail": "the device code is not valid"})
			return
		}
		ans := f.polls[f.pollSeen]
		f.pollSeen++
		if s, ok := ans["httpStatus"].(int); ok {
			reply(w, s, ans)
			return
		}
		reply(w, 200, ans)
	})
	mux.HandleFunc("GET /v1/webhook-events", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.auth = append(f.auth, r.Header.Get("Authorization"))
		f.afters = append(f.afters, r.URL.Query().Get("after"))
		page := []nm.WebhookEvent{}
		if len(f.events) > 0 {
			page, f.events = f.events[0], f.events[1:]
		}
		reply(w, 200, map[string]any{"items": page})
	})
	mux.HandleFunc("GET /v1/request-logs", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.logReads = append(f.logReads, r.URL.RawQuery)
		page := map[string]any{"items": []any{}, "nextAfter": r.URL.Query().Get("after")}
		if len(f.logPages) > 0 {
			page, f.logPages = f.logPages[0], f.logPages[1:]
		}
		reply(w, 200, page)
	})
	mux.HandleFunc("GET /v1/account", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"name": "Afia Prints (synthetic)", "status": "active", "tenantId": "0192f6c1-0000-7000-8000-000000000001", "currency": "GHS", "senderIds": []string{"AfiaPrints"}, "channels": []any{}})
	})
	mux.HandleFunc("POST /v1/outbound-messages", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		f.sent = append(f.sent, b)
		reply(w, 202, map[string]any{"messageId": "0192f6c1-0000-7000-8000-0000000000aa", "clientRef": b["clientRef"], "status": "queued", "deduplicated": false})
	})
	mux.HandleFunc("DELETE /v1/cli/session", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.revoked++
		if f.revoke != 204 {
			reply(w, f.revoke, map[string]any{"status": f.revoke, "detail": "nope"})
			return
		}
		w.WriteHeader(204)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

type harness struct {
	d       Deps
	out     *bytes.Buffer
	errOut  *bytes.Buffer
	env     map[string]string
	opened  []string
	sleeps  []time.Duration
	cfgPath string
}

func newHarness(t *testing.T, api string) *harness {
	h := &harness{out: &bytes.Buffer{}, errOut: &bytes.Buffer{}, cfgPath: filepath.Join(t.TempDir(), "sendgong", "config.json")}
	h.env = map[string]string{"SENDGONG_CONFIG": h.cfgPath, "SENDGONG_API_URL": api}
	h.d = Deps{
		Stdout: h.out, Stderr: h.errOut, Getenv: func(k string) string { return h.env[k] },
		HTTP: &http.Client{Timeout: 5 * time.Second}, Now: time.Now,
		Sleep:         func(_ context.Context, d time.Duration) error { h.sleeps = append(h.sleeps, d); return nil },
		OpenBrowser:   func(u string) error { h.opened = append(h.opened, u); return nil },
		Hostname:      func() (string, error) { return "afia-laptop", nil },
		UserConfigDir: func() (string, error) { return "", os.ErrNotExist }, Version: "test",
	}
	return h
}

func (h *harness) run(args ...string) int { return Run(context.Background(), args, h.d) }

func (h *harness) signIn(t *testing.T, key string) {
	t.Helper()
	if err := saveConfig(h.cfgPath, Config{APIKey: key, Env: "test", Workspace: "Afia Prints (synthetic)", PortalURL: "https://portal.example.test"}); err != nil {
		t.Fatal(err)
	}
}

func TestLoginPollsUntilApprovedAndStoresTheKeyOwnerOnly(t *testing.T) {
	f := newFakeAPI(t)
	exp := time.Now().Add(30 * 24 * time.Hour).UTC().Truncate(time.Second)
	f.polls = []map[string]any{
		{"status": "pending", "interval": 5},
		{"status": "slow_down", "interval": 10},
		{"httpStatus": 503, "status": 503, "detail": "busy"},
		{"status": "approved", "interval": 5, "key": testKey, "env": "test", "workspaceName": "Afia Prints (synthetic)", "expiresAt": exp},
	}
	h := newHarness(t, f.srv.URL)
	if code := h.run("login"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	if len(h.opened) != 1 || h.opened[0] != "https://portal.example.test/cli?code=BCDF-GHJK" || !strings.Contains(h.out.String(), "BCDF-GHJK") {
		t.Fatalf("shows and opens the approval page: %v %s", h.opened, h.out)
	}
	want := []time.Duration{5 * time.Second, 5 * time.Second, 10 * time.Second, 10 * time.Second}
	if len(h.sleeps) != len(want) {
		t.Fatalf("sleeps %v", h.sleeps)
	}
	for i := range want {
		if h.sleeps[i] != want[i] {
			t.Fatalf("slow_down raises the interval: %v", h.sleeps)
		}
	}
	if !strings.Contains(h.errOut.String(), "retrying") {
		t.Fatal("a 503 is retried, and said so")
	}
	cfg, err := loadConfig(h.cfgPath)
	if err != nil || cfg.APIKey != testKey || cfg.Env != "test" || cfg.PortalURL != "https://portal.example.test" || cfg.ExpiresAt == nil || !cfg.ExpiresAt.Equal(exp) {
		t.Fatalf("stored: %+v %v", cfg, err)
	}
	for _, p := range []string{h.cfgPath, filepath.Dir(h.cfgPath)} {
		info, err := os.Stat(p)
		if err != nil || info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("%s is owner-only: %v %v", p, info.Mode(), err)
		}
	}
	if strings.Contains(h.out.String(), testKey) {
		t.Fatal("the key is never printed")
	}
}

func TestLoginEndsOnDenialExpiryOrRefusal(t *testing.T) {
	for name, polls := range map[string][]map[string]any{
		"denied":  {{"status": "denied", "interval": 5}},
		"expired": {{"status": "expired", "interval": 5}},
		"refused": {},
		"no key":  {{"status": "approved", "interval": 5}},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFakeAPI(t)
			f.polls = polls
			h := newHarness(t, f.srv.URL)
			if code := h.run("login", "--no-browser"); code != 1 || len(h.opened) != 0 {
				t.Fatalf("exit %d, opened %v: %s", code, h.opened, h.errOut)
			}
			if _, err := os.Stat(h.cfgPath); err == nil {
				t.Fatal("nothing is stored")
			}
		})
	}
}

func TestAPIAddressMustBeHTTPSOrThisMachine(t *testing.T) {
	h := newHarness(t, "http://api.example.test")
	if code := h.run("login"); code != 2 || !strings.Contains(h.errOut.String(), "https") {
		t.Fatalf("plain http to another host: %d %s", code, h.errOut)
	}
}

func TestListenForwardsSignedEventsFromNow(t *testing.T) {
	f := newFakeAPI(t)
	payload := json.RawMessage(`{"id":"0192f6c1-0000-7000-8000-0000000000e1","type":"message.delivered","version":2,"occurredAt":"2026-12-12T09:00:00Z","data":{"status":"delivered","phone":"+233200000000"}}`)
	other := json.RawMessage(`{"id":"0192f6c1-0000-7000-8000-0000000000e2","type":"channel.bound","version":2,"occurredAt":"2026-12-12T09:00:01Z","data":{}}`)
	f.events = [][]nm.WebhookEvent{{
		{ID: "0192f6c1-0000-7000-8000-0000000000e1", Type: "message.delivered", OccurredAt: "2026-12-12T09:00:00Z", Payload: payload},
		{ID: "0192f6c1-0000-7000-8000-0000000000e2", Type: "channel.bound", OccurredAt: "2026-12-12T09:00:01Z", Payload: other},
	}}
	var (
		mu       sync.Mutex
		verified []*nm.VerifiedWebhook
	)
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		v, err := nm.VerifyWebhook(body, r.Header, "whsec_cli_synthetic")
		if err != nil {
			t.Errorf("the forward verifies with the SDK: %v", err)
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		verified = append(verified, v)
		mu.Unlock()
		w.WriteHeader(200)
	}))
	defer receiver.Close()

	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	ctx, cancel := context.WithCancel(context.Background())
	start := time.Now()
	h.d.Sleep = func(context.Context, time.Duration) error { cancel(); return context.Canceled }
	code := Run(ctx, []string{"listen", "--forward-to", strings.TrimPrefix(receiver.URL, "http://") + "/hooks", "--secret", "whsec_cli_synthetic", "--events", "message.delivered"}, h.d)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	if len(verified) != 1 || verified[0].Event.ID != "0192f6c1-0000-7000-8000-0000000000e1" || !verified[0].IDSigned {
		t.Fatalf("only message.delivered was forwarded, signed: %+v", verified)
	}
	if !strings.Contains(h.out.String(), "-> 200") || !strings.Contains(h.out.String(), "whsec_cli_synthetic") {
		t.Fatalf("output: %s", h.out)
	}
	// The cursor starts at the moment listen started: nothing older replays.
	if len(f.afters) != 1 || f.afters[0] < eventIDAt(start.Add(-time.Second)) || f.afters[0] > eventIDAt(time.Now()) || f.auth[0] != "Bearer "+testKey {
		t.Fatalf("cursor %v, auth %v", f.afters, f.auth)
	}
}

func TestLogsTailFollowsFromNowWithFilters(t *testing.T) {
	f := newFakeAPI(t)
	f.logPages = []map[string]any{
		{"items": []map[string]any{
			{"id": "0192f6c1-0000-7000-8000-0000000000c1", "at": "2026-12-12T09:00:00.120Z", "method": "POST", "route": "/v1/outbound-messages", "operation": "send-outbound-message", "status": 422, "latencyMs": 12.4, "keyId": "k1", "keyName": "Checkout", "errorCode": "sender_id_not_allowed", "idempotencyKey": "order-1042"},
		}, "nextAfter": "0192f6c1-0000-7000-8000-0000000000c1"},
		{"items": []any{}, "nextAfter": "0192f6c1-0000-7000-8000-0000000000c1"},
	}
	h := newHarness(t, f.srv.URL)
	h.signIn(t, liveKey) // reading the log is not test-only
	ctx, cancel := context.WithCancel(context.Background())
	start, sleeps := time.Now(), 0
	h.d.Sleep = func(context.Context, time.Duration) error {
		if sleeps++; sleeps == 2 {
			cancel()
			return context.Canceled
		}
		return nil
	}
	if code := Run(ctx, []string{"logs", "tail", "--status", "errors", "--key", "k1"}, h.d); code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	if !strings.Contains(h.out.String(), "09:00:00.120  422  POST   /v1/outbound-messages") || !strings.Contains(h.out.String(), "key=Checkout code=sender_id_not_allowed idempotency=order-1042") {
		t.Fatalf("output: %s", h.out)
	}
	if len(f.logReads) != 2 {
		t.Fatalf("reads: %v", f.logReads)
	}
	first, _ := url.ParseQuery(f.logReads[0])
	second, _ := url.ParseQuery(f.logReads[1])
	if first.Get("status") != "errors" || first.Get("keyId") != "k1" || first.Get("after") < eventIDAt(start.Add(-time.Second)) || first.Get("after") > eventIDAt(time.Now()) {
		t.Fatalf("the tail starts now, filtered: %v", first)
	}
	if second.Get("after") != "0192f6c1-0000-7000-8000-0000000000c1" {
		t.Fatalf("the tail moves its cursor: %v", second)
	}
	for _, bad := range [][]string{{"logs"}, {"logs", "head"}, {"logs", "tail", "--status", "teapots"}, {"logs", "tail", "extra"}} {
		if code := h.run(bad...); code != 2 {
			t.Fatalf("%v: exit %d", bad, code)
		}
	}
}

func TestTestOnlyCommandsRefuseALiveKey(t *testing.T) {
	f := newFakeAPI(t)
	for _, args := range [][]string{{"listen", "--forward-to", "localhost:3000/hooks"}, {"trigger", "delivered"}} {
		h := newHarness(t, f.srv.URL)
		h.signIn(t, liveKey)
		if code := h.run(args...); code != 1 || !strings.Contains(h.errOut.String(), "test mode only") {
			t.Fatalf("%v: %d %s", args, code, h.errOut)
		}
	}
	if len(f.sent) != 0 || len(f.afters) != 0 {
		t.Fatal("nothing reached the API")
	}
}

func TestTriggerSendsToTheSyntheticAddressOfTheOutcome(t *testing.T) {
	f := newFakeAPI(t)
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("trigger", "message.failed"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	if code := h.run("trigger", "fallback", "--sender", "Other"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	if len(f.sent) != 2 {
		t.Fatalf("sent %d", len(f.sent))
	}
	first, second := f.sent[0], f.sent[1]
	rec := first["recipient"].(map[string]any)
	sms := first["content"].(map[string]any)["sms"].(map[string]any)
	if rec["phone"] != "+233200000001" || sms["senderId"] != "AfiaPrints" || first["category"] != "utility" {
		t.Fatalf("failed outcome: %v", first)
	}
	chs := second["channels"].([]any)
	if second["recipient"].(map[string]any)["phone"] != "+233200000006" || len(chs) != 2 || chs[0] != "whatsapp" || second["content"].(map[string]any)["sms"].(map[string]any)["senderId"] != "Other" {
		t.Fatalf("fallback outcome: %v", second)
	}
	if code := h.run("trigger", "exploded"); code != 2 {
		t.Fatalf("unknown outcome: %d", code)
	}
}

func TestSendNeedsRecipientAndText(t *testing.T) {
	f := newFakeAPI(t)
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("send", "--to", "+233200000000"); code != 2 {
		t.Fatalf("missing text: %d", code)
	}
	if code := h.run("send", "--to", "+233200000000", "--text", "Hello", "--client-ref", "order-1"); code != 0 {
		t.Fatalf("send: %d %s", code, h.errOut)
	}
	if len(f.sent) != 1 || f.sent[0]["clientRef"] != "order-1" || !strings.Contains(h.out.String(), "queued") {
		t.Fatalf("sent %v: %s", f.sent, h.out)
	}
}

func TestLogoutRevokesThenForgets(t *testing.T) {
	f := newFakeAPI(t)
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	f.revoke = 500
	if code := h.run("logout"); code != 1 {
		t.Fatalf("a failed revoke: %d", code)
	}
	if _, err := os.Stat(h.cfgPath); err != nil {
		t.Fatal("a key that could not be revoked stays stored, so the person can retry")
	}
	f.revoke = 401 // already expired or revoked
	if code := h.run("logout"); code != 0 {
		t.Fatalf("logout: %d %s", code, h.errOut)
	}
	if _, err := os.Stat(h.cfgPath); err == nil {
		t.Fatal("forgotten")
	}
	if code := h.run("whoami"); code != 1 || !strings.Contains(h.errOut.String(), "not signed in") {
		t.Fatalf("whoami after logout: %d %s", code, h.errOut)
	}
}

func TestWhoamiAndKeys(t *testing.T) {
	f := newFakeAPI(t)
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("whoami"); code != 0 || !strings.Contains(h.out.String(), "Afia Prints (synthetic)") || !strings.Contains(h.out.String(), "test") {
		t.Fatalf("whoami: %d %s %s", code, h.out, h.errOut)
	}
	h.out.Reset()
	if code := h.run("keys"); code != 0 || !strings.Contains(h.out.String(), "sg_test_AbCdEf12…") || strings.Contains(h.out.String(), "syntheticSecret") || !strings.Contains(h.out.String(), "https://portal.example.test/keys") {
		t.Fatalf("keys shows the prefix only: %s", h.out)
	}
}

func TestEventIDAtOrdersByTime(t *testing.T) {
	t0 := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	a, b := eventIDAt(t0), eventIDAt(t0.Add(time.Millisecond))
	if len(a) != 36 || a[14] != '7' || !(a < b) {
		t.Fatalf("%s %s", a, b)
	}
	if got := eventIDAt(time.UnixMilli(0x0192f6c1abcd)); got != "0192f6c1-abcd-7000-8000-000000000000" {
		t.Fatalf("the timestamp is the leading 48 bits: %s", got)
	}
}

func TestForwardURL(t *testing.T) {
	for in, want := range map[string]string{
		"localhost:3000/webhooks":      "http://localhost:3000/webhooks",
		"https://hooks.example.test/x": "https://hooks.example.test/x",
		" http://127.0.0.1:8080/hook ": "http://127.0.0.1:8080/hook",
	} {
		if got, err := forwardURL(in); err != nil || got != want {
			t.Fatalf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "ftp://example.test/x", "http://"} {
		if _, err := forwardURL(in); err == nil {
			t.Fatalf("%q accepted", in)
		}
	}
}

func TestUnknownCommandAndHelp(t *testing.T) {
	h := newHarness(t, "https://api.example.test")
	if h.run("frobnicate") != 2 || h.run("help") != 0 || !strings.Contains(h.out.String(), "listen") {
		t.Fatal("usage")
	}
	if h.run("login", "-h") != 0 {
		t.Fatal("-h is not an error")
	}
	if h.run("login", "--bogus") != 2 {
		t.Fatal("an unknown flag is a usage error")
	}
}
