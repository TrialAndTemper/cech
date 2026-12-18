package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseVersion(t *testing.T) {
	for _, s := range []string{"0.1.0", "1.20.3", "1.2.0-rc.1", "1.2.0-rc.12"} {
		v, err := parseVersion(s)
		if err != nil || v.String() != s {
			t.Errorf("parseVersion(%q) = %v, %v; want it back unchanged", s, v, err)
		}
	}
	for _, s := range []string{"", "v1.2.0", "1.2", "01.2.0", "1.02.0", "1.2.00", "1.2.0-rc.0", "1.2.0-rc.01", "1.2.0-beta.1", "1.2.0-rc1", "1.2.0+build", " 1.2.0"} {
		if _, err := parseVersion(s); err == nil {
			t.Errorf("parseVersion(%q) succeeded; want an error", s)
		}
	}
}

func TestVersionOrder(t *testing.T) {
	// Each version is below the next.
	order := []string{"0.2.0-rc.1", "0.2.0-rc.2", "0.2.0-rc.10", "0.2.0", "0.2.1", "0.10.0", "1.0.0-rc.1", "1.0.0"}
	for i := range order {
		for j := range order {
			v, _ := parseVersion(order[i])
			w, _ := parseVersion(order[j])
			if got, want := v.less(w), i < j; got != want {
				t.Errorf("%s.less(%s) = %t; want %t", v, w, got, want)
			}
		}
	}
}

// planRepo makes a repository whose main branch has cli/v0.1.0
// (annotated), cli/v0.2.0-rc.1 (lightweight) and a later commit, plus
// a commit on another branch, and returns it with the commits by name.
func planRepo(t *testing.T) (string, map[string]string) {
	t.Helper()
	dir := t.TempDir()
	fixtureGit(t, dir, "init", "-q", "-b", "main")
	commits := map[string]string{}
	commit := func(name string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
		fixtureGit(t, dir, "add", ".")
		fixtureGit(t, dir, "commit", "-qm", "feat: "+name)
		commits[name] = strings.TrimSpace(fixtureGit(t, dir, "rev-parse", "HEAD"))
	}
	commit("first")
	fixtureGit(t, dir, "tag", "-am", "cli/v0.1.0", "cli/v0.1.0")
	commit("rc")
	fixtureGit(t, dir, "tag", "cli/v0.2.0-rc.1")
	commit("later")
	fixtureGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	fixtureGit(t, dir, "checkout", "-q", "-b", "side")
	commit("side")
	fixtureGit(t, dir, "checkout", "-q", "main")
	// A catalogue tag and a malformed one under cli/ are not CLI
	// releases, so neither counts as earlier or as the previous one.
	// Tags that name no version are left out of the tags line, so one
	// cannot stop a release.
	fixtureGit(t, dir, "tag", "v9.0.0")
	fixtureGit(t, dir, "tag", "cli/vnext")
	fixtureGit(t, dir, "tag", "cli/x")
	fixtureGit(t, dir, "tag", "cli/v1/x")
	return dir, commits
}

func TestPlan(t *testing.T) {
	dir, commits := planRepo(t)
	t.Chdir(dir)
	tests := []struct {
		name, version, commit string
		want                  string
	}{
		{
			name: "a final release starts its notes after the last final release",
			// Criterion 16.
			version: "0.2.0", commit: commits["later"],
			want: "version=0.2.0\ntag=cli/v0.2.0\ncommit=" + commits["later"] + "\nprevious=cli/v0.1.0\nexists=false\nprerelease=false\ntags=cli/v0.1.0,cli/v0.2.0-rc.1\n",
		},
		{
			name:    "a pre-release starts its notes after the last release of either kind",
			version: "0.2.0-rc.2", commit: "main",
			want: "version=0.2.0-rc.2\ntag=cli/v0.2.0-rc.2\ncommit=" + commits["later"] + "\nprevious=cli/v0.2.0-rc.1\nexists=false\nprerelease=true\ntags=cli/v0.1.0,cli/v0.2.0-rc.1\n",
		},
		{
			name: "a run again for a tag already on the commit finishes that release",
			// Criterion 14.
			version: "0.2.0-rc.1", commit: commits["rc"],
			want: "version=0.2.0-rc.1\ntag=cli/v0.2.0-rc.1\ncommit=" + commits["rc"] + "\nprevious=cli/v0.1.0\nexists=true\nprerelease=true\ntags=cli/v0.1.0\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := runMain(t.Context(), []string{"plan", "--version", tt.version, "--commit", tt.commit}, &out, &errOut, execRun)
			if code != 0 || out.String() != tt.want {
				t.Errorf("exit %d, stdout:\n%s\nstderr: %s\nwant exit 0, stdout:\n%s", code, out.String(), errOut.String(), tt.want)
			}
		})
	}
}

