package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	cechversion "github.com/TrialAndTemper/cech/cli/internal/version"
)

// fakeTools stands in for git, go, go-licenses and the built cech in a
// repository at root: go build writes a binary that names its target,
// the binary prints the version its build stamped through
// version.StampVar, or the dev version, and go-licenses saves one
// licence, plus one for Windows only.
type fakeTools struct {
	t      *testing.T
	root   string
	status string
	cmds   []command
	// stamps maps each binary built to the version it was stamped with.
	stamps map[string]string
}

func (f *fakeTools) run(_ context.Context, c command) ([]byte, error) {
	f.cmds = append(f.cmds, c)
	arg := func(flag string) string {
		i := slices.Index(c.args, flag)
		if i < 0 || i+1 >= len(c.args) {
			f.t.Fatalf("%s has no %s", c, flag)
		}
		return c.args[i+1]
	}
	switch {
	case c.name == "git" && c.args[0] == "rev-parse":
		return []byte(f.root + "\n"), nil
	case c.name == "git" && c.args[0] == "status":
		if want := []string{"status", "--porcelain", "--untracked-files=all"}; !slices.Equal(c.args, want) {
			f.t.Errorf("git %q; want git %q", c.args, want)
		}
		return []byte(f.status), nil
	case c.name == "git" && c.args[0] == "log":
		if want := []string{"log", "-1", "--format=%ct", "HEAD"}; !slices.Equal(c.args, want) {
			f.t.Errorf("git %q; want git %q", c.args, want)
		}
		return []byte("1796724000\n"), nil
	case c.name == "go" && c.args[0] == "env":
		if want := []string{"env", "GOROOT", "GOVERSION"}; !slices.Equal(c.args, want) {
			f.t.Errorf("go %q; want go %q", c.args, want)
		}
		goroot := f.t.TempDir()
		for _, name := range []string{"LICENSE", "PATENTS"} {
			if err := os.WriteFile(filepath.Join(goroot, name), []byte("Go "+name+"\n"), 0o600); err != nil {
				return nil, err
			}
		}
		return []byte(goroot + "\n" + fakeGo + "\n"), nil
	case c.name == "go" && c.args[0] == "build":
		out := arg("-o")
		if err := os.MkdirAll(filepath.Dir(out), 0o750); err != nil {
			return nil, err
		}
		for _, a := range c.args {
			if _, stamp, ok := strings.Cut(a, " -X "+cechversion.StampVar+"="); ok {
				if f.stamps == nil {
					f.stamps = map[string]string{}
				}
				f.stamps[out] = stamp
			}
		}
		return nil, os.WriteFile(out, []byte("binary for "+envValue(c.env, "GOOS")), 0o600)
	case c.name == "go-licenses":
		save := arg("--save_path")
		mods := []string{"example.com/mod"}
		if envValue(c.env, "GOOS") == "windows" {
			mods = append(mods, "example.com/windows-only")
		}
		for _, mod := range mods {
			dir := filepath.Join(save, filepath.FromSlash(mod))
			if err := os.MkdirAll(dir, 0o750); err != nil {
				return nil, err
			}
			if err := os.WriteFile(filepath.Join(dir, "LICENSE"), []byte(mod+" licence\n"), 0o600); err != nil {
				return nil, err
			}
		}
		return nil, nil
	case len(c.args) == 1 && c.args[0] == "version":
		stamp, ok := f.stamps[c.name]
		if !ok {
			stamp = cechversion.Dev
		}
		return []byte("cech " + stamp + "\n"), nil
	}
	f.t.Fatalf("unexpected command %s", c)
	return nil, errors.New("unexpected")
}

// fakeGo is the version the fake go env prints, whose notices buildRepo
// writes.
const fakeGo = "go1.99.0"

func envValue(env []string, name string) string {
	for _, kv := range env {
		if v, ok := strings.CutPrefix(kv, name+"="); ok {
			return v
		}
	}
	return "<unset>"
}

