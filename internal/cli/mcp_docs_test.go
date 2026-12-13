package cli

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The embedded docs are the docs site's English pages, byte for byte.
// SENDGONG_UPDATE_DOCS=1 go test -run TestEmbeddedDocsAreTheSite ./internal/cli
// copies them again after the site changes.
func TestEmbeddedDocsAreTheSite(t *testing.T) {
	src := filepath.Join("..", "..", "..", "sendgong-docs", "src", "content", "docs")
	if _, err := os.Stat(src); errors.Is(err, fs.ErrNotExist) {
		t.Skip("outside the monorepo (the public mirror): the docs' source is not here")
	}
	want := map[string][]byte{}
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if d.IsDir() {
			if rel == "fr" {
				return filepath.SkipDir // English only: one language for agents
			}
			return nil
		}
		if ext := filepath.Ext(p); ext == ".md" || ext == ".mdx" {
			b, err := os.ReadFile(p)
			want[filepath.ToSlash(rel)] = b
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("SENDGONG_UPDATE_DOCS") == "1" {
		if err := os.RemoveAll("docs"); err != nil {
			t.Fatal(err)
		}
		for rel, b := range want {
			dst := filepath.Join("docs", filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dst, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		t.Skip("docs copied again: run the tests once more without SENDGONG_UPDATE_DOCS")
	}
	got := map[string][]byte{}
	_ = fs.WalkDir(docsFS, "docs", func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			got[strings.TrimPrefix(p, "docs/")], _ = docsFS.ReadFile(p)
		}
		return err
	})
	for rel, b := range want {
		if !bytes.Equal(got[rel], b) {
			t.Errorf("docs/%s differs from the site: SENDGONG_UPDATE_DOCS=1 go test -run TestEmbeddedDocsAreTheSite ./internal/cli", rel)
		}
	}
	for rel := range got {
		if _, ok := want[rel]; !ok {
			t.Errorf("docs/%s is no longer on the site: SENDGONG_UPDATE_DOCS=1 go test -run TestEmbeddedDocsAreTheSite ./internal/cli", rel)
		}
	}
}

func TestSearchDocsFindsTheRightPage(t *testing.T) {
	pages, err := loadDocs()
	if err != nil || len(pages) < 20 {
		t.Fatalf("pages %d, %v", len(pages), err)
	}
	for query, page := range map[string]string{
		"verify webhook signature":    "guides/webhooks",
		"retry clientRef idempotency": "guides/idempotency",
		"test addresses outcome":      "start/test-mode",
		"python async client":         "sdks/python",
		"supabase auth sms hook":      "guides/supabase",
		"mcp server agent":            "guides/ai-agents",
		"fallback channel order":      "guides/fallback",
	} {
		hits := searchDocs(pages, query, 3)
		found := false
		for _, h := range hits {
			found = found || h.Page == page
		}
		if !found {
			t.Errorf("%q: %s not in the top 3 %+v", query, page, hits)
		}
	}
	if hits := searchDocs(pages, "   ", 3); len(hits) != 0 {
		t.Fatalf("an empty query finds nothing, got %d", len(hits))
	}
	if hits := searchDocs(pages, "zzqxv", 3); len(hits) != 0 {
		t.Fatalf("an unknown word finds nothing, got %d", len(hits))
	}
	for _, p := range pages {
		if p.Title == "" {
			t.Errorf("%q has no title", p.Slug)
		}
		if strings.Contains(p.Body, "\nimport ") || strings.HasPrefix(p.Body, "import ") {
			t.Errorf("%q keeps MDX imports", p.Slug)
		}
	}
}
