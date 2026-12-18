package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	cechversion "github.com/TrialAndTemper/cech/cli/internal/version"
)

// target is one operating system and architecture a release builds for.
type target struct {
	goos, goarch string
}

// targets are the systems a release builds for: Linux, macOS and Windows
// on amd64 and arm64 (ADR 26 item 3).
var targets = []target{
	{"linux", "amd64"},
	{"linux", "arm64"},
	{"darwin", "amd64"},
	{"darwin", "arm64"},
	{"windows", "amd64"},
	{"windows", "arm64"},
}

// binary returns the name of cech's executable on t.
func (t target) binary() string {
	if t.goos == "windows" {
		return "cech.exe"
	}
	return "cech"
}

// archive returns the name of v's archive for t, such as
// cech_1.2.0_linux_amd64.tar.gz; Windows gets a zip.
func (t target) archive(v version) string {
	ext := ".tar.gz"
	if t.goos == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("cech_%s_%s_%s%s", v, t.goos, t.goarch, ext)
}

// env returns the environment that builds for t. With the flags that
// buildTarget passes, only what is set here, the Go on PATH, which mise
// run makes mise's pin, and the files of the commit decide the output:
// cgo is off, and no go.work, go env file, GOFLAGS,
// experiment, FIPS or microarchitecture setting of the machine applies.
func (t target) env() []string {
	return []string{
		"CGO_ENABLED=0",
		"GOOS=" + t.goos,
		"GOARCH=" + t.goarch,
		"GOTOOLCHAIN=local",
		"GOWORK=off",
		"GOENV=off",
		"GOFLAGS=",
		"GOAMD64=",
		"GOARM64=",
		"GOEXPERIMENT=",
		"GOFIPS140=",
	}
}

const (
	// mainPackage is the package of the cech command, relative to cli/.
	mainPackage = "./cmd/cech"
	// modulePath is the CLI's module, whose own licence is the root
	// LICENSE rather than one go-licenses can find (ADR 15 item 1).
	modulePath = "github.com/TrialAndTemper/cech/cli"
	// licenceDir holds the third-party licences in each archive.
	licenceDir = "licences/"
	// goNoticesDir holds, relative to cli/, a file per Go version with
	// the notices of the third-party code in its standard library and
	// runtime, such as go1.27.5.txt.
	goNoticesDir = "internal/release/go-notices"
	// sumsFile names the checksum file.
	sumsFile = "SHA256SUMS"
)

