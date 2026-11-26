package projectinit

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"strings"
	"testing"
)

func TestTransactionAcceptsObservedModeForNewFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires changing POSIX permissions on the staged file")
	}
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })

	const path = ".cech/config.toml"
	tx := transaction{root: root, edits: []edit{{path: path, after: []byte("pin")}}}
	t.Cleanup(tx.clean)
	if err = tx.stage(); err != nil {
		t.Fatal(err)
	}
	// Simulate a filesystem reporting a different mode from the create default.
	if err = root.Chmod(tx.edits[0].staged, 0o600); err != nil {
		t.Fatal(err)
	}
	if err = tx.apply(func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	actual, err := readSnapshot(root, path)
	if err != nil || string(actual.content) != "pin" || actual.mode() != 0o600 {
		t.Errorf("published contents = %q, mode = %v, error %v", actual.content, actual.mode(), err)
	}
}

func TestTransactionRollsBackAfterPublishOrReadbackFails(t *testing.T) {
	for _, failure := range []string{"publish", "read back"} {
		t.Run(failure, func(t *testing.T) {
			root, err := os.OpenRoot(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = root.Close() })
			if err = root.Mkdir(".claude", 0o750); err != nil {
				t.Fatal(err)
			}
			const settings = ".claude/settings.json"
			if err = root.WriteFile(settings, []byte("original"), 0o600); err != nil {
				t.Fatal(err)
			}
			before, err := readSnapshot(root, settings)
			if err != nil {
				t.Fatal(err)
			}
			tx := transaction{root: root, edits: []edit{
				{path: ".cech/config.toml", after: []byte("pin")},
				{path: settings, before: before, after: []byte("settings")},
				{path: ".codex/config.toml", after: []byte("config")},
			}}
			if err = tx.stage(); err != nil {
				t.Fatal(err)
			}
			staged := tx.edits[2].staged
			if failure == "publish" {
				err = root.Remove(staged)
			} else {
				err = root.WriteFile(staged, []byte("wrong"), 0o600)
			}
			if err != nil {
				t.Fatal(err)
			}
			err = tx.apply(func() error {
				t.Error("reported success before readback")
				return nil
			})
			tx.clean()
			if err == nil || !strings.Contains(err.Error(), failure) {
				t.Fatalf("apply error = %v, want %q", err, failure)
			}
			restored, err := readSnapshot(root, settings)
			if err != nil || !before.same(restored) {
				t.Errorf("settings after rollback = %+v, %v", restored, err)
			}
			for _, dir := range []string{".cech", ".codex"} {
				if _, statErr := root.Stat(dir); !errors.Is(statErr, os.ErrNotExist) {
					t.Errorf("%s remains: %v", dir, statErr)
				}
			}
			contents, err := fs.ReadDir(root.FS(), ".claude")
			if err != nil || len(contents) != 1 {
				t.Errorf(".claude after rollback = %v, %v", contents, err)
			}
		})
	}
}

// An editor may save its settings while init is reporting the writes.
// A failure to report must preserve those changes and roll back the rest.
func TestTransactionPreservesConcurrentEditsOnRollback(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	const claude = ".claude/settings.json"
	const codex = ".codex/config.toml"
	const config = ".cech/config.toml"
	if err = root.Mkdir(".claude", 0o750); err != nil {
		t.Fatal(err)
	}
	if err = root.WriteFile(claude, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	before, err := readSnapshot(root, claude)
	if err != nil {
		t.Fatal(err)
	}

	tx := transaction{root: root, edits: []edit{
		{path: config, after: []byte("pin")},
		{path: claude, before: before, after: []byte("settings")},
		{path: codex, after: []byte("config")},
	}}
	t.Cleanup(tx.clean)
	if err = tx.stage(); err != nil {
		t.Fatal(err)
	}
	reportFailure := errors.New("failed to write the output")
	err = tx.apply(func() error {
		if editErr := root.WriteFile(".claude/editor.tmp", []byte("replacement"), 0o600); editErr != nil {
			return editErr
		}
		if editErr := root.Rename(".claude/editor.tmp", claude); editErr != nil {
			return editErr
		}
		if editErr := root.WriteFile(codex, []byte("edit in place"), 0o600); editErr != nil {
			return editErr
		}
		return reportFailure
	})
	if !errors.Is(err, reportFailure) ||
		!strings.Contains(err.Error(), claude+": skip rollback") ||
		!strings.Contains(err.Error(), codex+": skip rollback") {
		t.Fatalf("apply error = %v, want report failure and both rollback conflicts", err)
	}
	for path, want := range map[string]string{claude: "replacement", codex: "edit in place"} {
		got, err := root.ReadFile(path)
		if err != nil || string(got) != want {
			t.Errorf("%s after rollback = %q, %v, want %q", path, got, err, want)
		}
	}
	if _, err := root.Stat(config); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("project configuration remains: %v", err)
	}
}
