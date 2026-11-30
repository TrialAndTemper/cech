package evalrun

import (
	"bytes"
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// CredentialRemoved stands for a credential the run could read in a
// run's results.
const CredentialRemoved = "[credential removed]" // #nosec G101 -- a placeholder, not a credential

// minLoginSecret is the length below which a string of a Codex login is
// not taken for a secret, such as its auth mode, which is never a token.
const minLoginSecret = 16

// Redactor replaces each credential a run could read with
// CredentialRemoved, so none reaches the run results, which are attached
// to a release (ADR 26 item 3, criterion 20). It knows each value only
// as it is: a run that changes one before writing it, such as by
// encoding it, gets past it.
type Redactor struct {
	secrets []string
	r       *strings.Replacer
}

// NewRedactor is the Redactor of secrets; an empty secret is left out.
func NewRedactor(secrets ...string) Redactor {
	s := slices.DeleteFunc(slices.Clone(secrets), func(v string) bool { return v == "" })
	// The longest first, so a secret that holds another is replaced
	// whole.
	slices.SortFunc(s, func(a, b string) int { return cmp.Or(cmp.Compare(len(b), len(a)), strings.Compare(a, b)) })
	s = slices.Compact(s)
	if len(s) == 0 {
		return Redactor{}
	}
	pairs := make([]string, 0, 2*len(s))
	for _, v := range s {
		pairs = append(pairs, v, CredentialRemoved)
	}
	return Redactor{secrets: s, r: strings.NewReplacer(pairs...)}
}

// String is s with each secret replaced.
func (x Redactor) String(s string) string {
	if x.r == nil {
		return s
	}
	return x.r.Replace(s)
}

// Bytes is b with each secret replaced.
func (x Redactor) Bytes(b []byte) []byte {
	if !x.Holds(b) {
		return b
	}
	return []byte(x.r.Replace(string(b)))
}

// Error is err with each secret replaced in its message; err itself when
// it holds none.
func (x Redactor) Error(err error) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if red := x.String(msg); red != msg {
		return errors.New(red)
	}
	return err
}

// Holds reports whether b holds a secret.
func (x Redactor) Holds(b []byte) bool {
	return slices.ContainsFunc(x.secrets, func(v string) bool { return bytes.Contains(b, []byte(v)) })
}

// redactor is the Redactor of what a run whose home is home could read
// of its credential c: its value, from the keyring or cech eval's
// environment, and each string of the Codex login, as cech eval copied
// it and as the run left it, since Codex may refresh it.
func (c Credential) redactor(home string) Redactor {
	var secrets []string
	switch {
	case c.Value != "":
		secrets = append(secrets, c.Value)
	case c.Env != "":
		secrets = append(secrets, os.Getenv(c.Env))
	}
	secrets = append(secrets, loginStrings(c.LoginFile)...)
	if home != "" {
		secrets = append(secrets, loginStrings(filepath.Join(home, ".codex", "auth.json"))...)
	}
	return NewRedactor(secrets...)
}

// loginStrings are the strings of the Codex login at p long enough to be
// a secret, with some that are not, such as its account ID, which are
// replaced too; none for a login that is missing or is not JSON.
func loginStrings(p string) []string {
	if p == "" {
		return nil
	}
	src, err := os.ReadFile(p) // #nosec G304 -- the user's own Codex login, or a run's copy of it
	if err != nil {
		return nil
	}
	// As leniently as Codex may write it, or a run rewrite it.
	var v any
	if json.Unmarshal(src, &v, jsontext.AllowDuplicateNames(true), jsontext.AllowInvalidUTF8(true)) != nil {
		return nil
	}
	var out []string
	var walk func(any)
	walk = func(v any) {
		switch v := v.(type) {
		case string:
			if len(v) >= minLoginSecret {
				out = append(out, v)
			}
		case []any:
			for _, e := range v {
				walk(e)
			}
		case map[string]any:
			for _, e := range v {
				walk(e)
			}
		}
	}
	walk(v)
	return out
}
