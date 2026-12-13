package cli

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// The MCP server's safety policy, kept apart from the protocol so each rule
// is a plain function with plain tests.
//
//   - A test key may do everything the key's scopes allow: nothing it sends is
//     real.
//   - A live key is read-only unless the person started the server with
//     --live. Then every send must carry the confirmation a quote of that
//     exact request returned, and a quote confirms only a request whose every
//     channel it priced: an agent cannot spend money without having shown the
//     price, nor reuse a price for another message.
//   - The confirmation binds the clientRef, so one confirmation can only ever
//     become one message: retries repeat the clientRef and the API answers
//     with the original. A spent confirmation is never handed back, so
//     sends never exceed --max-live-sends, whatever failed in between.
//   - When the agent app supports elicitation, a first live send also asks the
//     person directly, outside the model, and goes out only on their explicit
//     yes; --require-approval refuses live sends where the app cannot ask.
//   - A live cancel reaches only messages this session sent.
//   - A key whose mode cannot be read is treated as live.

// confirmationTTL is how long a quote's confirmation stays valid.
const confirmationTTL = 10 * time.Minute

// mcpMode is what the server lets an agent do.
type mcpMode struct {
	Live     bool // the key sends real messages
	ReadOnly bool // no sends or cancels at all
	// ConfirmSends: a send needs a matching quote confirmation.
	ConfirmSends bool
	MaxSends     int  // live sends per session; meaningful when Live
	MustApprove  bool // refuse live sends when the agent app cannot ask the person
}

// decideMode reads the key's mode and the flags into what the server allows.
// keyEnv is "test", "live" or "" (unknown: treated as live).
func decideMode(keyEnv string, liveFlag, readOnlyFlag, requireApproval bool, maxLiveSends int) (mcpMode, error) {
	if maxLiveSends < 0 {
		return mcpMode{}, usageError{"--max-live-sends cannot be negative"}
	}
	live := keyEnv != "test"
	if !live && liveFlag {
		return mcpMode{}, usageError{"--live needs a live key; this one is a test key"}
	}
	return mcpMode{
		Live:         live,
		ReadOnly:     readOnlyFlag || (live && !liveFlag),
		ConfirmSends: live,
		MaxSends:     maxLiveSends,
		MustApprove:  requireApproval,
	}, nil
}

// sendIntent is everything a confirmation binds: the clientRef, who, what,
// how, on which channels and from which sender (defaults resolved).
type sendIntent struct {
	ClientRef    string            `json:"cr"`
	RecipientRef string            `json:"r"`
	Phone        string            `json:"p,omitempty"`
	Email        string            `json:"e,omitempty"`
	Channels     []string          `json:"c"`
	Text         string            `json:"t"`
	Subject      string            `json:"s,omitempty"`
	Category     string            `json:"k"`
	SenderID     string            `json:"i,omitempty"`
	EmailFrom    string            `json:"f,omitempty"`
	Template     *whatsAppTemplate `json:"w,omitempty"`
}

func (s sendIntent) digest() []byte {
	b, _ := json.Marshal(s) // strings, a string slice and a string map always marshal (maps in key order)
	sum := sha256.Sum256(b)
	return sum[:]
}

// confirmer issues and checks quote confirmations with a key that lives and
// dies with one server process: a confirmation is worthless anywhere else.
// It counts live sends and remembers the messages this session sent.
type confirmer struct {
	key []byte
	now func() time.Time

	mu      sync.Mutex
	spent   map[string]bool
	refused map[string]bool // confirmations the person did not approve
	sends   int
	sent    map[string]bool // message ids this session sent
}

func newConfirmer(key []byte, now func() time.Time) *confirmer {
	return &confirmer{key: key, now: now, spent: map[string]bool{}, refused: map[string]bool{}, sent: map[string]bool{}}
}

// A confirmation is expiry (8 bytes), the quoted price (8 bytes of minor
// units and a 3-letter currency), a random nonce (8 bytes: every quote is a
// confirmation of its own) and a MAC over them and the request. The price
// the person is shown is the price that was signed, never a lookup that
// could miss.
const (
	tokenHead = 8 + 8 + 3 + 8
	tokenLen  = tokenHead + 16
)

