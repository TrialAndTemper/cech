package app

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/TrialAndTemper/cech/cli/internal/harness/claudecode"
	"github.com/TrialAndTemper/cech/cli/internal/harness/codex"
	"github.com/TrialAndTemper/cech/cli/internal/projectconfig"
	"github.com/TrialAndTemper/cech/cli/internal/projectinit"
)

func TestInitSelectsAndRendersRelease(t *testing.T) {
	sourceDir, commits := releaseFixture(t,
		"v0.9.9:acme-0-9-9", "v0.10.0:acme-0-10-0", "v1.0.0-rc.1:acme-1-0-0-rc-1")
	source := fileURL(sourceDir)
	// Use the default URL through the machine's Git rewrite configuration.
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url."+source+".insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", projectinit.DefaultSource)
	trace := filepath.Join(t.TempDir(), "packets")
	t.Setenv("GIT_TRACE_PACKET", trace)

	project := t.TempDir()
	claude := "{\r\n\t\"permissions\" : { \"deny\": [ \"something\" ] },\r\n" +
		"\t\"enabledPlugins\": { \"other@acme-tools\": true },\r\n\t\"extraKnownMarketplaces\": { \"other\": {} }\r\n}\r\n"
	codexSettings := "# keep the comment\r\nmodel = 'example' # inline comment\r\n\r\n" +
		"['plugins'.'old@acme-tools'] # another marketplace\r\nenabled= true\r\n"
	putInitFile(t, project, claudecode.SettingsPath, claude)
	putInitFile(t, project, codex.SettingsPath, codexSettings)

	wantOriginal := readTree(t, project)
	code, out, stderr := runIn(t, "init", "-C", project, "--dry-run")
	if code != ExitOK || stderr != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
	checkGolden(t, "init-dry-run.golden", []byte(out))
	if got := readTree(t, project); !reflect.DeepEqual(got, wantOriginal) {
		t.Fatalf("dry run wrote files: %v", got)
	}
	if _, err := os.Stat(filepath.Join(project, ".cech")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("dry run created .cech: %v", err)
	}

	code, out, stderr = runIn(t, "init", "-C", project)
	if code != ExitOK || stderr != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
	checkGolden(t, "init.golden", []byte(out))
	tree := readTree(t, project)
	if len(tree) != 3 {
		t.Fatalf("files = %v, want only the config and native files", tree)
	}
	for path, golden := range map[string]string{
		claudecode.SettingsPath: "init-settings-json.golden",
		codex.SettingsPath:      "init-config-codex.golden",
	} {
		src := tree[path]
		lf := strings.ReplaceAll(src, "\r\n", "\n")
		if src != strings.ReplaceAll(lf, "\n", "\r\n") || !strings.Contains(src, "\r\n") {
			t.Errorf("%s did not retain CRLF: %q", path, src)
		}
		checkGolden(t, golden, []byte(lf))
		if runtime.GOOS != "windows" {
			stat, err := os.Stat(filepath.Join(project, filepath.FromSlash(path)))
			if err != nil {
				t.Fatal(err)
			}
			if stat.Mode().Perm() != 0o640 {
				t.Errorf("%s mode = %v, want 0640", path, stat.Mode())
			}
		}
	}
	config, err := projectconfig.Read([]byte(tree[projectconfig.Path]))
	want := projectconfig.Pin{Source: projectinit.DefaultSource, Ref: "v0.10.0", Commit: commits["v0.10.0"]}
	if err != nil || len(config.Marketplaces) != 1 || config.Marketplaces["acme"] != want || len(config.Enable["acme"]) != 0 {
		t.Fatalf("managed config = %+v, error %v, want %+v and no enabled plugins", config, err, want)
	}
	checkGolden(t, "init-config.golden", []byte(strings.ReplaceAll(tree[projectconfig.Path], want.Commit, strings.Repeat("a", 40))))
	packets, err := os.ReadFile(trace)
	if err != nil {
		t.Fatal(err)
	}
	// The wanted object is the selected annotated tag, not other advertised refs.
	tagObject := strings.TrimSpace(fixtureGit(t, sourceDir, "rev-parse", "refs/tags/v0.10.0"))
	wants := 0
	for line := range strings.SplitSeq(string(packets), "\n") {
		if _, object, ok := strings.Cut(line, "fetch> want "); ok {
			wants++
			if strings.TrimSpace(object) != tagObject {
				t.Errorf("fetch requested %q, want only %q", object, tagObject)
			}
		}
	}
	if wants == 0 {
		t.Error("did not find any fetch requests in the trace")
	}
}

