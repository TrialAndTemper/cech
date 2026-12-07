package gitenv

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestOutput checks that git runs in the environment of Env, so git_DIR
// cannot point it at another repository, and that its error names the
// subcommand and gives git's own message.
func TestOutput(t *testing.T) {
	repo := t.TempDir()
	if _, err := Output(t.Context(), repo, "init", "--quiet"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("git_DIR", filepath.Join(repo, ".git"))
	t.Setenv("LC_ALL", "C")
	_, err := Output(t.Context(), t.TempDir(), "rev-parse", "--git-dir")
	if err == nil || !strings.HasPrefix(err.Error(), "git rev-parse: ") || !strings.Contains(err.Error(), "not a git repository") {
		t.Errorf("err = %v; want git's message after git rev-parse, outside any repository", err)
	}
}

// TestEnv checks that the variables a git hook sets to point git at its
// repository are gone, in any case, and that others stay.
func TestEnv(t *testing.T) {
	t.Setenv("GIT_DIR", "/elsewhere/.git")
	t.Setenv("git_work_tree", "/elsewhere")
	t.Setenv("GIT_INDEX_FILE", "/elsewhere/index")
	t.Setenv("GIT_AUTHOR_NAME", "someone")
	env := Env("X=1")
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if strings.EqualFold(name, "GIT_DIR") || strings.EqualFold(name, "GIT_WORK_TREE") || name == "GIT_INDEX_FILE" {
			t.Errorf("Env kept %s", kv)
		}
	}
	for _, want := range []string{"GIT_AUTHOR_NAME=someone", "GIT_TERMINAL_PROMPT=0", "X=1"} {
		if !slices.Contains(env, want) {
			t.Errorf("Env lacks %s", want)
		}
	}
}
