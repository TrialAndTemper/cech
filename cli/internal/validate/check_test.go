package validate

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
)

// TestLoadErrorPaths checks that the paths come from PathError values,
// whatever their messages say.
func TestLoadErrorPaths(t *testing.T) {
	err := errors.Join(
		&marketplace.PathError{Path: "plugins/a b: c", Err: errors.New("not found")},
		errors.Join(&marketplace.PathError{Path: "data/marketplace.toml", Err: errors.New("x: y")}),
		fmt.Errorf("wrapped: %w", &marketplace.PathError{Path: "plugins/brand", Err: errors.New("denied")}),
		errors.New("plugins/plain: no path"),
	)
	got := slices.Sorted(maps.Keys(loadErrorPaths(err)))
	want := []string{"data/marketplace.toml", "plugins/a b: c", "plugins/brand"}
	if !slices.Equal(got, want) {
		t.Errorf("loadErrorPaths = %q, want %q", got, want)
	}
	if paths := loadErrorPaths(nil); len(paths) != 0 {
		t.Errorf("loadErrorPaths(nil) = %v, want none", paths)
	}
}