// build writes the release archives for v and their SHA256SUMS to out,
// built from the commit checked out at the repository root, and prints
// the name of each file it wrote. With expect set, it then fails unless
// its SHA256SUMS has the same bytes as the file expect names, the sums
// of another build of the same commit. A relative out or expect is
// read from the repository root.
func (p *program) build(ctx context.Context, versionArg, out, expect string) error {
	v, err := parseVersion(versionArg)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(targets, isHost) {
		return fmt.Errorf("%s/%s is not a release target, so the built cech cannot be run to check its version; build on Linux, macOS or Windows on amd64 or arm64", runtime.GOOS, runtime.GOARCH)
	}
	if err = p.requireClean(ctx); err != nil {
		return err
	}
	mtime, err := p.commitTime(ctx)
	if err != nil {
		return err
	}
	if !filepath.IsAbs(out) {
		out = filepath.Join(p.root, out)
	}
	if expect != "" && !filepath.IsAbs(expect) {
		expect = filepath.Join(p.root, expect)
	}
	common, err := p.rootFiles("LICENSE", "NOTICE")
	if err != nil {
		return err
	}
	goFiles, err := p.goFiles(ctx)
	if err != nil {
		return err
	}
	common = append(common, goFiles...)
	if err = emptyDir(out); err != nil {
		return err
	}
	work, err := os.MkdirTemp("", "cech-release-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(work) }()

	files := map[string][]byte{}
	for _, t := range targets {
		name := t.archive(v)
		data, buildErr := p.buildTarget(ctx, t, v, filepath.Join(work, t.goos+"_"+t.goarch), common, mtime)
		if buildErr != nil {
			return fmt.Errorf("%s: %w", name, buildErr)
		}
		files[name] = data
	}
	files[sumsFile] = checksums(files)
	for _, name := range slices.Sorted(maps.Keys(files)) {
		// Release files are public, and the folder is the one the
		// maintainer named.
		if err = os.WriteFile(filepath.Join(out, name), files[name], 0o644); err != nil { //nolint:gosec // see above
			return err
		}
		if _, err = fmt.Fprintln(p.stdout, name); err != nil {
			return err
		}
	}
	if expect != "" {
		return sameSums(files[sumsFile], expect)
	}
	return nil
}

// sumLines splits a SHA256SUMS into lines without their spaces at
// either end or carriage returns, so a diff names only lines whose
// content differs.
func sumLines(data []byte) []string {
	var lines []string
	for line := range strings.Lines(string(data)) {
		lines = append(lines, strings.TrimSpace(line))
	}
	return lines
}

// isHost reports whether t is the system this program runs on.
func isHost(t target) bool { return t.goos == runtime.GOOS && t.goarch == runtime.GOARCH }

// sameSums fails unless sums has the same bytes as the file at path,
// naming each line that only one of them has.
func sameSums(sums []byte, path string) error {
	want, err := os.ReadFile(path) //nolint:gosec // the file the maintainer or the workflow named
	if err != nil {
		return err
	}
	if bytes.Equal(sums, want) {
		return nil
	}
	got, exp := sumLines(sums), sumLines(want)
	var diff []string
	for _, line := range exp {
		if !slices.Contains(got, line) {
			diff = append(diff, "- "+line)
		}
	}
	for _, line := range got {
		if !slices.Contains(exp, line) {
			diff = append(diff, "+ "+line)
		}
	}
	if len(diff) == 0 {
		diff = append(diff, "the lines are the same, so the files differ in spaces or line endings")
	}
	return fmt.Errorf("these archives differ from the build that wrote %s, so the build is not reproducible:\n%s", path, strings.Join(diff, "\n"))
}

// requireClean fails if the checkout has changes or untracked files, so
// a release holds only what a commit holds. Ignored files, such as a
// local mise setting, are not checked.
func (p *program) requireClean(ctx context.Context) error {
	status, err := p.run(ctx, command{dir: p.root, name: "git", args: []string{"status", "--porcelain", "--untracked-files=all"}})
	if err != nil {
		return err
	}
	if len(status) > 0 {
		return errors.New("the working tree has changes or untracked files; a release builds only a commit")
	}
	return nil
}

// rootFiles returns the named files at the repository root as archive
// entries.
func (p *program) rootFiles(names ...string) ([]entry, error) {
	entries := make([]entry, 0, len(names))
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(p.root, name)) //nolint:gosec // fixed names at the repository root
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry{name: name, data: data})
	}
	return entries, nil
}

// goFiles returns Go's licence, patent grant and notices as archive
// entries: the standard library and runtime are built into every
// binary, and go-licenses leaves them out. The notices of the
// third-party code in them are reviewed for each Go version and kept in
// goNoticesDir, so a Go upgrade fails here until its notices are added.
func (p *program) goFiles(ctx context.Context) ([]entry, error) {
	// The local toolchain is the one that builds; see target.env.
	out, err := p.run(ctx, command{dir: p.cli, env: []string{"GOTOOLCHAIN=local", "GOENV=off"}, name: "go", args: []string{"env", "GOROOT", "GOVERSION"}})
	if err != nil {
		return nil, err
	}
	goroot, goversion, ok := strings.Cut(strings.TrimSpace(string(out)), "\n")
	if !ok {
		return nil, fmt.Errorf("go env printed %q for GOROOT and GOVERSION", out)
	}
	goroot, goversion = strings.TrimSpace(goroot), strings.TrimSpace(goversion)
	notices, err := os.ReadFile(filepath.Join(p.cli, filepath.FromSlash(goNoticesDir), goversion+".txt")) //nolint:gosec // a file of the tree, named by the Go version
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("cli/%s has no notices for %s; review the third-party code it builds into cech and add %s.txt, as CONTRIBUTING.md says", goNoticesDir, goversion, goversion)
	}
	if err != nil {
		return nil, err
	}
	entries := []entry{{name: licenceDir + "go/"}}
	for _, name := range []string{"LICENSE", "PATENTS"} {
		data, err := os.ReadFile(filepath.Join(goroot, name)) //nolint:gosec // fixed names in the Go that builds
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry{name: licenceDir + "go/" + name, data: data})
	}
	return append(entries, entry{name: licenceDir + "go/NOTICE", data: notices}), nil
}

