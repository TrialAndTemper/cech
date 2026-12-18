package evalrun

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"unicode"
)

// ErrNoEngine is returned when neither Podman nor Docker is found; the
// caller exits with status 3 (criterion 29). Each run needs a container
// (ADR 26).
var ErrNoEngine = errors.New("found neither podman nor docker; cech eval runs each model run in a container")

// Engine runs containers with Podman or Docker, whose command lines
// agree on what the runner uses.
type Engine struct {
	// bin is the program, podman or docker.
	bin string
	// podman is set when bin is Podman, which keeps the host's user id
	// in the container with --userns=keep-id; Docker takes --user.
	podman bool
	// exec runs a command; tests replace it.
	exec func(ctx context.Context, name string, args ...string) ([]byte, []byte, error)
	// stream starts a command with its stdin and stdout connected, or
	// is nil for streamCommand; tests replace it.
	stream func(ctx context.Context, name string, args ...string) (stream, error)
}

// Detect finds Podman, or else Docker, on PATH. A docker that is Podman
// underneath, as some systems install it, counts as Podman.
func Detect(ctx context.Context) (*Engine, error) {
	return detect(ctx, runtime.GOOS, exec.LookPath, runCommand)
}

// detect is Detect on the operating system goos, finding commands with
// look and running them with run. An engine that cannot make the runs
// there, such as an old Podman on macOS, gives way to the next, so a
// working Docker is still found; its error is returned only when no
// engine works.
func detect(ctx context.Context, goos string, look func(string) (string, error), run func(context.Context, string, ...string) ([]byte, []byte, error)) (*Engine, error) {
	var unsupported error
	for _, bin := range []string{"podman", "docker"} {
		p, err := look(bin)
		if err != nil {
			continue
		}
		e := &Engine{bin: p, exec: run}
		out, _, err := e.exec(ctx, p, "--version")
		if err != nil {
			continue
		}
		e.podman = strings.Contains(strings.ToLower(string(out)), "podman")
		if err := e.supported(ctx, goos); err != nil {
			if unsupported == nil {
				unsupported = err
			}
			continue
		}
		return e, nil
	}
	if unsupported != nil {
		return nil, unsupported
	}
	return nil, ErrNoEngine
}

// ErrOldPodman is returned on macOS for a Podman older than 6.2.0 when
// no other engine works; the caller exits with status 3, as for no
// engine (criterion 29).
var ErrOldPodman = errors.New("cech eval needs Podman 6.2.0 or later on macOS, in its machine too")

// supported reports whether the engine can make the runs on the
// operating system goos. On macOS, Podman runs in a machine that the
// podman command reaches through its API, and before 6.2.0 that API
// sometimes lost the user mappings of containers created at once, so
// with --userns=keep-id some failed to start (Podman issue 29848). On
// 2026-12-17, with six runs each starting containers one after another,
// 8 of 120 failed with Podman 6.0.2 in the machine and none of 240 with
// 6.2.1. Other systems and Docker were not tried, so nothing is asked of
// them.
func (e *Engine) supported(ctx context.Context, goos string) error {
	if !e.podman || goos != "darwin" {
		return nil
	}
	// The machine's version, not the podman command's: the API in the
	// machine had the fault.
	out, _, err := e.Run(ctx, "info", "--format", "{{.Version.Version}}")
	if err != nil {
		return fmt.Errorf("reading the version of Podman's machine: %w", err)
	}
	v := strings.TrimSpace(string(out))
	if !atLeast(v, 6, 2) {
		return fmt.Errorf("%w; it runs %s", ErrOldPodman, v)
	}
	return nil
}

// atLeast reports whether the version v, such as 6.2.1 or 6.3.0-dev, is
// major.minor or later.
func atLeast(v string, major, minor int) bool {
	parts := strings.SplitN(v, ".", 3)
	if len(parts) < 2 {
		return false
	}
	ma, err := strconv.Atoi(parts[0])
	if err != nil {
		return false
	}
	mi, err := strconv.Atoi(parts[1])
	if err != nil {
		return false
	}
	return ma > major || ma == major && mi >= minor
}

// runCommand runs name with args and returns its stdout and stderr. It
// inherits cech eval's environment, so a credential reaches the
// container as --env NAME without its value on the command line.
func runCommand(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, name, args...) // #nosec G204 -- the engine and its arguments are cech's own
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if err != nil {
		err = fmt.Errorf("%s %s: %w: %s", name, firstArg(args), err, stderrTail(stderr.String()))
	}
	return stdout.Bytes(), stderr.Bytes(), err
}

