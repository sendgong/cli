package cli

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Synthetic workspace, lists and addresses only.

// broadcastAPI is a scripted Sendgong for balance and broadcasts.
type broadcastAPI struct {
	mu        sync.Mutex
	srv       *httptest.Server
	balances  int // status for GET /v1/account/balances
	previewSt int // status for POST /v1/broadcasts/preview
	lists     []map[string]any
	previews  []map[string]any
	starts    []map[string]any
	problems  []map[string]any
}

const broadcastID = "0192f6c1-0000-7000-8000-000000000b01"

func newBroadcastAPI(t *testing.T) *broadcastAPI {
	f := &broadcastAPI{balances: 200, previewSt: 200}
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, status int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(v)
	}
	decode := func(r *http.Request) map[string]any {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		return b
	}
	view := map[string]any{"id": broadcastID, "clientRef": "sunday-reminder-synthetic", "status": "queued", "category": "marketing", "channels": []string{"sms"}, "planned": 2, "processed": 0, "accepted": 0, "skipped": 0, "refused": 0, "schedule": "now", "source": "list", "createdAt": "2026-12-16T09:00:00Z", "startedAt": "2026-12-16T09:00:00Z", "updatedAt": "2026-12-16T09:00:00Z"}
	mux.HandleFunc("GET /v1/account", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"name": "Afia Prints (synthetic)", "status": "active", "tenantId": "0192f6c1-0000-7000-8000-000000000001", "currency": "GHS", "senderIds": []string{"AfiaPrints"}, "channels": []any{}})
	})
	mux.HandleFunc("GET /v1/account/balances", func(w http.ResponseWriter, r *http.Request) {
		if f.balances != 200 {
			reply(w, f.balances, map[string]any{"status": f.balances, "code": "conflict", "detail": "legacy billing"})
			return
		}
		reply(w, 200, map[string]any{"items": []map[string]any{
			{"channel": "sms", "currency": "GHS", "availableMinorDecimal": "1234.5", "postedMinorDecimal": "1300", "heldMinorDecimal": "65.5", "frozenMinorDecimal": "0", "debtMinorDecimal": "0", "blocked": false, "usage": []map[string]any{{"remainingDecimal": "120", "availableDecimal": "120", "heldDecimal": "0", "frozenDecimal": "0", "noExpiry": true, "scope": map[string]any{}}}},
			{"channel": "whatsapp", "currency": "GHS", "availableMinorDecimal": "500", "postedMinorDecimal": "500", "heldMinorDecimal": "0", "frozenMinorDecimal": "0", "debtMinorDecimal": "20", "blocked": true, "usage": []any{}},
		}})
	})
	mux.HandleFunc("POST /v1/recipient-lists", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		b := decode(r)
		f.lists = append(f.lists, b)
		reply(w, 201, map[string]any{"id": "0192f6c1-0000-7000-8000-0000000001a1", "total": len(b["rows"].([]any)), "columns": []string{"first_name"}, "region": b["region"], "expiresAt": "2026-12-17T09:00:00Z", "createdAt": "2026-12-16T09:00:00Z"})
	})
	mux.HandleFunc("POST /v1/broadcasts/preview", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		f.previews = append(f.previews, decode(r))
		if f.previewSt != 200 {
			reply(w, f.previewSt, map[string]any{"status": f.previewSt, "code": "forbidden", "detail": "this key lacks contacts:read"})
			return
		}
		reply(w, 200, map[string]any{"recipients": 2, "sendable": 2, "blocked": 0, "skipped": 0, "quiet": 0, "unknownZone": 0, "issues": map[string]int{}, "missingValues": map[string]int{}, "columns": []string{"first_name"}, "problems": f.problems,
			"quotes": []map[string]any{{"channel": "sms", "currency": "GHS", "amountMinor": 70, "simulated": true}}})
	})
	mux.HandleFunc("POST /v1/broadcasts", func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		defer f.mu.Unlock()
		b := decode(r)
		f.starts = append(f.starts, b)
		v := map[string]any{}
		for k, x := range view {
			v[k] = x
		}
		v["clientRef"] = b["clientRef"]
		reply(w, 202, v)
	})
	mux.HandleFunc("GET /v1/broadcasts", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, map[string]any{"items": []any{view}})
	})
	mux.HandleFunc("GET /v1/broadcasts/{id}", func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("id") != broadcastID {
			reply(w, 404, map[string]any{"status": 404, "code": "not_found", "detail": "broadcast not found"})
			return
		}
		reply(w, 200, view)
	})
	f.srv = httptest.NewServer(mux)
	t.Cleanup(f.srv.Close)
	return f
}

