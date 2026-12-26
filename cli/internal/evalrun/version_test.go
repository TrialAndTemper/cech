package evalrun

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// TestSupported checks that on macOS only a Podman whose machine runs
// 6.2.0 or later is taken, read from podman info and not from the
// podman command's own version, and that other systems and Docker are
// asked nothing.
func TestSupported(t *testing.T) {
	for _, tc := range []struct {
		goos, info string
		podman     bool
		ok, asked  bool
	}{
		{"darwin", "6.0.2\n", true, false, true},
		{"darwin", "6.1.3\n", true, false, true},
		{"darwin", "6.2.0\n", true, true, true},
		{"darwin", "6.2.1\n", true, true, true},
		{"darwin", "7.0.0-dev\n", true, true, true},
		{"darwin", "garbled\n", true, false, true},
		{"darwin", "", false, true, false},
		{"linux", "5.8.4\n", true, true, false},
		{"windows", "6.0.2\n", true, true, false},
	} {
		var asked []string
		e := &Engine{bin: "podman", podman: tc.podman, exec: func(_ context.Context, _ string, args ...string) ([]byte, []byte, error) {
			asked = append(asked, strings.Join(args, " "))
			return []byte(tc.info), nil, nil
		}}
		err := e.supported(t.Context(), tc.goos)
		if (err == nil) != tc.ok || (err != nil && !errors.Is(err, ErrOldPodman)) {
			t.Errorf("%s, podman %v, %q: %v; want ok %v", tc.goos, tc.podman, tc.info, err, tc.ok)
		}
		if got := len(asked) > 0; got != tc.asked || got && asked[0] != "info --format {{.Version.Version}}" {
			t.Errorf("%s, %q: asked %v; want asked %v, of podman info", tc.goos, tc.info, asked, tc.asked)
		}
	}
}

// TestDetect checks that an engine too old to make the runs gives way to
// the next one on PATH, and that its error comes back only when no
// engine works.
func TestDetect(t *testing.T) {
	for _, tc := range []struct {
		name    string
		onPath  []string
		podman  string // the version podman info gives
		wantBin string
		wantErr error
	}{
		{"old podman, docker", []string{"podman", "docker"}, "6.0.2", "/bin/docker", nil},
		{"old podman alone", []string{"podman"}, "6.0.2", "", ErrOldPodman},
		{"new podman", []string{"podman", "docker"}, "6.2.1", "/bin/podman", nil},
		{"nothing", nil, "", "", ErrNoEngine},
	} {
		look := func(bin string) (string, error) {
			if slices.Contains(tc.onPath, bin) {
				return "/bin/" + bin, nil
			}
			return "", errors.New("not found")
		}
		run := func(_ context.Context, name string, args ...string) ([]byte, []byte, error) {
			switch {
			case strings.HasSuffix(name, "podman") && args[0] == "info":
				return []byte(tc.podman + "\n"), nil, nil
			case strings.HasSuffix(name, "podman"):
				return []byte("podman version " + tc.podman + "\n"), nil, nil
			default:
				return []byte("Docker version 29.1.0\n"), nil, nil
			}
		}
		e, err := detect(t.Context(), "darwin", look, run)
		if tc.wantErr != nil {
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("%s: %v; want %v", tc.name, err, tc.wantErr)
			}
			continue
		}
		if err != nil || e.bin != tc.wantBin {
			t.Errorf("%s: %v, %v; want %s", tc.name, e, err, tc.wantBin)
		}
	}
}
