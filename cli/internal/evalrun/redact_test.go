package evalrun

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// codexHome is a run's home with a .codex folder.
func codexHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	if err := os.Mkdir(filepath.Join(home, ".codex"), 0o700); err != nil {
		t.Fatal(err)
	}
	return home
}

// TestRunLogin checks which Codex logins cech eval reads from a run's
// home: none, a small file, but not a file over maxRunLogin bytes, nor a
// link, nor a file in a .codex folder that links out of the home
// (criterion 20).
func TestRunLogin(t *testing.T) {
	home := codexHome(t)
	login := filepath.Join(home, ".codex", "auth.json")
	if src, err := runLogin(home); src != nil || err != nil {
		t.Errorf("no login: %q, %v; want nil, nil", src, err)
	}
	if err := os.WriteFile(login, []byte(`{"tokens":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if src, err := runLogin(home); string(src) != `{"tokens":{}}` || err != nil {
		t.Errorf("a login: %q, %v", src, err)
	}
	if err := os.WriteFile(login, []byte(strings.Repeat("x", maxRunLogin+1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runLogin(home); err == nil {
		t.Errorf("a login of %d bytes: no error", maxRunLogin+1)
	}
	outside := filepath.Join(t.TempDir(), "other.json")
	if err := os.WriteFile(outside, []byte(`{"tokens":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(login)
	if err := os.Symlink(outside, login); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	if _, err := runLogin(home); err == nil {
		t.Error("a link: no error")
	}
	// A .codex folder that links out of the home, to a login that is a
	// small file, is refused too.
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(other, "auth.json"), []byte(`{"tokens":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(home, ".codex")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, filepath.Join(home, ".codex")); err != nil {
		t.Fatal(err)
	}
	if _, err := runLogin(home); err == nil {
		t.Error("a .codex folder linking out of the home: no error")
	}
}
