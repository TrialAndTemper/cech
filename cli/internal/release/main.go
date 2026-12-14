// Command release builds and checks releases of the cech CLI (ADR
// 26). It is a tool of this repository, not part of cech: the
// release workflow runs it through `mise run release:cli`, and a
// maintainer can run it the same way.
//
//	release plan  --version V --commit C [--main REF]
//	release notes --version V --commit C [--main REF] [--repo URL]
//	release build --version V [--out DIR] [--expect FILE]
//
// plan checks that C is on the main branch and holds the newest
// earlier CLI release, that V is above every earlier CLI release, and,
// unless V's tag already points to C, that C is the newest commit of
// the main branch; it prints NAME=value lines for the workflow.
//
// notes prints the release notes. It runs after plan, when the main
// branch may have moved on, so it does not need C to be the newest.
//
// build writes to DIR, relative to the repository root, the archives
// and SHA256SUMS of the commit checked out there, and with --expect
// fails unless SHA256SUMS matches FILE byte for byte.
//
// It exits 0 on success, 1 when it refuses or fails, and 2 on a usage
// error; go run, and so mise, turns every failure into 1.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// program holds what every step needs.
type program struct {
	run    runFunc
	stdout io.Writer
	// root is the repository root, and cli the module folder in it.
	root, cli string
}

const usage = `usage:
  release plan  --version V --commit C [--main REF]
  release notes --version V --commit C [--main REF] [--repo URL]
  release build --version V [--out DIR] [--expect FILE]
`

// errUsage marks a usage error, which exits 2.
var errUsage = errors.New("usage error")

func main() {
	os.Exit(runMain(context.Background(), os.Args[1:], os.Stdout, os.Stderr, execRun))
}

// runMain runs the program with args and returns its exit status.
func runMain(ctx context.Context, args []string, stdout, stderr io.Writer, run runFunc) int {
	err := dispatch(ctx, args, stdout, stderr, run)
	switch {
	case err == nil:
		return 0
	case errors.Is(err, flag.ErrHelp):
		return 0
	case errors.Is(err, errUsage):
		_, _ = fmt.Fprintf(stderr, "release: %v\n%s", err, usage)
		return 2
	default:
		_, _ = fmt.Fprintf(stderr, "release: %v\n", err)
		return 1
	}
}

func dispatch(ctx context.Context, args []string, stdout, stderr io.Writer, run runFunc) error {
	if len(args) == 0 {
		return fmt.Errorf("%w: no step given", errUsage)
	}
	step := args[0]
	if step == "-h" || step == "--help" || step == "help" {
		_, _ = fmt.Fprint(stderr, usage)
		return flag.ErrHelp
	}
	fs := flag.NewFlagSet("release "+step, flag.ContinueOnError)
	// Errors and the usage text come from runMain, so they are not
	// printed twice; only -h prints the flags.
	fs.SetOutput(io.Discard)
	versionArg := fs.String("version", "", "the version to release, X.Y.Z or X.Y.Z-rc.N")
	var commit, mainRef, repo, out, expect *string
	switch step {
	case "plan", "notes":
		commit = fs.String("commit", "", "the commit to release, which plan needs to be the newest of the main branch")
		mainRef = fs.String("main", "refs/remotes/origin/main", "the branch or commit that the commit must be on, and for plan the newest commit of")
		if step == "notes" {
			repo = fs.String("repo", "", "the repository's web address, for the link to the install guide")
		}
	case "build":
		out = fs.String("out", "dist", "the folder for the archives, relative to the repository root")
		expect = fs.String("expect", "", "the SHA256SUMS of another build, which this one must match")
	default:
		return fmt.Errorf("%w: unknown step %q", errUsage, step)
	}
	if err := fs.Parse(args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			_, _ = fmt.Fprint(stderr, usage)
			fs.SetOutput(stderr)
			fs.PrintDefaults()
			return err
		}
		return fmt.Errorf("%w: %w", errUsage, err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("%w: unexpected argument %q", errUsage, fs.Arg(0))
	}
	if *versionArg == "" {
		return fmt.Errorf("%w: --version is required", errUsage)
	}
	if commit != nil && *commit == "" {
		return fmt.Errorf("%w: --commit is required", errUsage)
	}

	p := &program{run: run, stdout: stdout}
	top, err := run(ctx, command{name: "git", args: []string{"rev-parse", "--show-toplevel"}})
	if err != nil {
		return err
	}
	p.root = filepath.Clean(strings.TrimSpace(string(top)))
	p.cli = filepath.Join(p.root, "cli")

	switch step {
	case "build":
		return p.build(ctx, *versionArg, *out, *expect)
	default:
		pl, err := p.makePlan(ctx, *versionArg, *commit, *mainRef, step == "plan")
		if err != nil {
			return err
		}
		if step == "plan" {
			return pl.write(p)
		}
		return p.notes(ctx, pl, *repo)
	}
}