func TestInitCandidateAndJSON(t *testing.T) {
	dir, commits := releaseFixture(t, "v1.0.0-rc.2:acme-1-0-0-rc-2")
	project := t.TempDir()
	code, out, stderr := runIn(t, "init", "-C", project, "--source", fileURL(dir), "--ref", "v1.0.0-rc.2", "--json")
	if code != ExitOK || stderr != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
	checkGolden(t, "init-json.golden", []byte(out))
	tree := readTree(t, project)
	config, err := projectconfig.Read([]byte(tree[projectconfig.Path]))
	if err != nil || config.Marketplaces["acme"].Commit != commits["v1.0.0-rc.2"] {
		t.Fatalf("did not pin the candidate's commit: %+v, %v", config, err)
	}
	if !strings.Contains(tree[codex.SettingsPath], `"acme-1-0-0-rc-2"`) ||
		!strings.Contains(tree[claudecode.SettingsPath], `"acme-1-0-0-rc-2"`) {
		t.Fatal("candidate versioned name is missing from native files")
	}
}

func TestInitPreservesSCPSource(t *testing.T) {
	dir, _ := releaseFixture(t, "v1.0.0:acme-1-0-0")
	const source = "git@example.com:acme/marketplace.git"
	const catalogue = "acme-1-0-0"
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "url."+fileURL(dir)+".insteadOf")
	t.Setenv("GIT_CONFIG_VALUE_0", source)

	project := t.TempDir()
	code, out, stderr := runIn(t, "init", "-C", project, "--source", source)
	if code != ExitOK || stderr != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
	tree := readTree(t, project)
	config, err := projectconfig.Read([]byte(tree[projectconfig.Path]))
	if got := config.Marketplaces["acme"].Source; err != nil || got != source {
		t.Errorf("managed source = %q, want %q, error %v", got, source, err)
	}
	var claude struct {
		Marketplaces map[string]struct {
			Source struct {
				URL string `json:"url"`
			} `json:"source"`
		} `json:"extraKnownMarketplaces"`
	}
	err = json.Unmarshal([]byte(tree[claudecode.SettingsPath]), &claude)
	if got := claude.Marketplaces[catalogue].Source.URL; err != nil || got != source {
		t.Errorf("Claude Code source = %q, want %q, error %v", got, source, err)
	}
	var codexConfig struct {
		Marketplaces map[string]struct {
			Source string `toml:"source"`
		} `toml:"marketplaces"`
	}
	_, err = toml.Decode(tree[codex.SettingsPath], &codexConfig)
	if got := codexConfig.Marketplaces[catalogue].Source; err != nil || got != source {
		t.Errorf("Codex source = %q, want %q, error %v", got, source, err)
	}
}

