package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// command is one run of an external program.
type command struct {
	// dir is the working directory.
	dir string
	// env holds NAME=value pairs added to the process's environment,
	// overriding any it has.
	env  []string
	name string
	args []string
}

// String returns c as a reader would type it, for messages and tests.
func (c command) String() string {
	return strings.Join(append([]string{c.name}, c.args...), " ")
}

// runFunc runs c and returns what it printed on stdout. Tests replace
// it to see the commands the program would run.
type runFunc func(ctx context.Context, c command) ([]byte, error)

// exitError is a program that ran and exited other than 0.
type exitError struct {
	cmd    command
	code   int
	stderr string
}

func (e *exitError) Error() string {
	msg := fmt.Sprintf("%s: exit status %d", e.cmd, e.code)
	if e.stderr != "" {
		msg += ": " + e.stderr
	}
	return msg
}

// execRun runs c as a real process.
func execRun(ctx context.Context, c command) ([]byte, error) {
	// The program runs only git, go, go-licenses, git-cliff and the cech
	// it has just built, with arguments it builds itself.
	cmd := exec.CommandContext(ctx, c.name, c.args...) //nolint:gosec // see above
	cmd.Dir = c.dir
	cmd.Env = append(os.Environ(), c.env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := errors.AsType[*exec.ExitError](err); ok {
			return out, &exitError{cmd: c, code: exit.ExitCode(), stderr: strings.TrimSpace(stderr.String())}
		}
		return out, fmt.Errorf("%s: %w", c, err)
	}
	return out, nil
}

// exitCode returns the exit status of a program that ran, or -1 when
// err is not an exitError.
func exitCode(err error) int {
	if exit, ok := errors.AsType[*exitError](err); ok {
		return exit.code
	}
	return -1
}
