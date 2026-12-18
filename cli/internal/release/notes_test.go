package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Criterion 16: the range, tag pattern and paths that notes gives
// git-cliff, what it adds to git-cliff's output, and the first
// release's notes, which leave git-cliff out.
func TestNotes(t *testing.T) {
	final, _ := parseVersion("1.2.0")
	rc, _ := parseVersion("1.2.0-rc.2")
	tests := []struct {
		name       string
		pl         plan
		cliff      string
		repo       string
		wantRange  string
		wantStdout string
	}{
		{
			name:      "a final release, from the last final release",
			pl:        plan{version: final, commit: "abc", previous: "cli/v1.1.0"},
			cliff:     "\n### Fixes\n\n- Fix it (abc1234)\n\n",
			repo:      "https://example.com/acme/cech/",
			wantRange: "refs/tags/cli/v1.1.0..abc",
			wantStdout: "### Fixes\n\n- Fix it (abc1234)\n\n" +
				"To install `cech` and verify its checksum, follow [Install cech](https://example.com/acme/cech/blob/abc/docs/guides/install-cech.md).\n",
		},
		{
			name:       "a pre-release, from the last release of either kind",
			pl:         plan{version: rc, commit: "abc", previous: "cli/v1.2.0-rc.1"},
			cliff:      "### Features\n\n- Add it (abc1234)\n",
			wantRange:  "refs/tags/cli/v1.2.0-rc.1..abc",
			wantStdout: "### Features\n\n- Add it (abc1234)\n",
		},
		{
			name:       "a release with nothing a user notices",
			pl:         plan{version: final, commit: "abc", previous: "cli/v1.1.0"},
			cliff:      "\n\n",
			wantRange:  "refs/tags/cli/v1.1.0..abc",
			wantStdout: noChanges + "\n",
		},
		{
			name:       "the first release",
			pl:         plan{version: rc, commit: "abc"},
			repo:       "https://example.com/acme/cech",
			wantStdout: firstRelease + "\n\nTo install `cech` and verify its checksum, follow [Install cech](https://example.com/acme/cech/blob/abc/docs/guides/install-cech.md).\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got command
			run := func(_ context.Context, c command) ([]byte, error) {
				got = c
				return []byte(tt.cliff), nil
			}
			var out bytes.Buffer
			p := &program{run: run, stdout: &out, root: "/repo"}
			if err := p.notes(t.Context(), tt.pl, tt.repo); err != nil {
				t.Fatal(err)
			}
			if tt.wantRange == "" {
				if got.name != "" {
					t.Errorf("ran %s; want nothing run", got)
				}
			} else {
				pattern := ""
				if i := slices.Index(got.args, "--tag-pattern"); i >= 0 && i+1 < len(got.args) {
					pattern = got.args[i+1]
				}
				want := []string{
					"--config", filepath.Join("/repo", ".github", "cliff.toml"), "--include-path", "cli/**",
					"--tag-pattern", pattern, "--tag", tt.pl.version.tag(), "--strip", "all", tt.wantRange,
				}
				if got.name != "git-cliff" || !slices.Equal(got.args, want) {
					t.Errorf("ran %s; want git-cliff %s", got, strings.Join(want, " "))
				}
				checkTagPattern(t, pattern, tt.pl.version.final())
			}
			if out.String() != tt.wantStdout {
				t.Errorf("stdout:\n%s\nwant:\n%s", out.String(), tt.wantStdout)
			}
		})
	}
}

// checkTagPattern checks the tags git-cliff splits the notes at: the
// final releases for a final release, every release for a pre-release,
// and never a tag that names no version.
func checkTagPattern(t *testing.T, pattern string, final bool) {
	t.Helper()
	re, err := regexp.Compile(pattern)
	if err != nil {
		t.Fatalf("tag pattern %q: %v", pattern, err)
	}
	split := []string{"cli/v1.1.0", "cli/v10.0.0"}
	kept := []string{"cli/v1/x", "cli/vnext", "cli/v01.1.0", "cli/v1.1.0-rc.0", "cli/v1.1.0-beta.1", "v1.1.0", "cli/v1.1.0x"}
	if final {
		kept = append(kept, "cli/v1.2.0-rc.1")
	} else {
		split = append(split, "cli/v1.2.0-rc.1")
	}
	for _, tag := range split {
		if !re.MatchString(tag) {
			t.Errorf("tag pattern %q does not match %s", pattern, tag)
		}
	}
	for _, tag := range kept {
		if re.MatchString(tag) {
			t.Errorf("tag pattern %q matches %s", pattern, tag)
		}
	}
}

