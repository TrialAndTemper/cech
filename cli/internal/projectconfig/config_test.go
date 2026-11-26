package projectconfig

import (
	"strings"
	"testing"
)

const fullConfig = `[marketplaces.acme]
source = "https://example.com/acme.git"
ref = "v1.0.0-rc.1"
commit = "abcdef0123456789abcdef0123456789abcdef01"

[marketplaces.cech]
source = "ssh://git@example.com/cech.git"
ref = "v0.20.0"
commit = "1234567890123456789012345678901234567890"

[enable]
acme = ["acme-hello", "acme-status"]
cech = []
`

func TestValidSource(t *testing.T) {
	for _, test := range []struct {
		source string
		valid  bool
	}{
		{"https://example.com/acme.git", true},
		{"ssh://git@example.com/acme.git", true},
		{"git+ssh://git@example.com/acme.git", true},
		{"ssh+git://git@example.com/acme.git", true},
		{"git@example.com:acme/marketplace.git", true},
		{"git@g:acme/marketplace.git", true},
		{"ssh://g/acme/marketplace.git", true},
		{"example.com:/srv/acme.git", true},
		{"git@[2001:db8::1]:acme.git", true},
		{"file:///path/to/acme.git", true},
		{"http://example.com/acme.git", false},
		{"git://example.com/acme.git", false},
		{"file://localhost/path/to/acme.git", false},
		{"/path/to/acme.git", false},
		{"./acme.git", false},
		{"g:acme/marketplace.git", false},
		{`C:\path\to\acme.git`, false},
		{"C:/path/to/acme.git", false},
		{"ext::example.com/acme.git", false},
		{"git@example.com:", false},
		{"https://user@example.com/acme.git", false},
		{"ssh://git:secret@example.com/acme.git", false},
		{"https://example.com/acme.git?", false},
		{"git@example.com:acme.git?query", false},
		{"git@example.com:acme.git#main", false},
	} {
		if got := ValidSource(test.source); got != test.valid {
			t.Errorf("ValidSource(%q) = %t, want %t", test.source, got, test.valid)
		}
	}
}

func TestRead(t *testing.T) {
	config, err := Read([]byte(fullConfig))
	if err != nil || len(config.Marketplaces) != 2 || config.Marketplaces["acme"].Ref != "v1.0.0-rc.1" ||
		len(config.Enable["acme"]) != 2 || config.Enable["cech"] == nil {
		t.Fatalf("Read = %+v, %v", config, err)
	}
	for _, test := range []struct{ old, new, key string }{
		{"[marketplaces.acme]", "ref = 'v1.0.0'\n[marketplaces.acme]", "ref"},
		{"ref = ", "tag = ", "marketplaces.acme.tag"},
		{"source = \"https://example.com/acme.git\"\n", "", "marketplaces.acme.source"},
		{"ref = \"v1.0.0-rc.1\"\n", "", "marketplaces.acme.ref"},
		{"commit = \"abcdef0123456789abcdef0123456789abcdef01\"\n", "", "marketplaces.acme.commit"},
		{"abcdef0123456789abcdef0123456789abcdef01", "abc", "marketplaces.acme.commit"},
		{"v1.0.0-rc.1", "v1.0.0-rc.0", "marketplaces.acme.ref"},
		{"https://example.com/acme.git", "https://user:secret@example.com/acme.git", "marketplaces.acme.source"},
		{"acme = [\"acme-hello\", \"acme-status\"]", "acme = [\"acme-hello\", \"cech-hello\"]", "enable.acme[1]"},
		{"acme = [\"acme-hello\", \"acme-status\"]", "acme = [\"acme-hello\", \"acme-hello\"]", "enable.acme[1]"},
		{"cech = []", "", "enable.cech"},
		{"cech = []", "cech = []\nextra = []", "enable.extra"},
		{"cech = []", "cech = true", "enable.cech"},
	} {
		t.Run(test.key+" "+test.new, func(t *testing.T) {
			_, err := Read([]byte(strings.Replace(fullConfig, test.old, test.new, 1)))
			if err == nil || !strings.Contains(err.Error(), test.key) {
				t.Fatalf("Read error = %v, want %q", err, test.key)
			}
		})
	}
}
