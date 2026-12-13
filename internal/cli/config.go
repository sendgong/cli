package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// Config is what sendgong login stores. The file holds a credential, so it
// is written owner-only (0600) in an owner-only directory, atomically.
type Config struct {
	APIURL    string     `json:"apiUrl,omitempty"`
	APIKey    string     `json:"apiKey"`
	Env       string     `json:"env,omitempty"`
	Workspace string     `json:"workspace,omitempty"`
	PortalURL string     `json:"portalUrl,omitempty"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

func configPath(d Deps) (string, error) {
	if p := d.Getenv("SENDGONG_CONFIG"); p != "" {
		return p, nil
	}
	dir, err := d.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("no config directory (set SENDGONG_CONFIG): %w", err)
	}
	return filepath.Join(dir, "sendgong", "config.json"), nil
}

// loadConfig reads the file; none yet is an empty config.
func loadConfig(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return Config{}, fmt.Errorf("%s is not a Sendgong config: %w", path, err)
	}
	return c, nil
}

func saveConfig(path string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*.json")
	if err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("write config: %w", err)
	}
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		return fmt.Errorf("write config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

func removeConfig(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}