// issue returns a confirmation for intent at cost, valid for confirmationTTL.
func (c *confirmer) issue(in sendIntent, cost money) (token string, expires time.Time) {
	expires = c.now().Add(confirmationTTL).Truncate(time.Second)
	head := make([]byte, tokenHead)
	binary.BigEndian.PutUint64(head[:8], uint64(expires.Unix()))
	binary.BigEndian.PutUint64(head[8:16], uint64(cost.Minor))
	copy(head[16:19], fmt.Sprintf("%-3.3s", cost.Currency))
	_, _ = rand.Read(head[19:]) // crypto/rand never fails on supported platforms
	return base64.RawURLEncoding.EncodeToString(append(head, c.mac(head, in)...)), expires
}

// quoted is the price a well-formed confirmation was issued at; ok is false
// for anything else. It does not check the MAC: spend and ready do.
func quoted(token string) (cost money, ok bool) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != tokenLen {
		return money{}, false
	}
	return moneyOf(int64(binary.BigEndian.Uint64(raw[8:16])), strings.TrimSpace(string(raw[16:19]))), true
}

func tokenExpiry(raw []byte) int64 { return int64(binary.BigEndian.Uint64(raw[:8])) }

// refuse records that the person did not approve the send token confirms:
// asking again needs a new quote.
func (c *confirmer) refuse(token string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.refused[token] = true
}

func (c *confirmer) mac(head []byte, in sendIntent) []byte {
	m := hmac.New(sha256.New, c.key)
	m.Write(head)
	m.Write(in.digest())
	return m.Sum(nil)[:16]
}

var (
	errNoConfirmation      = errors.New("a live send needs the confirmation returned by quote_message for this exact request (clientRef included): quote it, show the person the recipient and the cost, then send with that confirmation")
	errBadConfirmation     = errors.New("the confirmation does not match this request: clientRef, recipient, address, channels, text, subject, category and sender must be exactly as quoted. Quote the request again")
	errExpiredConfirmation = errors.New("the confirmation expired before it was used, so nothing was sent with it: quote the request again")
	errRefusedConfirmation = errors.New("the person did not approve this request: nothing was sent. Do not ask again unless they want it sent")
)

// spend checks token against intent. A confirmation already spent in this
// session is a retry and always passes, even after it expires: it binds the
// clientRef, so the API answers a retry with the original message. A first
// spend must be in time and within budget; it is never handed back.
func (c *confirmer) spend(token string, in sendIntent, budget int) error {
	return c.check(token, in, budget, true, false)
}

// spendReady spends a confirmation ready passed: the time the person took to
// approve it does not expire it. The budget is checked again.
func (c *confirmer) spendReady(token string, in sendIntent, budget int) error {
	return c.check(token, in, budget, true, true)
}

// ready runs spend's checks without spending: retry reports a confirmation
// already spent (a retry of a send that went ahead). The person is asked
// between ready and spend; spend checks again.
func (c *confirmer) ready(token string, in sendIntent, budget int) (retry bool, err error) {
	return c.readyLate(token, in, budget, false)
}

// readyLate is ready that, when late, does not hold an expired confirmation
// against a send the person approved while it was valid.
func (c *confirmer) readyLate(token string, in sendIntent, budget int, late bool) (retry bool, err error) {
	if err := c.check(token, in, budget, false, late); err != nil {
		return false, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.spent[token], nil
}

func (c *confirmer) check(token string, in sendIntent, budget int, record, late bool) error {
	if token == "" {
		return errNoConfirmation
	}
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != tokenLen || !hmac.Equal(raw[tokenHead:], c.mac(raw[:tokenHead], in)) {
		return errBadConfirmation
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	switch {
	case c.spent[token]:
		return nil
	case c.refused[token]:
		return errRefusedConfirmation
	case !late && c.now().Unix() > tokenExpiry(raw):
		return errExpiredConfirmation
	case c.sends >= budget:
		return fmt.Errorf("this session has used its %d live sends (--max-live-sends), refused ones included: ask the person to restart the server to allow more", budget)
	}
	if record {
		c.spent[token] = true
		c.sends++
	}
	return nil
}

// sentMessage records a message this session sent (or was answered with).
func (c *confirmer) sentMessage(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.sent[id] = true
}

// sentHere reports whether this session sent the message.
func (c *confirmer) sentHere(id string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.sent[id]
}
