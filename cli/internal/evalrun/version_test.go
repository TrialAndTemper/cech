package evalrun

import (
	"context"
	"errors"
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
