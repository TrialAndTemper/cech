// Package projectconfig reads and writes the managed project settings.
package projectconfig

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/BurntSushi/toml"

	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
)

// Path is the project-relative path to the managed configuration.
const Path = ".cech/config.toml"

// Pin describes one Git marketplace release.
type Pin struct {
	Source string `toml:"source"`
	Ref    string `toml:"ref"`
	Commit string `toml:"commit"`
}

// Config contains the pins and enabled plugin names by namespace.
type Config struct {
	Marketplaces map[string]Pin      `toml:"marketplaces"`
	Enable       map[string][]string `toml:"enable"`
}

var commitForm = regexp.MustCompile(`^[a-f0-9]{40}$`)

var (
	scpSourceForm = regexp.MustCompile(`^(?:[[:alnum:]_][[:alnum:]_.+-]*@)?(?:[[:alnum:]_][[:alnum:]_.-]*|\[[[:alnum:]_.:%-]+\]):[^:].*$`)
	drivePathForm = regexp.MustCompile(`^[[:alpha:]]:`)
)

// IsTag reports whether ref is a final or candidate catalogue release tag.
func IsTag(ref string) bool {
	return strings.HasPrefix(ref, "v") && marketplace.IsRelease(ref[1:])
}

// IsCommit reports whether commit is a full SHA-1 Git commit ID.
func IsCommit(commit string) bool {
	return commitForm.MatchString(commit)
}

// ValidSource checks whether source uses a supported Git form without credentials.
func ValidSource(source string) bool {
	if !utf8.ValidString(source) || strings.ContainsAny(source, "?#") || strings.ContainsFunc(source, func(r rune) bool {
		return r <= ' ' || r == '\x7f'
	}) {
		return false
	}
	if !strings.Contains(source, "://") {
		// A bare drive prefix is ambiguous on Windows, even in a relative path.
		return !drivePathForm.MatchString(source) && scpSourceForm.MatchString(source)
	}
	u, err := url.Parse(source)
	if err != nil || u.Opaque != "" {
		return false
	}
	switch u.Scheme {
	case "file":
		return u.User == nil && u.Host == "" && strings.HasPrefix(u.Path, "/")
	case "ssh", "git+ssh", "ssh+git":
		if u.User != nil {
			if _, password := u.User.Password(); password {
				return false
			}
		}
		return u.Hostname() != "" && strings.HasPrefix(u.Path, "/")
	case "https":
		return u.User == nil && u.Hostname() != "" && strings.HasPrefix(u.Path, "/")
	default:
		return false
	}
}

// Initial renders one pin and an empty enable list for namespace.
func Initial(namespace string, pin Pin) []byte {
	return fmt.Appendf(nil, "[marketplaces.%s]\nsource = %s\nref = %s\ncommit = %s\n\n[enable]\n%s = []\n",
		namespace, strconv.Quote(pin.Source), strconv.Quote(pin.Ref), strconv.Quote(pin.Commit), namespace)
}

// Read reads source as a project configuration and names any invalid key.
func Read(source []byte) (Config, error) {
	var raw map[string]any
	if _, err := toml.Decode(string(source), &raw); err != nil {
		return Config{}, err
	}
	if err := onlyKeys(raw, "", "marketplaces", "enable"); err != nil {
		return Config{}, err
	}
	pins, ok := raw["marketplaces"].(map[string]any)
	if !ok || len(pins) == 0 {
		return Config{}, errors.New("marketplaces must be a non-empty table")
	}
	enable, ok := raw["enable"].(map[string]any)
	if !ok {
		return Config{}, errors.New("enable must be a table")
	}
	config := Config{Marketplaces: make(map[string]Pin), Enable: make(map[string][]string)}
	for namespace, value := range pins {
		key := "marketplaces." + namespace
		if !marketplace.IsNamespace(namespace) {
			return Config{}, fmt.Errorf("invalid key %q: invalid namespace", key)
		}
		fields, ok := value.(map[string]any)
		if !ok {
			return Config{}, fmt.Errorf("%s must be a table", key)
		}
		if err := onlyKeys(fields, key+".", "source", "ref", "commit"); err != nil {
			return Config{}, err
		}
		source, _ := fields["source"].(string)
		ref, _ := fields["ref"].(string)
		commit, _ := fields["commit"].(string)
		switch {
		case !ValidSource(source):
			return Config{}, fmt.Errorf("%s.source must be a Git URL without credentials", key)
		case !IsTag(ref):
			return Config{}, fmt.Errorf("%s.ref must be a catalogue release tag", key)
		case !IsCommit(commit):
			return Config{}, fmt.Errorf("%s.commit must be a 40-character lowercase hexadecimal commit ID", key)
		}
		config.Marketplaces[namespace] = Pin{Source: source, Ref: ref, Commit: commit}
		if _, ok := enable[namespace]; !ok {
			return Config{}, fmt.Errorf("missing key %q", "enable."+namespace)
		}
	}
	for namespace, value := range enable {
		key := "enable." + namespace
		if _, ok := config.Marketplaces[namespace]; !ok {
			return Config{}, fmt.Errorf("unknown key %q", key)
		}
		items, ok := value.([]any)
		if !ok {
			return Config{}, fmt.Errorf("%s must be an array of plugin names", key)
		}
		plugins := make([]string, 0, len(items))
		seen := make(map[string]bool)
		for index, item := range items {
			name, _ := item.(string)
			if !marketplace.IsPluginName(namespace, name) || seen[name] {
				return Config{}, fmt.Errorf("%s[%d] must be a unique plugin name in %s", key, index, namespace)
			}
			seen[name] = true
			plugins = append(plugins, name)
		}
		config.Enable[namespace] = plugins
	}
	return config, nil
}

func onlyKeys(table map[string]any, prefix string, keys ...string) error {
	for key := range table {
		if !slices.Contains(keys, key) {
			return fmt.Errorf("unknown key %q", prefix+key)
		}
	}
	return nil
}
