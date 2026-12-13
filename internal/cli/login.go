package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// sendgong login: the device flow of POST /v1/cli/device-codes. The person
// approves the code in the portal; the key arrives on the next poll and is
// stored for the other commands.

type deviceCode struct {
	DeviceCode              string `json:"deviceCode"`
	UserCode                string `json:"userCode"`
	VerificationURI         string `json:"verificationUri"`
	VerificationURIComplete string `json:"verificationUriComplete"`
	ExpiresIn               int    `json:"expiresIn"`
	Interval                int    `json:"interval"`
}

type deviceToken struct {
	Status        string     `json:"status"`
	Interval      int        `json:"interval"`
	Key           string     `json:"key"`
	Env           string     `json:"env"`
	WorkspaceName string     `json:"workspaceName"`
	ExpiresAt     *time.Time `json:"expiresAt"`
}

// problem is the API's error body.
type problem struct {
	Status int    `json:"status"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
	Title  string `json:"title"`
}

func (p problem) Error() string {
	msg := firstOf(p.Detail, p.Title, http.StatusText(p.Status))
	if p.Code != "" {
		return fmt.Sprintf("%s (%d %s)", msg, p.Status, p.Code)
	}
	return fmt.Sprintf("%s (%d)", msg, p.Status)
}

func login(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "login", "[--no-browser] [--api-url URL]")
	noBrowser := fs.Bool("no-browser", false, "print the link instead of opening a browser")
	name := fs.String("name", "", "what the approval page calls this terminal (default: the host name)")
	apiFlag := fs.String("api-url", "", "API address (default "+firstOf(d.Getenv("SENDGONG_API_URL"), "the hosted API")+")")
	if err := parse(fs, args); err != nil {
		return err
	}
	path, err := configPath(d)
	if err != nil {
		return err
	}
	cfg, err := loadConfig(path)
	if err != nil {
		return err
	}
	api, err := apiURL(*apiFlag, d, cfg)
	if err != nil {
		return err
	}
	host := strings.TrimSpace(*name)
	if host == "" {
		if h, err := d.Hostname(); err == nil {
			host = strings.TrimSpace(h)
		}
	}
	if host == "" {
		host = "Sendgong CLI"
	}
	if len([]rune(host)) > 64 {
		host = string([]rune(host)[:64])
	}

	var start deviceCode
	if err := postJSON(ctx, d, api+"/v1/cli/device-codes", map[string]string{"clientName": host}, &start); err != nil {
		return fmt.Errorf("start sign-in: %w", err)
	}
	fmt.Fprintf(d.Stdout, "To sign in, open this page and approve the request:\n\n  %s\n\nCheck that the page shows this code: %s\n\n", start.VerificationURIComplete, start.UserCode)
	if !*noBrowser {
		if err := d.OpenBrowser(start.VerificationURIComplete); err != nil {
			fmt.Fprintln(d.Stdout, "(Could not open a browser; open the link yourself.)")
		}
	}
	fmt.Fprintln(d.Stdout, "Waiting for approval…")

	deadline := d.Now().Add(time.Duration(start.ExpiresIn) * time.Second)
	interval := time.Duration(start.Interval) * time.Second
	for {
		if err := d.Sleep(ctx, interval); err != nil {
			return errors.New("sign-in cancelled")
		}
		if d.Now().After(deadline) {
			return errors.New("the code expired before it was approved; run sendgong login again")
		}
		var tok deviceToken
		err := postJSON(ctx, d, api+"/v1/cli/device-codes/token", map[string]string{"deviceCode": start.DeviceCode}, &tok)
		var p problem
		switch {
		case errors.As(err, &p) && p.Status < 500 && p.Status != http.StatusTooManyRequests:
			return fmt.Errorf("sign-in refused: %w", err)
		case err != nil:
			// A dropped connection or a server hiccup: keep polling until the codes expire.
			fmt.Fprintf(d.Stderr, "sendgong login: %s; retrying\n", err)
			continue
		}
		next, done, err := loginStep(tok)
		if err != nil {
			return err
		}
		if !done {
			if next > 0 {
				interval = next
			}
			continue
		}
		saved := Config{APIURL: storedAPI(api, d), APIKey: tok.Key, Env: tok.Env, Workspace: tok.WorkspaceName, PortalURL: strings.TrimSuffix(start.VerificationURI, "/cli"), ExpiresAt: tok.ExpiresAt}
		if err := saveConfig(path, saved); err != nil {
			return err
		}
		fmt.Fprintf(d.Stdout, "Signed in to %s (%s mode).", tok.WorkspaceName, tok.Env)
		if tok.ExpiresAt != nil {
			fmt.Fprintf(d.Stdout, " The key expires %s.", tok.ExpiresAt.Local().Format("2 Jan 2006"))
		}
		fmt.Fprintf(d.Stdout, "\nKey stored in %s.\n", path)
		return nil
	}
}

// loginStep reads one poll's answer: the next interval, whether a key
// came, or why the sign-in ended.
func loginStep(t deviceToken) (time.Duration, bool, error) {
	switch t.Status {
	case "pending":
		return time.Duration(t.Interval) * time.Second, false, nil
	case "slow_down":
		return time.Duration(t.Interval) * time.Second, false, nil
	case "approved":
		if !strings.HasPrefix(t.Key, "sg_") {
			return 0, false, errors.New("the API approved the sign-in but sent no key")
		}
		return 0, true, nil
	case "denied":
		return 0, false, errors.New("the sign-in was denied in the portal")
	case "expired":
		return 0, false, errors.New("the code expired before it was approved; run sendgong login again")
	default:
		return 0, false, fmt.Errorf("unexpected sign-in status %q", t.Status)
	}
}

// storedAPI keeps the address only when it is not the default, so a
// config follows the SDK's default if that ever moves.
func storedAPI(api string, d Deps) string {
	if d.Getenv("SENDGONG_API_URL") == api {
		return api
	}
	if strings.TrimRight(api, "/") == "https://api.sendgong.com" {
		return ""
	}
	return api
}

// postJSON posts without credentials (the device-flow routes are public)
// and decodes a 2xx answer, or returns the problem.
func postJSON(ctx context.Context, d Deps, url string, body, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "sendgong-cli/"+d.Version)
	res, err := d.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode/100 != 2 {
		p := problem{Status: res.StatusCode}
		_ = json.Unmarshal(raw, &p) // a body that is not a problem still has its status
		p.Status = res.StatusCode
		return p
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("unreadable answer from %s: %w", url, err)
	}
	return nil
}