func TestPlanRefuses(t *testing.T) {
	dir, commits := planRepo(t)
	t.Chdir(dir)
	tests := []struct {
		name, version, commit, want string
	}{
		// Criterion 2.
		{"a version below an earlier release", "0.1.1", commits["later"], "0.1.1 is not above every earlier CLI release: cli/v0.2.0-rc.1 exists"},
		{"the version of an earlier release", "0.1.0", commits["later"], "cli/v0.1.0 already points to " + commits["first"]},
		// Criterion 1.
		{"a version that is not X.Y.Z or X.Y.Z-rc.N", "0.2", commits["later"], `version "0.2" is not X.Y.Z`},
		// Criterion 3: only main's newest commit passed CI whole.
		{"an older commit of main", "0.3.0", commits["rc"], "commit " + commits["rc"] + " is not the newest commit of refs/remotes/origin/main, " + commits["later"]},
		// Criterion 3.
		{"a commit not on the main branch", "0.2.0", commits["side"], "commit " + commits["side"] + " is not on refs/remotes/origin/main"},
		{"a name that is not a commit", "0.2.0", "no-such-ref", `"no-such-ref" does not name a commit`},
		{"an option in place of a commit", "0.2.0", "--path-format=absolute", `"--path-format=absolute" does not name a commit`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := runMain(t.Context(), []string{"plan", "--version", tt.version, "--commit", tt.commit}, &out, &errOut, execRun)
			if code != 1 || out.Len() > 0 || !strings.Contains(errOut.String(), tt.want) {
				t.Errorf("exit %d, stdout %q, stderr %q; want exit 1, no stdout, stderr containing %q", code, out.String(), errOut.String(), tt.want)
			}
		})
	}
}

// Criterion 3: --main names what the commit must be the newest of.
func TestPlanMain(t *testing.T) {
	dir, commits := planRepo(t)
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	if code := runMain(t.Context(), []string{"plan", "--version", "0.2.0", "--commit", commits["rc"], "--main", commits["rc"]}, &out, &errOut, execRun); code != 0 {
		t.Errorf("exit %d, stderr %q; want exit 0 for the newest commit of --main", code, errOut.String())
	}
	errOut.Reset()
	want := "commit " + commits["later"] + " is not on " + commits["rc"]
	if code := runMain(t.Context(), []string{"plan", "--version", "0.2.0", "--commit", commits["later"], "--main", commits["rc"]}, &out, &errOut, execRun); code != 1 || !strings.Contains(errOut.String(), want) {
		t.Errorf("exit %d, stderr %q; want exit 1 and %q", code, errOut.String(), want)
	}
}

// Criterion 3: a tag named like the main branch, which any writer may
// push, does not stand in for it.
func TestPlanMainIgnoresATagOfTheSameName(t *testing.T) {
	dir, commits := planRepo(t)
	fixtureGit(t, dir, "tag", "origin/main", commits["rc"])
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	if code := runMain(t.Context(), []string{"plan", "--version", "0.2.0", "--commit", commits["later"]}, &out, &errOut, execRun); code != 0 {
		t.Errorf("exit %d, stderr %q; want exit 0 for the newest commit of the main branch", code, errOut.String())
	}
}

// Criterion 3: a release after another holds what that one held, even
// if main were rewritten without it.
func TestPlanRefusesAMainWithoutTheNewestRelease(t *testing.T) {
	dir, commits := planRepo(t)
	// A pre-release, so the newest release is not the one the notes
	// start after.
	fixtureGit(t, dir, "tag", "cli/v0.3.0-rc.1", commits["side"])
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code := runMain(t.Context(), []string{"plan", "--version", "0.4.0", "--commit", "main"}, &out, &errOut, execRun)
	want := "commit " + commits["later"] + " does not hold cli/v0.3.0-rc.1, the newest CLI release"
	if code != 1 || out.Len() > 0 || !strings.Contains(errOut.String(), want) {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 1, no stdout, stderr containing %q", code, out.String(), errOut.String(), want)
	}
}

// Criterion 16: notes runs after plan, when main may have moved on,
// so it does not need the newest commit of main.
func TestNotesAfterMainMoved(t *testing.T) {
	dir, commits := planRepo(t)
	t.Chdir(dir)
	run := func(ctx context.Context, c command) ([]byte, error) {
		if c.name == "git-cliff" {
			return []byte("### Features\n\n- A change\n"), nil
		}
		return execRun(ctx, c)
	}
	var out, errOut bytes.Buffer
	if code := runMain(t.Context(), []string{"notes", "--version", "0.2.0", "--commit", commits["rc"]}, &out, &errOut, run); code != 0 || !strings.Contains(out.String(), "- A change") {
		t.Errorf("exit %d, stdout %q, stderr %q; want exit 0 and the notes", code, out.String(), errOut.String())
	}
}