// maxStderr is about how much of a command's stderr its error keeps:
// the end, where the cause is, since a run's error reaches its results
// and the report.
const maxStderr = 2048

// stderrTail is stderr, trimmed, or for a longer one its last maxStderr
// bytes from the first whitespace on, so no part of a word cut in two,
// such as a credential, is kept.
func stderrTail(stderr string) string {
	s := strings.TrimSpace(stderr)
	if len(s) <= maxStderr {
		return s
	}
	s = s[len(s)-maxStderr:]
	i := strings.IndexFunc(s, unicode.IsSpace)
	if i < 0 {
		return "…"
	}
	return "… " + strings.TrimLeftFunc(s[i:], unicode.IsSpace)
}

func firstArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

// Run runs the engine with args.
func (e *Engine) Run(ctx context.Context, args ...string) ([]byte, []byte, error) {
	return e.exec(ctx, e.bin, args...)
}

// user returns the flags that run the container as the host's user, so
// the files a run writes in its mounted folders are the host user's.
func (e *Engine) user() []string {
	if e.podman {
		return []string{"--userns=keep-id"}
	}
	return []string{"--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid())}
}

// Label is the container label on every container cech eval starts,
// whose value is the batch, so Close can find and remove them all.
const Label = "cech-eval"

// confined are the flags of every container cech eval starts: no
// capabilities, no gaining of privileges, and bounds on processes and
// memory, since a run executes commands a model chose, with its
// harness's permission checks off.
func (e *Engine) confined(batch string) []string {
	return []string{
		"--label=" + Label + "=" + batch,
		"--cap-drop=all", "--security-opt=no-new-privileges",
		"--pids-limit=1024", "--memory=2g", "--memory-swap=2g",
	}
}

// Start runs a container of batch, named name, with args after the
// run command's own flags, and returns its stdout. When ctx ends first,
// it removes the container, since ending the engine's client leaves the
// container running.
func (e *Engine) Start(ctx context.Context, batch, name string, args ...string) ([]byte, error) {
	run := append([]string{"run", "--rm", "--name", name}, e.confined(batch)...)
	run = append(run, e.user()...)
	run = append(run, args...)
	out, _, err := e.Run(ctx, run...)
	if ctx.Err() != nil {
		_, _, _ = e.Run(context.WithoutCancel(ctx), "rm", "--force", name)
	}
	return out, err
}

// ImageID returns the ID of image, pulling it when the engine does not
// hold it yet, so a run is tied to the image's content and not to a tag
// that a rebuild can move.
func (e *Engine) ImageID(ctx context.Context, image string) (string, error) {
	inspect := func() (string, error) {
		out, _, err := e.Run(ctx, "image", "inspect", "--format", "{{.Id}}", image)
		return strings.TrimSpace(string(out)), err
	}
	if id, err := inspect(); err == nil && id != "" {
		return id, nil
	}
	if _, _, err := e.Run(ctx, "pull", image); err != nil {
		return "", err
	}
	id, err := inspect()
	if err == nil && id == "" {
		err = fmt.Errorf("%s inspect %s gave no ID", e.bin, image)
	}
	return id, err
}

// RemoveBatch removes every container of batch, running or not.
func (e *Engine) RemoveBatch(ctx context.Context, batch string) {
	out, _, err := e.Run(ctx, "ps", "--all", "--quiet", "--filter", "label="+Label+"="+batch)
	if err != nil {
		return
	}
	if ids := strings.Fields(string(out)); len(ids) > 0 {
		_, _, _ = e.Run(ctx, append([]string{"rm", "--force"}, ids...)...)
	}
}

// mount returns a --volume flag for host folder src at dst, for one
// container alone; shared mounts a folder several containers use at once.
// The folder is relabelled for SELinux, as private to one container or
// shared; Podman and Docker both take the option, and ignore it on a
// host without SELinux.
func (e *Engine) mount(src, dst string, readOnly bool) string {
	return e.volume(src, dst, readOnly, "Z")
}

func (e *Engine) shared(src, dst string, readOnly bool) string {
	return e.volume(src, dst, readOnly, "z")
}

func (e *Engine) volume(src, dst string, readOnly bool, label string) string {
	opts := []string{}
	if readOnly {
		opts = append(opts, "ro")
	}
	if label != "" {
		opts = append(opts, label)
	}
	v := src + ":" + dst
	if len(opts) > 0 {
		v += ":" + strings.Join(opts, ",")
	}
	return "--volume=" + v
}
