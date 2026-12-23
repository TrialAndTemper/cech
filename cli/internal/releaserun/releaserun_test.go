package releaserun

import (
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/TrialAndTemper/cech/cli/internal/evalrun"
	"github.com/TrialAndTemper/cech/cli/internal/evals"
	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
	"github.com/TrialAndTemper/cech/cli/internal/otlpsink"
	"github.com/TrialAndTemper/cech/cli/internal/releasecheck"
)

// fixture is the eval fixture marketplace the app's tests use.
const fixture = "../app/testdata/eval/complete"

const evalDir = "evals/writing/cech-example"

// fakeRunner makes a run by copying a recording of the fixture into the
// run's folder, with loaded.json and run.json as internal/evalrun writes
// them, and records each run it was asked for.
type fakeRunner struct {
	mu   sync.Mutex
	runs []evalrun.Run
	// recording is the recording each run copies, by case and arm.
	recording func(r evalrun.Run) string
	// loaded is what a run loaded.
	loaded evals.Loaded
	// runErr is the error a run ends with; execErr the runner's own, and
	// flushErr the one its Flush returns.
	runErr, execErr, flushErr error
	// red is the run's Redactor, and leak the name and contents of a
	// file each run writes in its workspace, as a way the Redactor
	// missed.
	red        evalrun.Redactor
	leak, body string
}

func (f *fakeRunner) Flush(context.Context) error { return f.flushErr }

func (f *fakeRunner) Execute(_ context.Context, r evalrun.Run, _ string) (evalrun.Result, error) {
	f.mu.Lock()
	f.runs = append(f.runs, r)
	f.mu.Unlock()
	if f.execErr != nil {
		return evalrun.Result{}, f.execErr
	}
	if err := os.CopyFS(r.Out, os.DirFS(f.recording(r))); err != nil {
		return evalrun.Result{}, err
	}
	loaded, _ := json.Marshal(f.loaded)
	meta := evalrun.RunFile{Seconds: 1, Harness: r.Harness, Model: "m", Kind: r.Credential.Kind}
	if f.runErr != nil {
		meta.Error = f.runErr.Error()
	}
	runJSON, _ := json.Marshal(meta)
	for name, data := range map[string][]byte{evals.LoadedJSON: loaded, evals.RunJSON: runJSON} {
		if err := os.WriteFile(filepath.Join(r.Out, name), append(data, '\n'), 0o600); err != nil {
			return evalrun.Result{}, err
		}
	}
	if f.leak != "" {
		if err := os.WriteFile(filepath.Join(r.Out, "workspace", f.leak), []byte(f.body), 0o600); err != nil {
			return evalrun.Result{}, err
		}
	}
	return evalrun.Result{Err: f.runErr, Loaded: f.loaded, Redactor: f.red}, nil
}

// fakeSink gives each run the same telemetry, or err.
type fakeSink struct {
	t   otlpsink.Telemetry
	err error
}

func (s fakeSink) Run(string) (otlpsink.Telemetry, error) { return s.t, s.err }