func TestInitRefusesWithoutWriting(t *testing.T) {
	dir, _ := releaseFixture(t, "v1.0.0:acme-1-0-0", "v2.0.0:wrong-2-0-0")
	candidateDir, _ := releaseFixture(t, "v2.0.0-rc.1:acme-2-0-0-rc-1")
	gitConflictDir, _ := releaseFixture(t, "v0.1.0:acme-0-1-0", "v1.0.0:acme-1-0-0")
	fixtureGit(t, gitConflictDir, "branch", "v1.0.0", "refs/tags/v0.1.0")
	fixtureGit(t, gitConflictDir, "tag", "archive/refs/tags/v2.0.0")
	tests := []struct {
		name, source, ref string
		files             map[string]string
		code              int
		errors            []string
	}{
		{name: "bad ref", ref: "main", code: ExitUsage, errors: []string{"--ref"}},
		{
			name: "credential in source", source: "https://user:secret@example.com/acme.git", code: ExitUsage,
			errors: []string{"--source", "https://", "ssh://", "git+ssh://", "ssh+git://", "file:///", "[user@]host:path"},
		},
		{name: "plain HTTP source", source: "http://example.com/acme.git", code: ExitUsage, errors: []string{"--source"}},
		{name: "missing tag", ref: "v0.1.0", code: ExitFailure, errors: []string{"no tag v0.1.0"}},
		{name: "tag suffix only", source: fileURL(gitConflictDir), ref: "v2.0.0", code: ExitFailure, errors: []string{"no tag v2.0.0"}},
		{name: "branch matches explicit tag", source: fileURL(gitConflictDir), ref: "v1.0.0", code: ExitFailure, errors: []string{"both a branch and a tag named v1.0.0"}},
		{name: "branch matches latest tag", source: fileURL(gitConflictDir), code: ExitFailure, errors: []string{"both a branch and a tag named v1.0.0"}},
		{name: "candidate only", source: fileURL(candidateDir), code: ExitFailure, errors: []string{"pass --ref"}},
		{name: "unreachable Git source", source: fileURL(filepath.Join(dir, "missing")), ref: "v1.0.0", code: ExitUnreachable, errors: []string{"list source tags"}},
		{name: "wrong catalogue name", ref: "v2.0.0", code: ExitFailure, errors: []string{"wrong-2-0-0", "acme-2-0-0"}},
		{
			name: "already initialised", source: fileURL(filepath.Join(dir, "missing")),
			files: map[string]string{projectconfig.Path: "ignored"}, code: ExitFailure,
			errors: []string{"cech enable", "cech upgrade"},
		},
		{
			name: "conflicts across harnesses", ref: "v1.0.0", code: ExitFailure,
			files: map[string]string{
				claudecode.SettingsPath: `{"enabledPlugins":{"legacy@acme":false,"other@acme-2-0-0-rc-9":true},"extraKnownMarketplaces":{"acme":{}}}`,
				codex.SettingsPath:      "[marketplaces.acme-2-0-0]\n[plugins.\"old@acme-1-0-0\"]\nenabled = false\n",
			},
			errors: []string{
				`.claude/settings.json: existing key enabledPlugins."legacy@acme"`,
				`.claude/settings.json: existing key enabledPlugins."other@acme-2-0-0-rc-9"`,
				`.claude/settings.json: existing key extraKnownMarketplaces."acme"`,
				`.codex/config.toml: existing key marketplaces."acme-2-0-0"`,
				`.codex/config.toml: existing key plugins."old@acme-1-0-0"`,
			},
		},
		{
			name: "duplicates in unrelated settings", ref: "v1.0.0", code: ExitFailure,
			files: map[string]string{
				claudecode.SettingsPath: `{"permissions":{"x":1,"\u0078":2}}`,
				codex.SettingsPath:      "[other]\nx = 1\n'x' = 2\n",
			},
			errors: []string{claudecode.SettingsPath, codex.SettingsPath, "x"},
		},
		{
			name: "invalid native files", ref: "v1.0.0", code: ExitFailure,
			files:  map[string]string{claudecode.SettingsPath: "", codex.SettingsPath: "model ="},
			errors: []string{claudecode.SettingsPath, codex.SettingsPath},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			project := t.TempDir()
			for path, content := range test.files {
				putInitFile(t, project, path, content)
			}
			before := readTree(t, project)
			source := test.source
			if source == "" {
				source = fileURL(dir)
			}
			args := []string{"init", "-C", project, "--source", source, "--json"}
			if test.ref != "" {
				args = append(args, "--ref", test.ref)
			}
			code, out, stderr := runIn(t, args...)
			if code != test.code {
				t.Errorf("exit %d, want %d, stdout %q, stderr %q", code, test.code, out, stderr)
			}
			messages := stderr
			if test.code == ExitUsage {
				if out != "" {
					t.Errorf("stdout = %q after bad arguments", out)
				}
				if test.source != "" && strings.Contains(stderr, test.source) {
					t.Error("usage error echoed the invalid source")
				}
			} else {
				var result initResult
				if err := json.Unmarshal([]byte(out), &result); err != nil || result.OK || len(result.Files) != 0 || stderr != "" {
					t.Fatalf("invalid failure result: %q, stderr %q, error %v", out, stderr, err)
				}
				messages = strings.Join(result.Errors, "\n")
			}
			for _, message := range test.errors {
				if !strings.Contains(messages, message) {
					t.Errorf("%q does not contain %q", messages, message)
				}
			}
			if got := readTree(t, project); !reflect.DeepEqual(got, before) {
				t.Errorf("files changed: %v", got)
			}
		})
	}
}

func TestInitCannotFetchAdvertisedTag(t *testing.T) {
	dir, _ := releaseFixture(t, "v1.0.0:acme-1-0-0")
	// Git can advertise the tag with a missing blob, but cannot fetch its tree.
	blob := strings.TrimSpace(fixtureGit(t, dir, "rev-parse", "HEAD:data/marketplace.toml"))
	if err := os.Remove(filepath.Join(dir, ".git", "objects", blob[:2], blob[2:])); err != nil {
		t.Fatal(err)
	}
	project := t.TempDir()
	code, out, stderr := runIn(t, "init", "-C", project, "--source", fileURL(dir), "--ref", "v1.0.0")
	if code != ExitUnreachable || out != "" || !strings.Contains(stderr, "fetch v1.0.0") {
		t.Fatalf("exit %d, stdout %q, stderr %q", code, out, stderr)
	}
	if tree := readTree(t, project); len(tree) != 0 {
		t.Errorf("project changed: %v", tree)
	}
}

