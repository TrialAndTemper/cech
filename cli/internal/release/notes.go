package main

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	// noChanges is the notes of a release with no commit a user notices.
	noChanges = "No changes that users notice."
	// firstRelease is the notes of the first release, and of the first
	// final release: before a first release no one relies on
	// the CLI (ADR 24 item 6), so its history is left out.
	firstRelease = "The first release of `cech`."
)

// notes prints the release notes for pl: git-cliff's list of the
// commits after pl.previous up to pl.commit that change cli/, or
// firstRelease when there is no pl.previous, and, when repoURL is set,
// a link to the install guide at pl.commit.
func (p *program) notes(ctx context.Context, pl plan, repoURL string) error {
	body := firstRelease
	if pl.previous != "" {
		var err error
		if body, err = p.changes(ctx, pl); err != nil {
			return err
		}
	}
	if repoURL != "" {
		body += fmt.Sprintf("\n\nTo install `cech` and verify its checksum, follow [Install cech](%s/blob/%s/docs/guides/install-cech.md).",
			strings.TrimSuffix(repoURL, "/"), pl.commit)
	}
	_, err := fmt.Fprintln(p.stdout, body)
	return err
}

// changes returns git-cliff's list of the commits after pl.previous up
// to pl.commit that change cli/, or noChanges when it lists none.
func (p *program) changes(ctx context.Context, pl plan) (string, error) {
	// git-cliff splits the range at each tag that matches the pattern,
	// so a final release's notes ignore the pre-releases since the last
	// final release, and run from that release. Only tags that name a
	// version count, as in plan.
	pattern := `^` + tagPrefix + finalForm + `$`
	if !pl.version.final() {
		pattern = `^` + tagPrefix + finalForm + `(?:` + rcForm + `)?$`
	}
	out, err := p.run(ctx, command{dir: p.root, name: "git-cliff", args: []string{
		"--config", filepath.Join(p.root, ".github", "cliff.toml"),
		"--include-path", "cli/**",
		"--tag-pattern", pattern,
		"--tag", pl.version.tag(),
		"--strip", "all",
		"refs/tags/" + pl.previous + ".." + pl.commit,
	}})
	if err != nil {
		return "", err
	}
	body := strings.TrimSpace(string(out))
	if body == "" {
		body = noChanges
	}
	return body, nil
}
