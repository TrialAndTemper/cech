//go:build unix

package evalrun

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRestorePermissionsAndRemoveAll checks that folders a run took
// their permissions away from, the top one included, are removed with
// what they hold, and that a symbolic link in them to a folder outside
// keeps that folder as it was.
func TestRestorePermissionsAndRemoveAll(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores folder permissions")
	}
	dir := filepath.Join(t.TempDir(), "run")
	locked := filepath.Join(dir, "a", "locked")
	outside := filepath.Join(t.TempDir(), "outside")
	for _, d := range []string{locked, outside} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(locked, "f"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(locked, "out")); err != nil {
		t.Fatal(err)
	}
	// Gives the folders back their permissions should os.RemoveAll fail,
	// so t.TempDir can remove them.
	t.Cleanup(func() {
		for _, d := range []string{dir, filepath.Dir(locked), locked, outside} {
			_ = os.Chmod(d, 0o700)
		}
	})
	for _, d := range []string{outside, filepath.Dir(locked)} {
		if err := os.Chmod(d, 0o500); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []string{locked, dir} {
		if err := os.Chmod(d, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := RestorePermissionsAndRemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(dir); !os.IsNotExist(err) {
		t.Errorf("%s left: %v", dir, err)
	}
	if info, err := os.Stat(outside); err != nil || info.Mode().Perm() != 0o500 {
		t.Errorf("the folder outside: %v, %v; want it kept with mode 0500", info, err)
	}
}
