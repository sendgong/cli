package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	nm "github.com/sendgong/sendgong-go"
)

func logout(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "logout", "[--api-url URL]")
	apiFlag := fs.String("api-url", "", "API address")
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
	if cfg.APIKey == "" {
		fmt.Fprintln(d.Stdout, "Not signed in.")
		return nil
	}
	api, err := apiURL(*apiFlag, d, cfg)
	if err != nil {
		return err
	}
	s := session{key: cfg.APIKey, api: api, cfg: cfg}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	err = c.Do(ctx, http.MethodDelete, "/v1/cli/session", nil, nil, nil, nm.WithCallMaxRetries(0))
	switch {
	case err == nil:
	case errors.Is(err, nm.ErrAuthentication):
		// Already expired or revoked: nothing left to revoke.
	default:
		return fmt.Errorf("could not revoke the key, so it is still stored: %w", err)
	}
	if err := removeConfig(path); err != nil {
		return err
	}
	fmt.Fprintln(d.Stdout, "Signed out: the CLI key is revoked.")
	return nil
}

func whoami(ctx context.Context, d Deps, args []string) error {
	fs := flags(d, "whoami", "[--api-url URL]")
	apiFlag := fs.String("api-url", "", "API address")
	if err := parse(fs, args); err != nil {
		return err
	}
	s, err := signedIn(d, *apiFlag)
	if err != nil {
		return err
	}
	c, err := s.client(d)
	if err != nil {
		return err
	}
	acc, err := c.Account.Get(ctx)
	if err != nil {
		return err
	}
	fmt.Fprintf(d.Stdout, "Workspace: %s\nMode:      %s\nStatus:    %s\nAPI:       %s\n", acc.Name, firstOf(s.env(), "unknown"), acc.Status, s.api)
	return nil
}

func keys(_ context.Context, d Deps, args []string) error {
	fs := flags(d, "keys", "")
	if err := parse(fs, args); err != nil {
		return err
	}
	s, err := signedIn(d, "")
	if err != nil {
		return err
	}
	fmt.Fprintf(d.Stdout, "Key:     %s…\nMode:    %s\n", keyPrefix(s.key), firstOf(s.env(), "unknown"))
	if s.cfg.APIKey == s.key && s.cfg.ExpiresAt != nil {
		fmt.Fprintf(d.Stdout, "Expires: %s\n", s.cfg.ExpiresAt.Local().Format("2 Jan 2006 15:04"))
	}
	if d.Getenv("SENDGONG_API_KEY") != "" {
		fmt.Fprintln(d.Stdout, "(from SENDGONG_API_KEY)")
	}
	// A CLI key cannot manage keys: only a person in the portal can.
	fmt.Fprintf(d.Stdout, "\nCreate, roll and revoke keys in the portal: %s\n", firstOf(s.cfg.PortalURL, "the Sendgong portal")+portalKeysPath(s.cfg.PortalURL))
	return nil
}

func portalKeysPath(portal string) string {
	if portal == "" {
		return ""
	}
	return "/keys"
}

// keyPrefix is the part of a key that names it: nm_<env>_<lookup>.
func keyPrefix(key string) string {
	parts := strings.SplitN(key, "_", 4)
	if len(parts) < 3 {
		return "(not a Sendgong key)"
	}
	return strings.Join(parts[:3], "_")
}
