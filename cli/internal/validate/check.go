// Package validate checks a marketplace against CECH and Agent Skills rules.
package validate

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
)

// Finding is a validation error or warning in a path from the marketplace root.
type Finding struct {
	Path     string   `json:"path"`
	Severity Severity `json:"severity"`
	Message  string   `json:"message"`
}

// Severity says whether a Finding fails validation.
type Severity string

// Severity values for a Finding.
const (
	Error   Severity = "error"
	Warning Severity = "warning"
)

// Check validates the sources in root. It returns findings and any source
// errors from loading the marketplace or reading files during validation.
// Findings are sorted by path, then message.
func Check(root *os.Root) ([]Finding, error) {
	fsys := root.FS()
	m, loadErr := marketplace.Inspect(fsys)
	c := checker{root: root, fsys: fsys, findings: []Finding{}, reported: loadErrorPaths(loadErr)}
	loadErr = c.skillFindings(m, loadErr)
	if namespace := m.Data.Namespace; namespace != "" {
		categories := slices.Concat(marketplace.CECHCategories, m.Data.Categories)
		for _, name := range m.CategoryDirs {
			if !slices.ContainsFunc(categories, func(category marketplace.Category) bool { return category.Name == name }) {
				c.fail(path.Join("plugins", name), "category %q is not defined by CECH or this marketplace", name)
			}
		}
	}
	for _, p := range m.Plugins {
		if prefix := m.Data.Namespace + "-"; m.Data.Namespace != "" && !strings.HasPrefix(p.Name, prefix) {
			c.fail(p.Dir(), "plugin name must start with %q", prefix)
		}
		c.checkLayout(p)
		managedBy := c.checkManifest(m.Data, p)
		if p.Skill != nil {
			c.checkSkill(p, managedBy, m.Data)
		} else {
			// The other Markdown in the skill folder can still be read.
			c.checkLinks(p.SkillPath(), "", false)
		}
	}
	slices.SortStableFunc(c.findings, func(a, b Finding) int {
		return cmp.Or(strings.Compare(a.Path, b.Path), strings.Compare(a.Message, b.Message))
	})
	return c.findings, errors.Join(loadErr, errors.Join(c.errs...))
}

// skillFindings turns the loader's rejections of a plugin's SKILL.md,
// such as a missing file, frontmatter or description, into findings, as
// they break rules the reference lists. It returns the other errors, and
// a SKILL.md it could not read stays a source error.
func (c *checker) skillFindings(m *marketplace.Marketplace, loadErr error) error {
	skills := map[string]bool{}
	for _, p := range m.Plugins {
		skills[p.SkillPath()] = true
	}
	var rest []error
	for _, err := range leaves(loadErr) {
		pathErr, ok := errors.AsType[*marketplace.PathError](err)
		if ok && skills[pathErr.Path] && !errors.Is(err, marketplace.ErrUnreadable) {
			c.fail(pathErr.Path, "%s", pathErr.Err)
			continue
		}
		rest = append(rest, err)
	}
	return errors.Join(rest...)
}

// leaves returns err, or each error joined in it; none for nil.
func leaves(err error) []error {
	if err == nil {
		return nil
	}
	// Only a join at the top: one inside a wrap keeps the wrap's prefix.
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return []error{err}
	}
	var errs []error
	for _, e := range joined.Unwrap() {
		errs = append(errs, leaves(e)...)
	}
	return errs
}

// checker collects the results of the checks. Each check method records
// findings with fail and warn and source errors with readError, and
// Check returns them all at the end; a check returns a value only when a
// later one needs it, as checkManifest does for checkSkill.
type checker struct {
	root     *os.Root
	fsys     fs.FS
	findings []Finding
	errs     []error
	// reported holds the paths that already have a source error, from
	// the loader or an earlier walk, so each is reported once.
	reported map[string]bool
}

// fail records an error finding.
func (c *checker) fail(file, format string, args ...any) {
	c.findings = append(c.findings, Finding{file, Error, fmt.Sprintf(format, args...)})
}

// warn records a warning finding.
func (c *checker) warn(file, format string, args ...any) {
	c.findings = append(c.findings, Finding{file, Warning, fmt.Sprintf(format, args...)})
}

// readError records a source error for file, unless file has one.
func (c *checker) readError(file string, err error) {
	if c.reported[file] {
		return
	}
	c.reported[file] = true
	c.errs = append(c.errs, &marketplace.PathError{Path: file, Err: marketplace.ReadError(err)})
}

// loadErrorPaths returns the paths of the loader's errors, each from the
// PathError that holds it, so the check never depends on their messages.
func loadErrorPaths(err error) map[string]bool {
	paths := map[string]bool{}
	for _, err := range leaves(err) {
		if pathErr, ok := errors.AsType[*marketplace.PathError](err); ok {
			paths[pathErr.Path] = true
		}
	}
	return paths
}

func (c *checker) checkLayout(p marketplace.Plugin) {
	forbidden := path.Join(p.Dir(), "plugin.json")
	err := fs.WalkDir(c.fsys, p.Dir(), func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			c.readError(file, err)
			return nil
		}
		// Names are compared ignoring case too, since a harness on a
		// case-insensitive file system reads Plugin.json as plugin.json.
		base := path.Base(file)
		switch {
		case strings.EqualFold(file, forbidden):
			// codex-root-plugin-manifest in the harness data file (ADR 10
			// item 1).
			c.fail(file, "remove the manifest at the plugin root, where it makes Codex leave out the plugin's hooks; the manifest belongs in %s", marketplace.ManifestFile)
		case !entry.IsDir() && strings.EqualFold(file, p.ManifestPath()) && file != p.ManifestPath():
			c.fail(file, "name the plugin manifest %s, in lower case", marketplace.ManifestFile)
		case entry.IsDir() || file == p.SkillPath():
		case base == "SKILL.md":
			c.fail(file, "the only skill must be at %s", p.SkillPath())
		case strings.EqualFold(base, "SKILL.md") && path.Dir(path.Dir(file)) == path.Join(p.Dir(), "skills"):
			// A case-insensitive file system lets the loader read
			// SKILL.md from this file, where others would not find it.
			// Elsewhere, such a file is an ordinary Markdown file.
			c.fail(file, "name the skill file SKILL.md, in capitals, and put the only skill at %s", p.SkillPath())
		}
		return nil
	})
	if err != nil {
		c.readError(p.Dir(), err)
	}
}