// buildTarget builds cech for t in dir, saves the licences of the
// modules built into it, and returns the archive's bytes.
func (p *program) buildTarget(ctx context.Context, t target, v version, dir string, common []entry, mtime time.Time) ([]byte, error) {
	bin := filepath.Join(dir, t.binary())
	ldflags := "-s -w -X " + cechversion.StampVar + "=" + v.String()
	if _, err := p.run(ctx, command{dir: p.cli, env: t.env(), name: "go", args: []string{
		"build", "-trimpath", "-buildvcs=false", "-ldflags=" + ldflags, "-o", bin, mainPackage,
	}}); err != nil {
		return nil, err
	}
	// go build ignores a -X name that does not exist, so a moved
	// version variable would ship as 0.0.0-dev: run the binary this
	// machine can run and check what it prints.
	if isHost(t) {
		got, err := p.run(ctx, command{dir: dir, name: bin, args: []string{"version"}})
		if err != nil {
			return nil, err
		}
		if want := "cech " + v.String(); strings.TrimSpace(string(got)) != want {
			return nil, fmt.Errorf("the built cech's version command prints %q, not %q", strings.TrimSpace(string(got)), want)
		}
	}
	licences := filepath.Join(dir, "licences")
	if _, err := p.run(ctx, command{dir: p.cli, env: t.env(), name: "go-licenses", args: []string{
		"save", mainPackage, "--save_path", licences, "--ignore", modulePath,
	}}); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(bin) //nolint:gosec // the binary go build just wrote
	if err != nil {
		return nil, err
	}
	entries := append([]entry{{name: t.binary(), exec: true, data: data}}, common...)
	saved, err := readTree(licences, licenceDir)
	if err != nil {
		return nil, err
	}
	entries = append(entries, saved...)

	var b bytes.Buffer
	if t.goos == "windows" {
		err = writeZip(&b, entries, mtime)
	} else {
		err = writeTarGz(&b, entries, mtime)
	}
	return b.Bytes(), err
}

// readTree returns the folders and files under root as entries named
// prefix plus their slash-separated path, prefix itself included.
func readTree(root, prefix string) ([]entry, error) {
	var entries []entry
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		name := prefix
		if rel != "." {
			name += filepath.ToSlash(rel)
		}
		switch {
		case d.IsDir():
			if rel != "." {
				name += "/"
			}
			entries = append(entries, entry{name: name})
		case d.Type().IsRegular():
			data, err := os.ReadFile(path) //nolint:gosec // a file go-licenses just saved
			if err != nil {
				return err
			}
			entries = append(entries, entry{name: name, data: data})
		default:
			return fmt.Errorf("%s is neither a file nor a folder", path)
		}
		return nil
	})
	return entries, err
}

// commitTime returns the committer time of HEAD, which every archive
// entry gets, so two builds of one commit give the same bytes.
func (p *program) commitTime(ctx context.Context) (time.Time, error) {
	out, err := p.run(ctx, command{dir: p.root, name: "git", args: []string{"log", "-1", "--format=%ct", "HEAD"}})
	if err != nil {
		return time.Time{}, err
	}
	sec, err := strconv.ParseInt(strings.TrimSpace(string(out)), 10, 64)
	if err != nil {
		return time.Time{}, fmt.Errorf("git log printed %q for the commit time", out)
	}
	return time.Unix(sec, 0).UTC(), nil
}

// emptyDir makes dir if it is missing, and fails if it holds anything,
// so a release folder never mixes in files of an earlier build.
func emptyDir(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil { //nolint:gosec // the folder the maintainer named
		return err
	}
	f, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	if len(f) > 0 {
		return fmt.Errorf("%s is not empty; remove it or choose another folder", dir)
	}
	return nil
}