// newHarness copies the fixture into a new folder and returns a Harness
// on it for Claude Code, whose runs copy the trailer recording.
func newHarness(t *testing.T) (*Harness, *fakeRunner) {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	m, err := marketplace.Load(os.DirFS(root))
	if err != nil {
		t.Fatal(err)
	}
	plugins := map[string]marketplace.Plugin{}
	for _, p := range m.Plugins {
		plugins[p.Name] = p
	}
	f := &fakeRunner{recording: func(evalrun.Run) string {
		return filepath.Join(root, evalDir, "cech-example-trailer", "recordings", "claude-code", "trailer")
	}}
	// The latest final release holds the plugin, with a shorter
	// description, but not the plugin it now depends on.
	latest := t.TempDir()
	manifest := filepath.Join(latest, filepath.FromSlash(plugins["cech-example"].ManifestPath()))
	if err := os.MkdirAll(filepath.Dir(manifest), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, []byte(`{"name": "cech-example", "description": "Ends commits ünd more"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	plugins["cech-base"] = marketplace.Plugin{Category: "writing", Name: "cech-base"}
	// The commit's staged marketplace, apart from the checkout, as the
	// arms install from it and grading reads a SKILL.md from it.
	mkt := t.TempDir()
	if err := os.CopyFS(mkt, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	h := &Harness{
		Name: evals.HarnessClaude, Root: root, FS: os.DirFS(root), Results: "evals/results/c0ffee",
		Fixtures: root, Marketplace: mkt, Latest: latest, Catalogue: "cech",
		Plugins: plugins, Needs: func(string) []string { return []string{"cech-base"} },
		Credential: evalrun.Credential{Kind: "a subscription", Env: "CLAUDE_CODE_OAUTH_TOKEN"},
		Key:        Key{Image: "img", Model: "m", Cech: "0.1.0", Credential: "a subscription", Version: "2.1.330"},
		Runner:     f, Sink: fakeSink{t: otlpsink.Telemetry{InputTokens: 10, FirstInput: new(int64(100))}},
		Scratch: t.TempDir(),
	}
	return h, f
}

func arm(c, name string) releasecheck.Arm {
	return releasecheck.Arm{Harness: evals.HarnessClaude, Plugin: "cech-example", Case: c, Name: name}
}

// TestRunBuildsEachArm checks what each arm's run gets: its folder, the
// marketplace and plugins it installs, dependencies first, and the
// routing rows on every arm but the unrouted one (criteria 1, 11 and
// 23).
func TestRunBuildsEachArm(t *testing.T) {
	h, f := newHarness(t)
	for _, a := range []releasecheck.Arm{
		arm("cech-example-trailer", releasecheck.ArmWith), arm("cech-example-trailer", releasecheck.ArmWithout),
		arm("cech-example-trailer", releasecheck.ArmLatestRelease),
		arm("cech-example-load-1", releasecheck.ArmRouted), arm("cech-example-load-1", releasecheck.ArmUnrouted),
	} {
		h.Run(t.Context(), a, 1, 1)
	}
	if len(f.runs) != 5 {
		t.Fatalf("%d runs; want 5", len(f.runs))
	}
	want := []struct {
		mkt     string
		install []string
		routed  bool
	}{
		{h.Marketplace, []string{"cech-base", "cech-example"}, true},
		{"", nil, true},
		{h.Latest, []string{"cech-example"}, true},
		{h.Marketplace, []string{"cech-base", "cech-example"}, true},
		{h.Marketplace, []string{"cech-base", "cech-example"}, false},
	}
	for i, r := range f.runs {
		w := want[i]
		if r.Marketplace != w.mkt || !slices.Equal(r.Install, w.install) || (len(r.Routing) > 0) != w.routed {
			t.Errorf("run %s: marketplace %q, install %v, routing %v; want %q, %v, routed %v", r.ID, r.Marketplace, r.Install, r.Routing, w.mkt, w.install, w.routed)
		}
		if !strings.HasPrefix(r.Project, filepath.Join(h.Fixtures, evalDir)) || r.Staged == "" {
			t.Errorf("run %s: project %q, staged %q; want both from the fixtures", r.ID, r.Project, r.Staged)
		}
	}
	if got := f.runs[0].Out; got != filepath.Join(h.Root, "evals", "results", "c0ffee", "claude-code", "cech-example-trailer", "with", "1") {
		t.Errorf("run folder %s", got)
	}
}

// TestRunGradesAndKeeps checks that a finished run is graded, keeps its
// key and telemetry, and is reused, not run again, by a later check with
// the same key, and run again with another (criteria 11, 24 and 31).
func TestRunGradesAndKeeps(t *testing.T) {
	h, f := newHarness(t)
	a := arm("cech-example-trailer", releasecheck.ArmWith)
	o := h.Run(t.Context(), a, 1, 1)
	if !o.Pass || o.Err || o.Abort != nil {
		t.Fatalf("outcome %+v; want a pass", o)
	}
	dir := f.runs[0].Out
	for _, name := range evals.ResultFiles {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("the run folder lacks %s: %v", name, err)
		}
	}
	if o := h.Run(t.Context(), a, 1, 1); !o.Pass || len(f.runs) != 1 {
		t.Errorf("outcome %+v after %d runs; want the run reused", o, len(f.runs))
	}
	h.Key.Version = "2.1.331"
	if h.Run(t.Context(), a, 1, 1); len(f.runs) != 2 {
		t.Errorf("%d runs; want a new run for a new harness version", len(f.runs))
	}
}

// TestRunKeysTheLatestRelease checks that a newer latest final release
// makes the latest-release run again, and leaves the other arms' runs
// reused (criterion 31).
func TestRunKeysTheLatestRelease(t *testing.T) {
	h, f := newHarness(t)
	with := arm("cech-example-trailer", releasecheck.ArmWith)
	latest := arm("cech-example-trailer", releasecheck.ArmLatestRelease)
	h.Key.Latest = "0a1b2c"
	h.Run(t.Context(), with, 1, 1)
	h.Run(t.Context(), latest, 1, 1)
	h.Key.Latest = "3d4e5f"
	h.Run(t.Context(), with, 1, 1)
	h.Run(t.Context(), latest, 1, 1)
	var names []string
	for _, r := range f.runs {
		names = append(names, filepath.Base(filepath.Dir(r.Out)))
	}
	if want := []string{"with", "latest-release", "latest-release"}; !slices.Equal(names, want) {
		t.Errorf("runs of %v; want %v", names, want)
	}
}

// TestRunGradesTheCommit checks that a run is graded by the case and
// skill of the commit's export, which it was made from, not by the
// checkout, edited while the check runs. The edits change a case and
// remove a SKILL.md (criterion 11).
func TestRunGradesTheCommit(t *testing.T) {
	h, f := newHarness(t)
	export := t.TempDir()
	if err := os.CopyFS(export, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	h.Fixtures, h.Marketplace = export, export
	f.recording = func(r evalrun.Run) string {
		if strings.Contains(r.Out, "cech-example-load-1") {
			return filepath.Join(export, evalDir, "cech-example-load-1", "recordings", "claude-code", "loaded")
		}
		return filepath.Join(export, evalDir, "cech-example-trailer", "recordings", "claude-code", "trailer")
	}
	trailer := filepath.Join(h.Root, evalDir, "cech-example-trailer", "cech.toml")
	src, err := os.ReadFile(trailer)
	if err != nil || !strings.Contains(string(src), "Change-Kind: fix") {
		t.Fatalf("%s: %v, or it lacks the fix trailer", trailer, err)
	}
	if err := os.WriteFile(trailer, []byte(strings.ReplaceAll(string(src), "Change-Kind: fix", "Change-Kind: feat")), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(h.Root, filepath.FromSlash(h.Plugins["cech-example"].SkillPath()))); err != nil {
		t.Fatal(err)
	}
	for _, a := range []releasecheck.Arm{arm("cech-example-trailer", releasecheck.ArmWith), arm("cech-example-load-1", releasecheck.ArmRouted)} {
		if o := h.Run(t.Context(), a, 1, 1); !o.Pass || o.Err {
			t.Errorf("%s %s: outcome %+v; want the commit's case and skill to pass it", a.Case, a.Name, o)
		}
	}
}

// TestRunGradesWithinTheExport checks that a link the commit holds
// cannot lead grading out of the export: a case's cech.toml that links
// to a file outside it is a grading error, not that file's graders.
func TestRunGradesWithinTheExport(t *testing.T) {
	h, _ := newHarness(t)
	export := t.TempDir()
	if err := os.CopyFS(export, os.DirFS(fixture)); err != nil {
		t.Fatal(err)
	}
	h.Fixtures = export
	toml := filepath.Join(export, evalDir, "cech-example-trailer", "cech.toml")
	outside := filepath.Join(t.TempDir(), "cech.toml")
	src, err := os.ReadFile(toml)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outside, src, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(toml); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, toml); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	o := h.Run(t.Context(), arm("cech-example-trailer", releasecheck.ArmWith), 1, 1)
	if !o.Err || o.Pass {
		t.Errorf("outcome %+v; want a grading error for a cech.toml that links out of the export", o)
	}
}

// TestRunFailedGraders checks that a run that fails graders names them
// (criterion 27).
func TestRunFailedGraders(t *testing.T) {
	h, f := newHarness(t)
	f.recording = func(evalrun.Run) string {
		return filepath.Join(h.Root, evalDir, "cech-example-trailer", "recordings", "claude-code", "no-trailer")
	}
	o := h.Run(t.Context(), arm("cech-example-trailer", releasecheck.ArmWithout), 1, 1)
	if o.Pass || o.Err || len(o.Failed) == 0 {
		t.Errorf("outcome %+v; want a fail naming graders", o)
	}
}

// TestRunErrors checks a run that errors: its cause is kept without
// local paths, it is not reused, and a run whose telemetry cannot be read
// errors too and says so in run.json (criteria 9, 24 and 31).
func TestRunErrors(t *testing.T) {
	h, f := newHarness(t)
	a := arm("cech-example-trailer", releasecheck.ArmWith)
	f.runErr = errors.New("the run took longer than 10m0s in /home/someone/x")
	o := h.Run(t.Context(), a, 1, 1)
	if !o.Err || o.Cause == nil || !strings.HasSuffix(o.Cause.Error(), " in [path removed]") {
		t.Errorf("outcome %+v; want an error with the path in its cause removed", o)
	}
	f.runErr = nil
	h.Sink = fakeSink{err: otlpsink.ErrNoTelemetry}
	o = h.Run(t.Context(), a, 2, 1)
	if !o.Err || !strings.Contains(o.Cause.Error(), "telemetry") {
		t.Errorf("outcome %+v; want a telemetry error", o)
	}
	if msg, errored := h.erroredBefore(a, h.runDir(a, 2, false)); !errored || !strings.Contains(msg, "telemetry") {
		t.Errorf("run.json error %q; want the telemetry error kept", msg)
	}
}

// TestRunRedactsCredentials checks that a credential the run could read
// is replaced in what Run writes of it, a telemetry error included, and
// that a run whose folder still holds one, in a file or a path, keeps
// only its error, which a later check reuses (criterion 20).
func TestRunRedactsCredentials(t *testing.T) {
	const token = "sk-ant-api03-TEST-0123456789abcdef"
	a := arm("cech-example-trailer", releasecheck.ArmWith)
	t.Run("telemetry", func(t *testing.T) {
		h, f := newHarness(t)
		f.red = evalrun.NewRedactor(token)
		h.Sink = fakeSink{err: errors.New("bad export from " + token)}
		o := h.Run(t.Context(), a, 2, 1)
		msg, errored := h.erroredBefore(a, h.runDir(a, 2, false))
		if !o.Err || strings.Contains(o.Cause.Error(), token) || !errored || strings.Contains(msg, token) {
			t.Errorf("outcome %+v, run.json error %q; want a telemetry error with the credential replaced", o, msg)
		}
	})
	for _, tc := range []struct{ name, leak, body string }{
		{"file", "leak.txt", "KEY=" + token + "\n"},
		{"path", token + ".txt", "x\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, f := newHarness(t)
			f.red, f.leak, f.body = evalrun.NewRedactor(token), tc.leak, tc.body
			o := h.Run(t.Context(), a, 1, 1)
			if !o.Err || o.Cause.Error() != errLeaked.Error() {
				t.Errorf("outcome %+v; want a run that errors for the credential", o)
			}
			entries, err := os.ReadDir(h.abs(h.runDir(a, 1, false)))
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, e := range entries {
				names = append(names, e.Name())
			}
			if !slices.Equal(names, []string{evals.KeyJSON, evals.RunJSON}) {
				t.Errorf("the run folder holds %v; want only %s and %s", names, evals.KeyJSON, evals.RunJSON)
			}
			runs := len(f.runs)
			if o := h.Run(t.Context(), a, 1, 1); !o.Err || len(f.runs) != runs {
				t.Errorf("outcome %+v after %d new runs; want the kept error, and no run", o, len(f.runs)-runs)
			}
		})
	}
}

// TestRunResumesARerun checks that a later check keeps a run that
// errored and its rerun in their places, and makes neither again:
// criterion 9's rerun takes its place for good.
func TestRunResumesARerun(t *testing.T) {
	h, f := newHarness(t)
	a := arm("cech-example-trailer", releasecheck.ArmWith)
	f.runErr = errors.New("boom")
	h.Run(t.Context(), a, 1, 1)
	f.runErr = nil
	h.Run(t.Context(), a, 1, 2)
	runs := len(f.runs)

	if o := h.Run(t.Context(), a, 1, 1); !o.Err || len(f.runs) != runs {
		t.Errorf("outcome %+v after %d new runs; want the earlier error, and no run", o, len(f.runs)-runs)
	}
	if o := h.Run(t.Context(), a, 1, 2); !o.Pass || len(f.runs) != runs {
		t.Errorf("outcome %+v after %d new runs; want the kept rerun", o, len(f.runs)-runs)
	}
	// A first run that errored and has no rerun yet errors again without
	// a new run, so the scheduler makes its rerun.
	f.runErr = errors.New("boom")
	h.Run(t.Context(), a, 2, 1)
	runs = len(f.runs)
	if o := h.Run(t.Context(), a, 2, 1); !o.Err || len(f.runs) != runs {
		t.Errorf("outcome %+v after %d new runs; want the earlier error, and no run", o, len(f.runs)-runs)
	}
	// A rerun that errored keeps its place too.
	h.Run(t.Context(), a, 2, 2)
	runs = len(f.runs)
	if o := h.Run(t.Context(), a, 2, 2); !o.Err || len(f.runs) != runs {
		t.Errorf("outcome %+v after %d new runs; want the rerun's error, and no run", o, len(f.runs)-runs)
	}
	// Under another key, the errored run is made again.
	f.runErr = nil
	h.Key.Version = "2.1.331"
	if o := h.Run(t.Context(), a, 2, 1); !o.Pass || len(f.runs) != runs+1 {
		t.Errorf("outcome %+v after %d new runs; want a new run", o, len(f.runs)-runs)
	}
}

// TestRunAborts checks that a runner that cannot work, or whose
// telemetry cannot reach the sink, stops the check instead of counting
// as a run that errors, and keeps no run folder for a later cech eval to
// reuse.
func TestRunAborts(t *testing.T) {
	for name, set := range map[string]func(*fakeRunner){
		"execute": func(f *fakeRunner) { f.execErr = errors.New("cannot write the run folder") },
		"flush":   func(f *fakeRunner) { f.flushErr = errors.New("the telemetry forwarder's stream broke") },
	} {
		t.Run(name, func(t *testing.T) {
			h, f := newHarness(t)
			set(f)
			a := arm("cech-example-trailer", releasecheck.ArmWith)
			if o := h.Run(t.Context(), a, 1, 1); o.Abort == nil {
				t.Errorf("outcome %+v; want an abort", o)
			}
			if _, err := os.Stat(h.abs(h.runDir(a, 1, false))); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("run folder: %v; want none", err)
			}
		})
	}
}

// writeRun writes a kept run of arm: its key, its first request's input
// and what it loaded.
func writeRun(t *testing.T, h *Harness, a releasecheck.Arm, n int, rerun bool, first int64, skills ...string) {
	t.Helper()
	dir := h.abs(h.runDir(a, n, rerun))
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := writeKey(dir, h.key(a)); err != nil {
		t.Fatal(err)
	}
	if err := writeTelemetry(dir, otlpsink.Telemetry{InputTokens: first, FirstInput: &first, CostUSD: new(0.01)}); err != nil {
		t.Fatal(err)
	}
	loaded, _ := json.Marshal(evals.Loaded{Plugins: []string{}, Skills: append([]string{"builtin"}, skills...), MCPServers: []string{}})
	if err := os.WriteFile(filepath.Join(dir, evals.LoadedJSON), loaded, 0o600); err != nil {
		t.Fatal(err)
	}
}

// TestCosts checks criterion 25's figure: the median over pairs of kept
// runs, a rerun taking its run's place, a pair with a run missing left
// out without ending the count, and a pair whose loads differ by more
// than the plugin's named and left out.
func TestCosts(t *testing.T) {
	h, _ := newHarness(t)
	h.Latest = ""
	c := releasecheck.Case{Plugin: "cech-example", Name: "cech-example-control", Family: "control", Expect: "same"}
	with, without := arm(c.Name, releasecheck.ArmWith), arm(c.Name, releasecheck.ArmWithout)
	own := "cech-example:cech-example"
	writeRun(t, h, with, 1, false, 1100, own)
	writeRun(t, h, without, 1, false, 1000)
	// Run 2 of the arm with the plugin errored; its rerun counts.
	if err := os.MkdirAll(h.abs(h.runDir(with, 2, false)), 0o750); err != nil {
		t.Fatal(err)
	}
	writeRun(t, h, with, 2, true, 1130, own)
	writeRun(t, h, without, 2, false, 1000)
	// Run 3 of the arm without it never finished.
	writeRun(t, h, with, 3, false, 9999, own)
	if err := os.MkdirAll(h.abs(h.runDir(without, 3, false)), 0o750); err != nil {
		t.Fatal(err)
	}
	// Run 4 loaded a skill that run 4 without the plugin did not.
	writeRun(t, h, with, 4, false, 5000, own, "surprise")
	writeRun(t, h, without, 4, false, 1000)
	writeRun(t, h, with, 5, false, 1140, own)
	writeRun(t, h, without, 5, false, 1000)
	writeRun(t, h, with, 6, false, 1150, own)
	writeRun(t, h, without, 6, false, 1000)

	costs := h.Costs([]releasecheck.Case{c})
	if len(costs) != 1 {
		t.Fatalf("costs %+v; want this commit's alone", costs)
	}
	got := costs[0]
	// Pairs 1, 2, 5 and 6: 100, 130, 140 and 150, whose median is 135.
	if got.Pairs != 4 || got.AddedTokens != 135 || len(got.Skipped) != 1 || !strings.HasSuffix(got.Skipped[0], path.Join(c.Name, "with", "4")) {
		t.Errorf("cost %+v; want 4 pairs, 135 tokens, and run 4 left out", got)
	}
	if u := h.Usage([]releasecheck.Case{c}); u.Runs != 11 || !u.CostReported {
		t.Errorf("usage %+v; want the 11 kept runs, with a cost", u)
	}
}

// TestCostsOfTheLatestRelease checks criterion 25's second version: the
// latest final release's, from the latest-release arm of compared cases
// only, with the release's description size.
func TestCostsOfTheLatestRelease(t *testing.T) {
	h, _ := newHarness(t)
	h.LatestVersion = "0.1.0"
	compared := releasecheck.Case{Plugin: "cech-example", Name: "cech-example-trailer", Family: "content", Expect: "better", Compared: true}
	added := releasecheck.Case{Plugin: "cech-example", Name: "cech-example-control", Family: "control", Expect: "same"}
	own := "cech-example:cech-example"
	for k, first := range []int64{1090, 1110} {
		writeRun(t, h, arm(compared.Name, releasecheck.ArmLatestRelease), k+1, false, first, own)
		writeRun(t, h, arm(compared.Name, releasecheck.ArmWithout), k+1, false, 1000)
		// A case the release did not have gives no pair, even with runs.
		writeRun(t, h, arm(added.Name, releasecheck.ArmLatestRelease), k+1, false, 9000, own)
		writeRun(t, h, arm(added.Name, releasecheck.ArmWithout), k+1, false, 1000)
	}
	costs := h.Costs([]releasecheck.Case{compared, added})
	if len(costs) != 2 {
		t.Fatalf("costs %+v; want this commit's and the release's", costs)
	}
	if got := costs[1]; got.Version != "0.1.0" || got.Pairs != 2 || got.AddedTokens != 100 || got.DescriptionSize != 21 {
		t.Errorf("release cost %+v; want 0.1.0, 2 pairs, 100 tokens and 21 characters", got)
	}
}

// TestRunInterrupted checks that a run an interrupt stopped leaves
// nothing, so the next cech eval makes it again (criterion 30).
func TestRunInterrupted(t *testing.T) {
	h, f := newHarness(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	f.runErr = context.Canceled
	a := arm("cech-example-trailer", releasecheck.ArmWith)
	if o := h.Run(ctx, a, 1, 1); !o.Err {
		t.Errorf("outcome %+v; want an error", o)
	}
	if _, err := os.Stat(h.abs(h.runDir(a, 1, false))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the interrupted run's folder is kept: %v", err)
	}
}

// TestReadStaged checks that a file of a staged tree is read only within
// it: a link that leads out of the tree is an error, though cech eval
// --check refuses one only in the working tree.
func TestReadStaged(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "evals", "c"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "evals", "c", "prompt.md"), []byte("Fix it.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := readStaged(dir, "evals/c/prompt.md"); err != nil || string(got) != "Fix it.\n" {
		t.Errorf("a file: %q, %v", got, err)
	}
	if info, err := statStaged(dir, "evals/c"); err != nil || !info.IsDir() {
		t.Errorf("a folder: %v, %v", info, err)
	}
	outside := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(outside, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "evals", "c", "routing.md")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	if got, err := readStaged(dir, "evals/c/routing.md"); err == nil {
		t.Errorf("a link out of the tree: read %q", got)
	}
	if _, err := statStaged(dir, "evals/c/routing.md"); err == nil {
		t.Error("a link out of the tree: no error from statStaged")
	}
}