func buildRepo(t *testing.T) string {
	t.Helper()
	// build runs the binary for this machine, so it refuses on any
	// other; every runner and usual machine is a target.
	if !slices.ContainsFunc(targets, isHost) {
		t.Skipf("%s/%s is not a release target", runtime.GOOS, runtime.GOARCH)
	}
	root := t.TempDir()
	notices := filepath.Join("cli", filepath.FromSlash(goNoticesDir), fakeGo+".txt")
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(notices)), 0o750); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"LICENSE", "NOTICE", notices} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(filepath.Base(name)+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// Criteria 7, 8 and 9.
func TestBuild(t *testing.T) {
	root := buildRepo(t)
	tools := &fakeTools{t: t, root: root}
	var out, errOut bytes.Buffer
	if code := runMain(t.Context(), []string{"build", "--version", "1.2.0-rc.1"}, &out, &errOut, tools.run); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	names := []string{
		"SHA256SUMS",
		"cech_1.2.0-rc.1_darwin_amd64.tar.gz", "cech_1.2.0-rc.1_darwin_arm64.tar.gz",
		"cech_1.2.0-rc.1_linux_amd64.tar.gz", "cech_1.2.0-rc.1_linux_arm64.tar.gz",
		"cech_1.2.0-rc.1_windows_amd64.zip", "cech_1.2.0-rc.1_windows_arm64.zip",
	}
	if got, want := out.String(), strings.Join(names, "\n")+"\n"; got != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", got, want)
	}

	// The output folder defaults to dist at the repository root, and
	// SHA256SUMS holds every archive's checksum.
	dist := filepath.Join(root, "dist")
	sums, err := os.ReadFile(filepath.Join(dist, "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	var want strings.Builder
	for _, name := range names[1:] {
		data, err := os.ReadFile(filepath.Join(dist, name))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(&want, "%x  %s\n", sha256.Sum256(data), name)
	}
	if string(sums) != want.String() {
		t.Errorf("SHA256SUMS:\n%s\nwant:\n%s", sums, want.String())
	}

	// Each target is built and its licences saved with the settings
	// that make the build depend only on the commit.
	stamp := "-ldflags=-s -w -X " + cechversion.StampVar + "=1.2.0-rc.1"
	var built, saved []string
	for _, c := range tools.cmds {
		if c.name != "go" && c.name != "go-licenses" {
			continue
		}
		if c.name == "go" && c.args[0] == "env" {
			if !slices.Contains(c.env, "GOTOOLCHAIN=local") || !slices.Contains(c.env, "GOENV=off") {
				t.Errorf("%s: want the local toolchain, which builds, and no go env file", c)
			}
			continue
		}
		if c.dir != filepath.Join(root, "cli") {
			t.Errorf("%s runs in %s; want cli/", c, c.dir)
		}
		for _, kv := range []string{"CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOWORK=off", "GOENV=off", "GOFLAGS=", "GOAMD64=", "GOARM64=", "GOEXPERIMENT=", "GOFIPS140="} {
			if !slices.Contains(c.env, kv) {
				t.Errorf("%s: environment %q lacks %s", c, c.env, kv)
			}
		}
		target := envValue(c.env, "GOOS") + "/" + envValue(c.env, "GOARCH")
		switch c.name {
		case "go":
			built = append(built, target)
			for _, a := range []string{"-trimpath", "-buildvcs=false", stamp, "./cmd/cech"} {
				if !slices.Contains(c.args, a) {
					t.Errorf("%s lacks %s", c, a)
				}
			}
		case "go-licenses":
			saved = append(saved, target)
			if !slices.Contains(c.args, "./cmd/cech") || !slices.Contains(c.args, "github.com/TrialAndTemper/cech/cli") {
				t.Errorf("%s: want ./cmd/cech, ignoring the module itself", c)
			}
		}
	}
	if want := []string{"linux/amd64", "linux/arm64", "darwin/amd64", "darwin/arm64", "windows/amd64", "windows/arm64"}; !slices.Equal(built, want) {
		t.Errorf("built %q; want %q", built, want)
	}
	if !slices.Equal(saved, built) {
		t.Errorf("saved licences for %q; want %q", saved, built)
	}
	// The binary this machine can run is run once, to check its stamp.
	var ran int
	for _, c := range tools.cmds {
		if len(c.args) == 1 && c.args[0] == "version" {
			ran++
		}
	}
	if ran != 1 {
		t.Errorf("ran cech version %d times; want once", ran)
	}

	// Each archive holds its target's binary, Go's licence, patent grant
	// and the notices for the Go that builds, the licences of the modules
	// built for its system, and CECH's licence and notices.
	linux := map[string]string{
		"cech": "binary for linux", "LICENSE": "LICENSE\n", "NOTICE": "NOTICE\n",
		"licences/go/LICENSE":              "Go LICENSE\n",
		"licences/go/PATENTS":              "Go PATENTS\n",
		"licences/go/NOTICE":               fakeGo + ".txt\n",
		"licences/example.com/mod/LICENSE": "example.com/mod licence\n",
	}
	windows := map[string]string{
		"cech.exe": "binary for windows", "LICENSE": "LICENSE\n", "NOTICE": "NOTICE\n",
		"licences/go/LICENSE":                       "Go LICENSE\n",
		"licences/go/PATENTS":                       "Go PATENTS\n",
		"licences/go/NOTICE":                        fakeGo + ".txt\n",
		"licences/example.com/mod/LICENSE":          "example.com/mod licence\n",
		"licences/example.com/windows-only/LICENSE": "example.com/windows-only licence\n",
	}
	if got := tarFiles(t, filepath.Join(dist, "cech_1.2.0-rc.1_linux_arm64.tar.gz")); !mapsEqual(got, linux) {
		t.Errorf("linux archive holds %q", got)
	}
	if got := zipFiles(t, filepath.Join(dist, "cech_1.2.0-rc.1_windows_amd64.zip")); !mapsEqual(got, windows) {
		t.Errorf("windows archive holds %q", got)
	}

	// Every entry has the commit's time, from the fake git log, and
	// only the binary and the folders can be run or entered.
	when := time.Unix(1796724000, 0)
	for _, name := range names[1:] {
		headers := archiveHeaders(t, filepath.Join(dist, name))
		for _, dir := range []string{"licences/", "licences/go/", "licences/example.com/mod/"} {
			if _, ok := headers[dir]; !ok {
				t.Errorf("%s has no folder entry %s", name, dir)
			}
		}
		for file, h := range headers {
			mode := fs.FileMode(0o644)
			if file == "cech" || file == "cech.exe" || strings.HasSuffix(file, "/") {
				mode = 0o755
			}
			if h.mode != mode || !h.mtime.Equal(when) {
				t.Errorf("%s: %s has mode %v and time %v; want %v and %v", name, file, h.mode, h.mtime, mode, when)
			}
		}
	}
}

// Criterion 10.
func TestBuildRefuses(t *testing.T) {
	t.Run("a working tree with changes", func(t *testing.T) {
		root := buildRepo(t)
		tools := &fakeTools{t: t, root: root, status: "?? stray.go\n"}
		var out, errOut bytes.Buffer
		code := runMain(t.Context(), []string{"build", "--version", "1.2.0"}, &out, &errOut, tools.run)
		if code != 1 || !strings.Contains(errOut.String(), "the working tree has changes") {
			t.Errorf("exit %d, stderr %q; want exit 1 naming the changes", code, errOut.String())
		}
		if _, err := os.Stat(filepath.Join(root, "dist")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("dist exists after a refusal: %v", err)
		}
	})
	t.Run("an output folder that is not empty", func(t *testing.T) {
		root := buildRepo(t)
		out := filepath.Join(t.TempDir(), "out")
		if err := os.MkdirAll(out, 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(out, "old.zip"), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		tools := &fakeTools{t: t, root: root}
		var stdout, errOut bytes.Buffer
		code := runMain(t.Context(), []string{"build", "--version", "1.2.0", "--out", out}, &stdout, &errOut, tools.run)
		if code != 1 || !strings.Contains(errOut.String(), "is not empty") {
			t.Errorf("exit %d, stderr %q; want exit 1 naming the folder", code, errOut.String())
		}
		if left, _ := os.ReadDir(out); len(left) != 1 || left[0].Name() != "old.zip" {
			t.Errorf("the folder holds %v after a refusal; want only old.zip", left)
		}
	})
	// Criterion 8: a Go upgrade needs its notices first.
	t.Run("a Go with no notices", func(t *testing.T) {
		root := buildRepo(t)
		if err := os.RemoveAll(filepath.Join(root, "cli", filepath.FromSlash(goNoticesDir))); err != nil {
			t.Fatal(err)
		}
		tools := &fakeTools{t: t, root: root}
		var out, errOut bytes.Buffer
		code := runMain(t.Context(), []string{"build", "--version", "1.2.0"}, &out, &errOut, tools.run)
		if want := "has no notices for " + fakeGo; code != 1 || !strings.Contains(errOut.String(), want) {
			t.Errorf("exit %d, stderr %q; want exit 1 containing %q", code, errOut.String(), want)
		}
		if _, err := os.Stat(filepath.Join(root, "dist")); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("dist exists after a refusal: %v", err)
		}
	})
	// Criterion 7: a stamp the linker ignores leaves the dev version.
	t.Run("a binary that does not print the version", func(t *testing.T) {
		root := buildRepo(t)
		tools := &fakeTools{t: t, root: root}
		run := func(ctx context.Context, c command) ([]byte, error) {
			if c.name == "go" {
				c.args = slices.DeleteFunc(slices.Clone(c.args), func(a string) bool { return strings.HasPrefix(a, "-ldflags=") })
			}
			return tools.run(ctx, c)
		}
		var out, errOut bytes.Buffer
		code := runMain(t.Context(), []string{"build", "--version", "1.2.0"}, &out, &errOut, run)
		if want := `prints "cech 0.0.0-dev", not "cech 1.2.0"`; code != 1 || !strings.Contains(errOut.String(), want) {
			t.Errorf("exit %d, stderr %q; want exit 1 containing %q", code, errOut.String(), want)
		}
	})
}

// Criterion 11: --expect fails a build whose SHA256SUMS differs from
// another build's, naming the lines that differ.
func TestBuildExpect(t *testing.T) {
	root := buildRepo(t)
	tools := &fakeTools{t: t, root: root}
	var out, errOut bytes.Buffer
	if code := runMain(t.Context(), []string{"build", "--version", "1.2.0", "--out", "first"}, &out, &errOut, tools.run); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	sums := filepath.Join(root, "first", "SHA256SUMS")
	out.Reset()
	// A relative path is read from the repository root, as --out is,
	// not from the folder the program runs in.
	if code := runMain(t.Context(), []string{"build", "--version", "1.2.0", "--out", "same", "--expect", "first/SHA256SUMS"}, &out, &errOut, tools.run); code != 0 {
		t.Errorf("a second build with the same sums: exit %d: %s", code, errOut.String())
	}

	data, err := os.ReadFile(sums)
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(data), "\n")
	other := filepath.Join(t.TempDir(), "SHA256SUMS")
	changed := strings.Replace(string(data), first[:4], "ffff", 1)
	if err := os.WriteFile(other, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	code := runMain(t.Context(), []string{"build", "--version", "1.2.0", "--out", "differs", "--expect", other}, &out, &errOut, tools.run)
	changedFirst, _, _ := strings.Cut(changed, "\n")
	if code != 1 || !strings.Contains(errOut.String(), "not reproducible") ||
		!strings.Contains(errOut.String(), "- "+changedFirst) || !strings.Contains(errOut.String(), "+ "+first) {
		t.Errorf("exit %d, stderr %q; want exit 1 naming both versions of the line", code, errOut.String())
	}

	crlf := filepath.Join(t.TempDir(), "SHA256SUMS")
	if err := os.WriteFile(crlf, []byte(strings.ReplaceAll(string(data), "\n", "\r\n")), 0o600); err != nil {
		t.Fatal(err)
	}
	errOut.Reset()
	code = runMain(t.Context(), []string{"build", "--version", "1.2.0", "--out", "crlf", "--expect", crlf}, &out, &errOut, tools.run)
	if code != 1 || !strings.Contains(errOut.String(), "spaces or line endings") {
		t.Errorf("exit %d, stderr %q; want exit 1 saying only spaces or line endings differ", code, errOut.String())
	}
}

func tarFiles(t *testing.T, path string) map[string]string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return files
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			data, err := io.ReadAll(tr)
			if err != nil {
				t.Fatal(err)
			}
			files[h.Name] = string(data)
		}
	}
}

