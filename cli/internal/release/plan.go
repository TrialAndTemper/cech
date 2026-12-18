package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// plan is what a release of the CLI will do, checked before anything
// is built or tagged.
type plan struct {
	version version
	// commit is the full hash of the commit to release.
	commit string
	// previous is the release tag the notes start after: the highest
	// final release below version for a final release, or the highest
	// release of either kind for a pre-release; empty for the first.
	previous string
	// exists is true when version's tag already points to commit, as
	// when a release is run again after it was published.
	exists bool
	// tags are the names of the other CLI release tags the plan saw,
	// sorted, only those that name a version: a tag such as cli/v1/x
	// plays no part, whoever made it. The publish job refuses to publish
	// if the host has other CLI release tags by then.
	tags []string
}

// makePlan checks that commitArg names a commit of mainRef, its newest
// when tip is true, which holds the newest CLI release, and that
// versionArg is above every earlier CLI release, and returns the plan.
// A version whose tag already points to commitArg skips the
// newest-commit check and ignores releases above it, so the commit
// need hold only the newest release below it.
func (p *program) makePlan(ctx context.Context, versionArg, commitArg, mainRef string, tip bool) (plan, error) {
	v, err := parseVersion(versionArg)
	if err != nil {
		return plan{}, err
	}
	commit, err := p.resolveCommit(ctx, commitArg)
	if err != nil {
		return plan{}, err
	}
	main, err := p.resolveCommit(ctx, mainRef)
	if err != nil {
		return plan{}, fmt.Errorf("%w; fetch the main branch first", err)
	}
	_, err = p.run(ctx, command{dir: p.root, name: "git", args: []string{"merge-base", "--is-ancestor", commit, main}})
	switch {
	case exitCode(err) == 1:
		return plan{}, fmt.Errorf("commit %s is not on %s", commit, mainRef)
	case err != nil:
		return plan{}, err
	}

	tags, err := p.releaseTags(ctx)
	if err != nil {
		return plan{}, err
	}
	pl := plan{version: v, commit: commit}
	for _, name := range slices.Sorted(maps.Keys(tags)) {
		if _, ok := parseTag(name); ok && name != v.tag() {
			pl.tags = append(pl.tags, name)
		}
	}
	if tagCommit, ok := tags[v.tag()]; ok {
		if tagCommit != commit {
			return plan{}, fmt.Errorf("%s already points to %s, not %s; if its release was published, release the next version, or else start a run with that commit, as the release guide says", v.tag(), tagCommit, commit)
		}
		// The checks below held when the tag was made; a later
		// release must not keep this one from being finished.
		pl.exists = true
	}
	// Every commit of a pull request lands on main, but CI and review
	// see only the last one whole.
	if tip && !pl.exists && commit != main {
		return plan{}, fmt.Errorf("commit %s is not the newest commit of %s, %s; release that one", commit, mainRef, main)
	}
	var prev, newest version
	newestTag := ""
	// Sorted, so a refusal names the same tag on every run.
	for _, name := range pl.tags {
		// pl.tags holds only names parseTag accepts, other than v's.
		t, _ := parseTag(name)
		if !t.less(v) {
			if pl.exists {
				continue
			}
			return plan{}, fmt.Errorf("%s is not above every earlier CLI release: %s exists", v, name)
		}
		if newestTag == "" || newest.less(t) {
			newest, newestTag = t, name
		}
		if (v.final() && !t.final()) || (pl.previous != "" && t.less(prev)) {
			continue
		}
		prev, pl.previous = t, name
	}
	if newestTag != "" {
		_, err = p.run(ctx, command{dir: p.root, name: "git", args: []string{"merge-base", "--is-ancestor", tags[newestTag], commit}})
		switch {
		case exitCode(err) == 1:
			return plan{}, fmt.Errorf("commit %s does not hold %s, the newest CLI release; release a commit after it", commit, newestTag)
		case err != nil:
			return plan{}, err
		}
	}
	return pl, nil
}

// resolveCommit returns the full hash of the commit that ref names.
func (p *program) resolveCommit(ctx context.Context, ref string) (string, error) {
	out, err := p.run(ctx, command{dir: p.root, name: "git", args: []string{"rev-parse", "--verify", "--quiet", "--end-of-options", ref + "^{commit}"}})
	if err != nil {
		if exitCode(err) == 1 {
			return "", fmt.Errorf("%q does not name a commit", ref)
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// releaseTags returns each tag matching cli/v* with the commit it
// points to.
func (p *program) releaseTags(ctx context.Context) (map[string]string, error) {
	out, err := p.run(ctx, command{dir: p.root, name: "git", args: []string{
		"for-each-ref", "--format=%(refname:strip=2)%09%(objectname)%09%(*objectname)", "refs/tags/cli/v*",
	}})
	if err != nil {
		return nil, err
	}
	tags := map[string]string{}
	for line := range strings.Lines(string(out)) {
		fields := strings.Split(strings.TrimRight(line, "\n"), "\t")
		if len(fields) != 3 {
			return nil, fmt.Errorf("git for-each-ref printed %q", line)
		}
		// An annotated tag points to a tag object; its commit is the
		// object that tag points to.
		commit := fields[1]
		if fields[2] != "" {
			commit = fields[2]
		}
		tags[fields[0]] = commit
	}
	return tags, nil
}

// write prints pl to p's stdout as NAME=value lines, the form GitHub
// Actions reads from a step's output file.
func (pl plan) write(p *program) error {
	_, err := fmt.Fprintf(p.stdout, "version=%s\ntag=%s\ncommit=%s\nprevious=%s\nexists=%t\nprerelease=%t\ntags=%s\n",
		pl.version, pl.version.tag(), pl.commit, pl.previous, pl.exists, !pl.version.final(), strings.Join(pl.tags, ","))
	return err
}
