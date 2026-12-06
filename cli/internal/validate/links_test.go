package validate

import (
	"slices"
	"testing"

	"github.com/yuin/goldmark"
)

func TestLinkPath(t *testing.T) {
	for _, tt := range []struct {
		dest, path string
		local      bool
	}{
		{"references/guide.md", "references/guide.md", true},
		{"references/guide.md#examples", "references/guide.md", true},
		{"guide.md?plain", "guide.md", true},
		{"line%20art.png", "line art.png", true},
		{`a\(b\).md`, "a(b).md", true},
		{"a&amp;b.md", "a&b.md", true},
		{"100%.md", "100%.md", true},
		{"100%.md#top", "100%.md", true},
		{"/guide.md", "/guide.md", true},
		{"C:/skills/guide.md", "C:/skills/guide.md", true},
		{`C:\skills\guide.md`, `C:\skills\guide.md`, true},
		{"file:///etc/hosts", "file:///etc/hosts", true},
		{"#instructions", "", false},
		{"https://example.com/guide", "", false},
		{"https://example.com/100%", "", false},
		{"//example.com/guide", "", false},
		{"mailto:docs@example.com", "", false},
	} {
		p, local := linkPath(tt.dest)
		if p != tt.path || local != tt.local {
			t.Errorf("linkPath(%q) = %q, %t; want %q, %t", tt.dest, p, local, tt.path, tt.local)
		}
	}
}

func TestDestinations(t *testing.T) {
	src := "[a](a.md) ![b](<b c.png> \"t\") [ref][r] `[code](no.md)`\n\n" +
		"    [indented](no.md)\n\n[r]: r.md\n[unused]: u.md\n[dup](a.md)\n"
	used, unused := destinations(goldmark.DefaultParser(), []byte(src))
	if want := []string{"a.md", "b c.png", "r.md"}; !slices.Equal(used, want) {
		t.Errorf("used destinations = %q, want %q", used, want)
	}
	if want := []string{"u.md"}; !slices.Equal(unused, want) {
		t.Errorf("unused destinations = %q, want %q", unused, want)
	}
}
