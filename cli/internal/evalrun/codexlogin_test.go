package evalrun

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// fakeToken is an unsigned JWT that holds claims.
func fakeToken(claims string) string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"none"}`)) + "." + enc([]byte(claims)) + ".sig"
}

// lastingToken is a fake access token that lasts a run, with an hour to
// spare.
func lastingToken() string {
	return fakeToken(`{"exp":` + strconv.FormatInt(time.Now().Add(Defaults.Timeout+loginMargin+time.Hour).Unix(), 10) + `}`)
}

// codexLogin writes a ChatGPT login whose access token holds claims,
// with pad bytes of spaces inside it, and returns its path.
func codexLogin(t *testing.T, claims string, pad int) string {
	t.Helper()
	token := fakeToken(claims)
	login := filepath.Join(t.TempDir(), "auth.json")
	body := `{"auth_mode":"chatgpt","tokens":{"access_token":"` + token + `","refresh_token":"r"},"last_refresh":"2026-01-01T00:00:00Z"` + strings.Repeat(" ", pad) + `}`
	if err := os.WriteFile(login, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return login
}

// TestCheckCodexLogin checks that a ChatGPT login passes only when its
// access token stays valid for the time the check needs, and that a
// login whose expiry cannot be read fails, each with advice to sign in
// again (criterion 21).
func TestCheckCodexLogin(t *testing.T) {
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)
	exp := now.Add(48 * time.Hour).Unix()
	claims := `{"iat":1,"exp":` + strconv.FormatInt(exp, 10) + `}`
	login := codexLogin(t, claims, 0)
	if err := CheckCodexLogin(login, 24*time.Hour, now); err != nil {
		t.Errorf("a login valid for 48 h, 24 h needed: %v", err)
	}
	if err := CheckCodexLogin(login, 72*time.Hour, now); err == nil || !strings.Contains(err.Error(), "before the check could end; sign in again with codex login") {
		t.Errorf("a login valid for 48 h, 72 h needed: %v; want the advice to sign in again", err)
	}
	if err := CheckCodexLogin(login, time.Hour, now.Add(72*time.Hour)); err == nil || !strings.Contains(err.Error(), "before the check could end") {
		t.Errorf("a login that has expired: %v; want it refused", err)
	}
	const unreadable = "no access token whose expiry cech eval can read; sign in again with codex login"
	if err := CheckCodexLogin(codexLogin(t, claims, maxLogin), time.Hour, now); err == nil || !strings.Contains(err.Error(), unreadable) {
		t.Errorf("a valid login over 64 KiB: %v; want it unread", err)
	}
	for name, claims := range map[string]string{
		"no expiry":  `{"iat":1}`,
		"not claims": `not json`,
	} {
		if err := CheckCodexLogin(codexLogin(t, claims, 0), time.Hour, now); err == nil || !strings.Contains(err.Error(), unreadable) {
			t.Errorf("%s: %v; want the advice to sign in again", name, err)
		}
	}
	for name, body := range map[string]string{
		"no tokens":   `{"auth_mode":"chatgpt"}`,
		"not a token": `{"tokens":{"access_token":"x"}}`,
	} {
		p := filepath.Join(t.TempDir(), "auth.json")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := CheckCodexLogin(p, time.Hour, now); err == nil || !strings.Contains(err.Error(), unreadable) {
			t.Errorf("%s: %v; want the advice to sign in again", name, err)
		}
	}
	api := filepath.Join(t.TempDir(), "auth.json")
	if err := os.WriteFile(api, []byte(`{"OPENAI_API_KEY":"key"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := CheckCodexLogin(api, time.Hour, now); err == nil || !strings.Contains(err.Error(), "set CODEX_API_KEY") {
		t.Errorf("a login that holds an API key: %v; want the advice to set CODEX_API_KEY", err)
	}
	missing := filepath.Join(t.TempDir(), "auth.json")
	err := CheckCodexLogin(missing, time.Hour, now)
	if _, ok := errors.AsType[*LoginError](err); ok || err == nil || strings.Contains(err.Error(), missing) {
		t.Errorf("a login cech eval cannot read: %v; want a read error without its path", err)
	}
}