func TestBalanceShowsEachChannelExactlyAndTheTotal(t *testing.T) {
	f := newBroadcastAPI(t)
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("balance"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	out := h.out.String()
	for _, want := range []string{"sms", "GHS 12.345", "GHS 0.655", "120", "whatsapp", "GHS 5.00", "GHS 0.20", "blocked", "Total available: GHS 17.345 (test mode)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("balance shows %q:\n%s", want, out)
		}
	}
}

func TestBalanceJSONIsTheAPIAnswer(t *testing.T) {
	f := newBroadcastAPI(t)
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("balance", "--json"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	var got map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &got); err != nil || got["mode"] != "test" {
		t.Fatalf("json: %v %v\n%s", got, err, h.out)
	}
	items, _ := got["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["availableMinorDecimal"] != "1234.5" {
		t.Fatalf("items: %v", items)
	}
}

func TestBalanceExplainsSharedBilling(t *testing.T) {
	f := newBroadcastAPI(t)
	f.balances = http.StatusConflict
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("balance"); code != 1 || !strings.Contains(h.errOut.String(), "shared billing") {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
}

func TestBalanceNeedsSignIn(t *testing.T) {
	h := newHarness(t, "http://127.0.0.1:1")
	if code := h.run("balance"); code != 1 || !strings.Contains(h.errOut.String(), "not signed in") {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
}

func TestMinorText(t *testing.T) {
	for in, want := range map[string]string{"0": "GHS 0.00", "1": "GHS 0.01", "1234.5": "GHS 12.345", "-20": "GHS -0.20", "100000": "GHS 1000.00", "x": "x"} {
		if got := minorText(in, "GHS"); got != want {
			t.Fatalf("minorText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseRecipients(t *testing.T) {
	rows, err := parseRecipients(strings.NewReader("\ufeffPhone, First_Name ,seat\n+233200000005,Ama,B12\n0200000008,,C03\n"))
	if err != nil || len(rows) != 2 {
		t.Fatalf("rows %v %v", rows, err)
	}
	if *rows[0].Phone != "+233200000005" || (*rows[0].Vars)["first_name"] != "Ama" || (*rows[0].Vars)["seat"] != "B12" {
		t.Fatalf("row 1: %+v %v", rows[0], *rows[0].Vars)
	}
	if _, ok := (*rows[1].Vars)["first_name"]; ok {
		t.Fatal("an empty cell is no value, so the fallback or skip-missing applies")
	}
	for name, in := range map[string]string{
		"no header":      "",
		"no address col": "first_name\nAma\n",
		"no rows":        "phone\n",
		"ragged":         "phone,name\n+233200000005\n",
	} {
		if _, err := parseRecipients(strings.NewReader(in)); err == nil {
			t.Fatalf("%s: refused", name)
		}
	}
}

func writeList(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "members.csv")
	if err := os.WriteFile(p, []byte("phone,first_name\n+233200000005,Ama\n+233200000008,Kofi\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBroadcastSendUploadsPreviewsAndStartsInTestMode(t *testing.T) {
	f := newBroadcastAPI(t)
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("broadcasts", "send", "--list", writeList(t), "--text", "Hi {{first_name|there}}, see you Sunday.", "--client-ref", "sunday-reminder-synthetic"); code != 0 {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	if len(f.lists) != 1 || f.lists[0]["region"] != "GH" || len(f.lists[0]["rows"].([]any)) != 2 {
		t.Fatalf("uploads the list: %v", f.lists)
	}
	if len(f.previews) != 1 || len(f.starts) != 1 {
		t.Fatalf("previews then starts: %d %d", len(f.previews), len(f.starts))
	}
	st := f.starts[0]
	sms := st["content"].(map[string]any)["sms"].(map[string]any)
	if st["clientRef"] != "sunday-reminder-synthetic" || st["category"] != "marketing" || st["source"].(map[string]any)["list"] != "0192f6c1-0000-7000-8000-0000000001a1" || sms["senderId"] != "AfiaPrints" {
		t.Fatalf("start body: %v", st)
	}
	out := h.out.String()
	if !strings.Contains(out, "2 recipients, 2 sendable") || !strings.Contains(out, "simulated") || !strings.Contains(out, "Broadcast "+broadcastID+" queued") {
		t.Fatalf("output:\n%s", out)
	}
}

func TestBroadcastSendLiveNeedsYes(t *testing.T) {
	f := newBroadcastAPI(t)
	h := newHarness(t, f.srv.URL)
	h.signIn(t, liveKey)
	if code := h.run("broadcasts", "send", "--tag", "members", "--text", "Hi {{first_name|there}}"); code != 1 || !strings.Contains(h.errOut.String(), "--yes") {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	if len(f.previews) != 1 || len(f.starts) != 0 {
		t.Fatalf("a live broadcast without --yes previews and stops: %d %d", len(f.previews), len(f.starts))
	}
	if aud := f.previews[0]["source"].(map[string]any)["audience"].(map[string]any); aud["tag"] != "members" {
		t.Fatalf("audience: %v", aud)
	}
	h2 := newHarness(t, f.srv.URL)
	h2.signIn(t, liveKey)
	if code := h2.run("broadcasts", "send", "--tag", "members", "--text", "Hi", "--yes"); code != 0 || len(f.starts) != 1 {
		t.Fatalf("with --yes it starts: %d %s", code, h2.errOut)
	}
	if ref, _ := f.starts[0]["clientRef"].(string); !strings.HasPrefix(ref, "cli-broadcast-") {
		t.Fatalf("a fresh clientRef when none is given: %q", ref)
	}
}

func TestBroadcastSendStopsOnProblemsAndDryRun(t *testing.T) {
	f := newBroadcastAPI(t)
	f.problems = []map[string]any{{"code": "missing_values", "detail": "12 rows have no seat"}}
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("broadcasts", "send", "--list", writeList(t), "--text", "Seat {{seat}}"); code != 1 || !strings.Contains(h.errOut.String(), "missing_values: 12 rows have no seat") {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
	f.problems = nil
	h2 := newHarness(t, f.srv.URL)
	h2.signIn(t, testKey)
	if code := h2.run("broadcasts", "send", "--list", writeList(t), "--text", "Hi", "--dry-run", "--json"); code != 0 {
		t.Fatalf("dry run exit %d: %s", code, h2.errOut)
	}
	var got map[string]any
	if err := json.Unmarshal(h2.out.Bytes(), &got); err != nil || got["preview"] == nil || got["broadcast"] != nil {
		t.Fatalf("dry-run json: %v %s", err, h2.out)
	}
	if len(f.starts) != 0 {
		t.Fatal("neither starts a broadcast")
	}
}

func TestBroadcastSendToContactsWithAnOldKeySaysToSignInAgain(t *testing.T) {
	f := newBroadcastAPI(t)
	f.previewSt = http.StatusForbidden
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("broadcasts", "send", "--segment", "0192f6c1-0000-7000-8000-0000000005e1", "--text", "Hi"); code != 1 || !strings.Contains(h.errOut.String(), "sendgong login again") {
		t.Fatalf("exit %d: %s", code, h.errOut)
	}
}

func TestBroadcastUsageErrors(t *testing.T) {
	h := newHarness(t, "http://127.0.0.1:1")
	h.signIn(t, testKey)
	for name, args := range map[string][]string{
		"no subcommand":  {"broadcasts"},
		"unknown":        {"broadcasts", "frob"},
		"no text":        {"broadcasts", "send", "--tag", "members"},
		"no source":      {"broadcasts", "send", "--text", "Hi"},
		"two sources":    {"broadcasts", "send", "--text", "Hi", "--tag", "a", "--segment", "b"},
		"bad category":   {"broadcasts", "send", "--text", "Hi", "--tag", "a", "--category", "authentication"},
		"bad time":       {"broadcasts", "send", "--text", "Hi", "--tag", "a", "--at", "tomorrow"},
		"get without id": {"broadcasts", "get"},
		"get bad id":     {"broadcasts", "get", "../account"},
	} {
		if code := h.run(args...); code != 2 {
			t.Fatalf("%s: exit %d: %s", name, code, h.errOut)
		}
	}
}

func TestBroadcastListAndGet(t *testing.T) {
	f := newBroadcastAPI(t)
	h := newHarness(t, f.srv.URL)
	h.signIn(t, testKey)
	if code := h.run("broadcasts", "list"); code != 0 || !strings.Contains(h.out.String(), broadcastID) || !strings.Contains(h.out.String(), "0/2") {
		t.Fatalf("list %d: %s %s", code, h.out, h.errOut)
	}
	h.out.Reset()
	if code := h.run("broadcasts", "get", broadcastID); code != 0 || !strings.Contains(h.out.String(), "Status:     queued") {
		t.Fatalf("get %d: %s %s", code, h.out, h.errOut)
	}
	h.out.Reset()
	if code := h.run("broadcasts", "get", broadcastID, "--json"); code != 0 {
		t.Fatalf("get json %d: %s", code, h.errOut)
	}
	var v map[string]any
	if err := json.Unmarshal(h.out.Bytes(), &v); err != nil || v["id"] != broadcastID {
		t.Fatalf("get json: %v %s", err, h.out)
	}
	if code := h.run("broadcasts", "get", "0192f6c1-0000-7000-8000-000000000b99"); code != 1 {
		t.Fatalf("unknown id is the API's 404: %d", code)
	}
}
