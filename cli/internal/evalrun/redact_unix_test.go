//go:build unix

package evalrun

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestRunLoginNotAFile checks that cech eval neither waits on a FIFO a
// run left as its Codex login nor reads a device it links to
// (criterion 20).
func TestRunLoginNotAFile(t *testing.T) {
	home := codexHome(t)
	login := filepath.Join(home, ".codex", "auth.json")
	if err := syscall.Mkfifo(login, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runLogin(home); err == nil {
		t.Error("a FIFO: no error")
	}
	_ = os.Remove(login)
	if err := os.Symlink("/dev/zero", login); err != nil {
		t.Fatal(err)
	}
	if _, err := runLogin(home); err == nil {
		t.Error("a link to /dev/zero: no error")
	}
}
