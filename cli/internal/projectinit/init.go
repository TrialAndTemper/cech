// Package projectinit initialises a project's managed marketplace.
package projectinit

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/TrialAndTemper/cech/cli/internal/harness/claudecode"
	"github.com/TrialAndTemper/cech/cli/internal/harness/codex"
	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
	"github.com/TrialAndTemper/cech/cli/internal/projectconfig"
)

// DefaultSource is the Git URL of the CECH marketplace.
const DefaultSource = "https://github.com/TrialAndTemper/cech.git"

// Options selects a project, source and release, and whether to write.
type Options struct {
	Dir, Source, Ref string
	DryRun           bool
}

// File is a planned or completed change, using a project-relative path.
type File struct {
	Path   string `json:"path"`
	Change string `json:"change"`
}

// Run plans init and, unless opted out, applies it. It calls report with
// changes in path order, and rolls back if reporting fails after a write.
func Run(ctx context.Context, opts Options, report func([]File) error) error {
	root, err := os.OpenRoot(opts.Dir)
	if err != nil {
		return marketplace.Unreadable(err)
	}
	defer func() { _ = root.Close() }()
	cfg, err := readSnapshot(root, projectconfig.Path)
	if cfg.info != nil {
		return errors.New(".cech/config.toml already exists; use cech enable or cech upgrade")
	}
	if err != nil {
		return fmt.Errorf("%s: %w", projectconfig.Path, err)
	}

	src, err := readRelease(ctx, opts.Source, opts.Ref)
	if err != nil {
		return err
	}
	changes, err := edits(root, src, cfg)
	if err != nil {
		return err
	}
	files := make([]File, 0, len(changes))
	for _, edit := range changes {
		change := "create"
		if edit.before.info != nil {
			change = "update"
		}
		files = append(files, File{Path: edit.path, Change: change})
	}
	if opts.DryRun {
		return report(files)
	}
	tx := transaction{root: root, edits: changes}
	defer tx.clean()
	if err := tx.stage(); err != nil {
		return err
	}
	return tx.apply(func() error { return report(files) })
}

func edits(root *os.Root, src release, cfg snapshot) ([]edit, error) {
	config := projectconfig.Initial(src.namespace, src.Pin)
	got, err := projectconfig.Read(config)
	if err != nil {
		return nil, fmt.Errorf("%s did not read back: %w", projectconfig.Path, err)
	}
	if len(got.Marketplaces) != 1 || got.Marketplaces[src.namespace] != src.Pin || len(got.Enable[src.namespace]) != 0 {
		return nil, fmt.Errorf("%s did not read back with the requested pin", projectconfig.Path)
	}

	changes := []edit{{path: projectconfig.Path, before: cfg, after: config}}
	var errs []error
	for _, harness := range []struct {
		path   string
		render func([]byte, string, string, projectconfig.Pin, []string) ([]byte, []string, error)
	}{
		{claudecode.SettingsPath, claudecode.InitSettings},
		{codex.SettingsPath, codex.InitSettings},
	} {
		before, err := readSnapshot(root, harness.path)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", harness.path, err))
			continue
		}
		content, conflicts, err := harness.render(before.content, src.namespace, src.catalogue, src.Pin, src.plugins)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", harness.path, err))
			continue
		}
		for _, key := range conflicts {
			errs = append(errs, fmt.Errorf("%s: existing key %s", harness.path, key))
		}
		if len(conflicts) == 0 && !bytes.Equal(before.content, content) {
			changes = append(changes, edit{path: harness.path, before: before, after: content})
		}
	}
	return changes, errors.Join(errs...)
}
