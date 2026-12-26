package evalrun

import (
	"bytes"
	"cmp"
	"errors"
	"os"
	"slices"
	"strings"
)

// CredentialRemoved stands for a credential the run could read in a
// run's results.
const CredentialRemoved = "[credential removed]" // #nosec G101 -- a placeholder, not a credential

// minSecret is the length below which a secret trimmed of its
// surrounding whitespace is not replaced in that form too.
const minSecret = 16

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
// at least minSecret bytes are left. An error may quote a secret
// without the line break it was set with, such as one read from a file,
// and the minimum keeps padding from making a short string count as a
// secret.
func NewRedactor(secrets ...string) Redactor {
	s := slices.Clone(secrets)
	for _, v := range secrets {
		if t := strings.TrimSpace(v); t != v && len(t) >= minSecret {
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

// redactor is the Redactor of the credential c a run could read: its
// value in cech eval's environment.
func (c Credential) redactor() Redactor {
	return NewRedactor(os.Getenv(c.Env))
}