type header struct {
	mode  fs.FileMode
	mtime time.Time
}

// archiveHeaders returns the permissions and time of each entry in the
// tar.gz or zip archive at path.
func archiveHeaders(t *testing.T, path string) map[string]header {
	t.Helper()
	headers := map[string]header{}
	if strings.HasSuffix(path, ".zip") {
		zr, err := zip.OpenReader(path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = zr.Close() }()
		for _, f := range zr.File {
			headers[f.Name] = header{f.Mode().Perm(), f.Modified}
		}
		return headers
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	gz, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return headers
		}
		if err != nil {
			t.Fatal(err)
		}
		headers[h.Name] = header{fs.FileMode(h.Mode).Perm(), h.ModTime}
	}
}

func zipFiles(t *testing.T, path string) map[string]string {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zr.Close() }()
	files := map[string]string{}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		r, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(r)
		_ = r.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = string(data)
	}
	return files
}

func mapsEqual(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// Criterion 8: the Go that runs the tests, the one mise.toml pins, has
// notices, so a Go upgrade fails in CI rather than at release, and they
// link only to that Go's sources, so a copy of the last version's file
// that nobody reviewed fails too.
func TestGoNoticesForThisGo(t *testing.T) {
	name := filepath.Join("go-notices", runtime.Version()+".txt")
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatalf("%v; review the third-party code that %s builds into cech and add its notices, as CONTRIBUTING.md says", err, runtime.Version())
	}
	links := regexp.MustCompile(`/golang/go/blob/([^/]+)/`).FindAllStringSubmatch(string(data), -1)
	if len(links) == 0 {
		t.Errorf("%s links to no Go source", name)
	}
	for _, l := range links {
		if l[1] != runtime.Version() {
			t.Errorf("%s links to the sources of %s", name, l[1])
		}
	}
}

// The licence gate checks the modules of every release target, so
// scripts/check-go lists the same targets as targets.
func TestLicenceCheckTargets(t *testing.T) {
	script, err := os.ReadFile(filepath.Join("..", "..", "..", "scripts", "check-go"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^RELEASE_TARGETS='([^']*)'$`).FindSubmatch(script)
	if m == nil {
		t.Fatal("scripts/check-go sets no RELEASE_TARGETS")
	}
	var want []string
	for _, tg := range targets {
		want = append(want, tg.goos+"/"+tg.goarch)
	}
	if got := strings.Fields(string(m[1])); !slices.Equal(got, want) {
		t.Errorf("scripts/check-go checks licences for %q; want the release targets %q", got, want)
	}
}