func TestInitRefusesSymlink(t *testing.T) {
	dir, _ := releaseFixture(t, "v1.0.0:acme-1-0-0")
	for _, parentLink := range []bool{false, true} {
		project := t.TempDir()
		target := t.TempDir()
		putInitFile(t, target, "settings.json", "{}\n")
		dest := filepath.Join(project, ".claude")
		var wantTarget string
		if parentLink {
			wantTarget = target
		} else {
			wantTarget = filepath.Join(target, "settings.json")
			if err := os.Mkdir(dest, 0o750); err != nil {
				t.Fatal(err)
			}
			dest = filepath.Join(dest, "settings.json")
		}
		if err := os.Symlink(wantTarget, dest); err != nil {
			if runtime.GOOS == "windows" {
				t.Skipf("symlinks are unavailable: %v", err)
			}
			t.Fatal(err)
		}
		code, out, stderr := runIn(t, "init", "-C", project, "--source", fileURL(dir))
		if code != ExitFailure || out != "" || !strings.Contains(stderr, claudecode.SettingsPath) {
			t.Errorf("exit %d, stdout %q, stderr %q", code, out, stderr)
		}
		if got, err := os.Readlink(dest); err != nil || got != wantTarget {
			t.Errorf("link changed: %q, %v", got, err)
		}
		for _, path := range []string{projectconfig.Path, codex.SettingsPath} {
			if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(path))); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("%s appeared: %v", path, err)
			}
		}
		if got := readTree(t, target); len(got) != 1 || got["settings.json"] != "{}\n" {
			t.Errorf("target changed: %v", got)
		}
	}
}

func TestInitRollsBackWhenOutputFails(t *testing.T) {
	dir, _ := releaseFixture(t, "v1.0.0:acme-1-0-0")
	project := t.TempDir()
	putInitFile(t, project, claudecode.SettingsPath, "{}\n")
	var stderr bytes.Buffer
	code := run([]string{"init", "-C", project, "--source", fileURL(dir)}, initBrokenWriter{}, &stderr, info)
	if code != ExitFailure || !strings.Contains(stderr.String(), "cannot write the output") {
		t.Fatalf("exit %d, stderr %q", code, &stderr)
	}
	if tree := readTree(t, project); len(tree) != 1 || tree[claudecode.SettingsPath] != "{}\n" {
		t.Errorf("project changed: %v", tree)
	}
}

type initBrokenWriter struct{}

func (initBrokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func releaseFixture(t *testing.T, tags ...string) (string, map[string]string) {
	t.Helper()
	root := t.TempDir()
	fixtureGit(t, root, "init", "-q", "-b", "main")
	putInitFile(t, root, "data/marketplace.toml", "namespace = \"acme\"\n")
	commits := make(map[string]string)
	for _, entry := range tags {
		tag, name, _ := strings.Cut(entry, ":")
		putInitFile(t, root, ".claude-plugin/marketplace.json",
			`{"name":"`+name+`","plugins":[{"name":"acme-hello"},{"name":"acme-tracker"}]}`+"\n")
		fixtureGit(t, root, "add", ".")
		fixtureGit(t, root, "commit", "-qm", tag)
		fixtureGit(t, root, "tag", "-am", tag, tag)
		commits[tag] = strings.TrimSpace(fixtureGit(t, root, "rev-parse", "HEAD"))
	}
	return root, commits
}

func fixtureGit(t *testing.T, root string, args ...string) string {
	t.Helper()
	fixed := []string{
		"-c", "user.name=Acme", "-c", "user.email=probe@example.com", "-c", "commit.gpgsign=false",
		"-c", "tag.gpgSign=false", "-c", "core.hooksPath=" + os.DevNull,
	}
	cmd := exec.CommandContext(t.Context(), "git", append(fixed, args...)...)
	cmd.Dir = root
	data, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, data)
	}
	return string(data)
}

func putInitFile(t *testing.T, root, path, body string) {
	t.Helper()
	name := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(body), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(name, 0o640); err != nil {
		t.Fatal(err)
	}
}

func fileURL(dir string) string {
	path := filepath.ToSlash(dir)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return (&url.URL{Scheme: "file", Path: path}).String()
}
