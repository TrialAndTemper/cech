package evalrun

import (
	"bytes"
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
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
// It also replaces each secret with surrounding whitespace trimmed, if
// at least minLoginSecret bytes are left. An error may quote a secret
// without the line break stored with it, and the minimum keeps padding
// from making a short string count as a secret.
func NewRedactor(secrets ...string) Redactor {
	s := slices.Clone(secrets)
	for _, v := range secrets {
		if t := strings.TrimSpace(v); t != v && len(t) >= minLoginSecret {
			s = append(s, t)
		}
	}
	s = slices.DeleteFunc(s, func(v string) bool { return v == "" })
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
// it and as the run left it, since Codex may refresh it. It returns an
// error when the run left its login as something cech eval must not
// read; the Redactor then lacks the run's login.
func (c Credential) redactor(home string) (Redactor, error) {
	var secrets []string
	switch {
	case c.Value != "":
		secrets = append(secrets, c.Value)
	case c.Env != "":
		secrets = append(secrets, os.Getenv(c.Env))
	}
	if c.LoginFile != "" {
		src, err := os.ReadFile(c.LoginFile) // #nosec G304 -- the user's own Codex login
		if err == nil {
			secrets = append(secrets, loginStrings(src)...)
		}
	}
	var err error
	if home != "" {
		var src []byte
		src, err = runLogin(home)
		secrets = append(secrets, loginStrings(src)...)
	}
	return NewRedactor(secrets...), err
}

// maxRunLogin is the largest Codex login cech eval reads from a run's
// home: a login is a few kilobytes.
const maxRunLogin = 64 << 10

// runLogin is the Codex login a run left in its home, or nil when there
// is none, as readLogin reads it.
func runLogin(home string) ([]byte, error) {
	return readLogin(home, ".codex/auth.json")
}

// readLogin is the Codex login at name in dir, a folder a container
// wrote, or nil when there is none. The container could replace it with
// anything, so it is read only within dir, and only as a regular file of
// at most maxRunLogin bytes: a link out of dir, a FIFO or a device would
// have cech eval read another file, wait or read forever.
func readLogin(dir, name string) ([]byte, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	info, err := root.Lstat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("reading the run's Codex login: %w", err)
	case !info.Mode().IsRegular():
		return nil, errors.New("the Codex login is something other than a regular file")
	case info.Size() > maxRunLogin:
		return nil, fmt.Errorf("the Codex login is %d bytes, over the limit of %d", info.Size(), maxRunLogin)
	}
	f, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	src, err := io.ReadAll(io.LimitReader(f, maxRunLogin+1))
	if err == nil && len(src) > maxRunLogin {
		err = fmt.Errorf("the Codex login is over the limit of %d bytes", maxRunLogin)
	}
	return src, err
}

// loginStrings are the strings of the Codex login src long enough to be
// a secret, with some that are not, such as its account ID, which are
// replaced too; none for a login that is missing or is not JSON.
func loginStrings(src []byte) []string {
	if src == nil {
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