// Criterion 14: a later release does not keep a release whose tag
// exists from being finished.
func TestPlanFinishesAfterALaterRelease(t *testing.T) {
	dir, commits := planRepo(t)
	fixtureGit(t, dir, "tag", "cli/v0.2.0", commits["later"])
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code := runMain(t.Context(), []string{"plan", "--version", "0.2.0-rc.1", "--commit", commits["rc"]}, &out, &errOut, execRun)
	if code != 0 || !strings.Contains(out.String(), "\nexists=true\n") || !strings.Contains(out.String(), "\nprevious=cli/v0.1.0\n") {
		t.Errorf("exit %d, stdout:\n%s\nstderr: %s\nwant exit 0, exists=true and previous=cli/v0.1.0", code, out.String(), errOut.String())
	}
}

// Criterion 3: a version whose tag exists still needs the newest
// release below it.
func TestPlanFinishingNeedsTheNewestReleaseBelow(t *testing.T) {
	dir, commits := planRepo(t)
	fixtureGit(t, dir, "tag", "cli/v0.1.5", commits["side"])
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	code := runMain(t.Context(), []string{"plan", "--version", "0.2.0-rc.1", "--commit", commits["rc"]}, &out, &errOut, execRun)
	if want := "does not hold cli/v0.1.5"; code != 1 || !strings.Contains(errOut.String(), want) {
		t.Errorf("exit %d, stderr %q; want exit 1 and %q", code, errOut.String(), want)
	}
}

// Criterion 16: the first release, and the first final release after
// pre-releases, start from no release.
func TestPlanFirstRelease(t *testing.T) {
	for _, tags := range [][]string{nil, {"cli/v0.1.0-rc.1"}} {
		dir := mainRepo(t)
		for _, tag := range tags {
			fixtureGit(t, dir, "tag", tag)
		}
		fixtureGit(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: more")
		fixtureGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
		t.Chdir(dir)
		var out, errOut bytes.Buffer
		if code := runMain(t.Context(), []string{"plan", "--version", "0.1.0", "--commit", "HEAD"}, &out, &errOut, execRun); code != 0 {
			t.Fatalf("%q: exit %d: %s", tags, code, errOut.String())
		}
		if !strings.Contains(out.String(), "\nprevious=\n") {
			t.Errorf("%q: stdout:\n%s\nwant an empty previous", tags, out.String())
		}
	}
}

// Criteria 3 and 16: releases are ordered as SemVer orders them, not by
// name, where cli/v0.10.0 sorts before cli/v0.9.0.
func TestPlanOrdersBySemVer(t *testing.T) {
	dir := mainRepo(t)
	fixtureGit(t, dir, "tag", "cli/v0.9.0")
	fixtureGit(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: more")
	fixtureGit(t, dir, "tag", "cli/v0.10.0")
	fixtureGit(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: newest")
	fixtureGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	if code := runMain(t.Context(), []string{"plan", "--version", "0.11.0", "--commit", "HEAD"}, &out, &errOut, execRun); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "\nprevious=cli/v0.10.0\n") {
		t.Errorf("stdout:\n%s\nwant previous=cli/v0.10.0", out.String())
	}

	// The newest release on a commit main does not hold.
	dir = mainRepo(t)
	fixtureGit(t, dir, "checkout", "-q", "-b", "side")
	fixtureGit(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: side")
	fixtureGit(t, dir, "tag", "cli/v0.10.0")
	fixtureGit(t, dir, "checkout", "-q", "main")
	fixtureGit(t, dir, "tag", "cli/v0.9.0")
	fixtureGit(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: newest")
	fixtureGit(t, dir, "update-ref", "refs/remotes/origin/main", "HEAD")
	t.Chdir(dir)
	out.Reset()
	errOut.Reset()
	if code := runMain(t.Context(), []string{"plan", "--version", "0.11.0", "--commit", "HEAD"}, &out, &errOut, execRun); code != 1 || !strings.Contains(errOut.String(), "does not hold cli/v0.10.0") {
		t.Errorf("exit %d, stderr %q; want exit 1 naming cli/v0.10.0", code, errOut.String())
	}
}

// mainRepo makes a repository with one commit on main.
func mainRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	fixtureGit(t, dir, "init", "-q", "-b", "main")
	fixtureGit(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: start")
	return dir
}

func fixtureGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	fixed := []string{
		"-c", "user.name=Acme", "-c", "user.email=release@example.com", "-c", "commit.gpgsign=false",
		"-c", "tag.gpgSign=false", "-c", "core.hooksPath=" + os.DevNull,
	}
	cmd := exec.CommandContext(t.Context(), "git", append(fixed, args...)...)
	cmd.Dir = dir
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, data)
	}
	return string(data)
}
