package evalrun

import (
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"
)

// LoginError is a ChatGPT login that cech eval cannot hand to Codex's
// runs, with what the user can do about it.
type LoginError struct {
	Problem string
	Advice  string
}

func (e *LoginError) Error() string { return e.Problem + "; " + e.Advice }

const signInAgain = "sign in again with codex login"

// loginMargin is how long before its access token's expiry cech eval
// stops handing a ChatGPT login to a run, beyond the run's timeout:
// Codex refreshes a login within 5 minutes of the expiry.
const loginMargin = 10 * time.Minute

// CheckCodexLogin checks that the ChatGPT login at login stays valid
// until need from now, so no run needs to refresh it (criterion 21).
// Codex refreshes a login when its access token is about to expire or
// has expired, and the refresh uses up the refresh token that every copy of the
// login holds, the user's own included; cech eval keeps the runs away
// from that point, and never writes the login. Codex also refreshes
// after a 401, which nothing here can rule out. CheckCodexLogin reads
// only the access token's expiry, from the token's claims, unverified.
func CheckCodexLogin(login string, need time.Duration, now time.Time) error {
	src, err := readUserLogin(login)
	if err != nil {
		return err
	}
	return loginLasts(src, need, now, "the check")
}

// readUserLogin reads the user's Codex login, at most maxLogin bytes
// and one more, so a larger one does not parse. Its errors leave out the
// login's path.
func readUserLogin(login string) ([]byte, error) {
	f, err := os.Open(login) // #nosec G304 -- the user's own Codex login
	if err != nil {
		if pe, ok := errors.AsType[*fs.PathError](err); ok {
			err = pe.Err
		}
		return nil, fmt.Errorf("reading the ChatGPT login: %w", err)
	}
	defer func() { _ = f.Close() }()
	src, err := io.ReadAll(io.LimitReader(f, maxLogin+1))
	if err != nil {
		return nil, fmt.Errorf("reading the ChatGPT login: %w", err)
	}
	return src, nil
}

// loginLasts checks that the login src stays valid until need from now,
// the end of what.
func loginLasts(src []byte, need time.Duration, now time.Time, what string) error {
	exp, err := loginExpiry(src)
	if err != nil {
		return err
	}
	if exp.Before(now.Add(need)) {
		return &LoginError{fmt.Sprintf("the ChatGPT login expires at %s, before %s could end", exp.Format(time.RFC3339), what), signInAgain}
	}
	return nil
}

// loginExpiry is when the access token of the Codex login src expires.
func loginExpiry(src []byte) (time.Time, error) {
	var auth struct {
		APIKey string `json:"OPENAI_API_KEY"`
		Tokens struct {
			AccessToken string `json:"access_token"`
		} `json:"tokens"`
	}
	unreadable := &LoginError{"the ChatGPT login holds no access token whose expiry cech eval can read", signInAgain}
	if json.Unmarshal(src, &auth) != nil {
		return time.Time{}, unreadable
	}
	if auth.Tokens.AccessToken == "" && auth.APIKey != "" {
		return time.Time{}, &LoginError{"the Codex login holds an API key, not a ChatGPT login", "set CODEX_API_KEY to the key instead"}
	}
	parts := strings.Split(auth.Tokens.AccessToken, ".")
	if len(parts) != 3 {
		return time.Time{}, unreadable
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return time.Time{}, unreadable
	}
	var claims struct {
		Exp float64 `json:"exp"`
	}
	if json.Unmarshal(payload, &claims) != nil || claims.Exp <= 0 {
		return time.Time{}, unreadable
	}
	return time.Unix(int64(claims.Exp), 0), nil
}