// Criterion 16, with the real git-cliff and cliff.toml: a final
// release's notes list the commits that change cli/ since the last
// final release, and a pre-release's since the last release of either
// kind, breaking changes first, then features, fixes, performance
// changes and reverts; they leave out other types, and a tag that
// names no version splits neither.
func TestNotesWithGitCliff(t *testing.T) {
	if _, err := exec.LookPath("git-cliff"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("git-cliff is not on PATH; run the tests with mise run test")
		}
		t.Skip("git-cliff is not on PATH; mise run test puts it there")
	}
	config, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "cliff.toml"))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	fixtureGit(t, dir, "init", "-q", "-b", "main")
	commit := func(path, msg string) {
		full := filepath.Join(dir, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(msg), 0o600); err != nil {
			t.Fatal(err)
		}
		fixtureGit(t, dir, "add", ".")
		fixtureGit(t, dir, "commit", "-qm", msg)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".github"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".github", "cliff.toml"), config, 0o600); err != nil {
		t.Fatal(err)
	}
	commit("cli/a.go", "feat(cli): released before")
	// The tag sits on a commit outside cli/, as most will.
	commit("docs/a.md", "docs: before the tag")
	fixtureGit(t, dir, "tag", "cli/v1.0.0")
	commit("cli/b.go", "fix(cli): in the pre-release")
	fixtureGit(t, dir, "tag", "cli/v1.1.0-rc.1")
	commit("cli/c.go", "feat(cli)!: rename a flag\n\nBREAKING CHANGE: --old is now --new.")
	commit("cli/e.go", "revert(cli): drop a flag")
	// A tag that names no version splits neither kind of notes.
	fixtureGit(t, dir, "tag", "cli/v1/x")
	commit("cli/f.go", "perf(cli): read less")
	commit("cli/g.go", "feat(cli): add a flag")
	commit("cli/d.go", "test(cli): left out")
	// A breaking commit of a type left out is kept; with no footer, its
	// line does not repeat the summary.
	commit("cli/h.go", "refactor(cli)!: drop a command")
	commit("plugins/x.md", "feat: not the CLI")
	fixtureGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	t.Chdir(dir)

	tests := []struct {
		version string
		want    []string
	}{
		{
			// From cli/v1.0.0, so the pre-release's fix is listed again.
			version: "1.1.0",
			want: []string{
				"### Breaking changes", "- Rename a flag", "- Drop a command", "### Features", "- Add a flag", "### Fixes", "- In the pre-release",
				"### Performance", "- Read less", "### Reverts", "- Drop a flag",
			},
		},
		{
			// From cli/v1.1.0-rc.1, the last release of either kind.
			version: "1.1.0-rc.2",
			want: []string{
				"### Breaking changes", "- Rename a flag", "- Drop a command", "### Features", "- Add a flag",
				"### Performance", "- Read less", "### Reverts", "- Drop a flag",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := runMain(t.Context(), []string{"notes", "--version", tt.version, "--commit", "HEAD"}, &out, &errOut, execRun); code != 0 {
				t.Fatalf("exit %d: %s", code, errOut.String())
			}
			got := out.String()
			var lines []string
			for line := range strings.Lines(got) {
				if strings.HasPrefix(line, "#") || strings.HasPrefix(line, "- ") {
					// Drop the commit hashes, which change with every run.
					line, _, _ = strings.Cut(strings.TrimSpace(line), " (")
					lines = append(lines, line)
				}
			}
			if !slices.Equal(lines, tt.want) || strings.Count(got, "--old is now --new.") != 1 || strings.Contains(got, ": drop a command") {
				t.Errorf("notes:\n%s\nwant the lines %q and the breaking change's description once", got, tt.want)
			}
		})
	}

	// Criterion 16: cliff.toml prints nothing for a range with no commit
	// a user notices, so the notes say so.
	fixtureGit(t, dir, "tag", "cli/v1.1.0")
	commit("cli/i.go", "test(cli): only a test")
	commit("docs/b.md", "docs: only the docs")
	fixtureGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	var out, errOut bytes.Buffer
	if code := runMain(t.Context(), []string{"notes", "--version", "1.1.1", "--commit", "HEAD"}, &out, &errOut, execRun); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if got := out.String(); got != "No changes that users notice.\n" {
		t.Errorf("notes with nothing a user notices:\n%s", got)
	}
}
