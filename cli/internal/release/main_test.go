package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"help"}, {"plan", "-h"}} {
		var out, errOut bytes.Buffer
		if code := runMain(t.Context(), args, &out, &errOut, failRun(t)); code != 0 || strings.Count(errOut.String(), "usage:") != 1 {
			t.Errorf("%q: exit %d, stderr %q; want exit 0 with the usage once", args, code, errOut.String())
		}
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{
		nil,
		{"publish"},
		{"plan", "--version", "0.1.0"},
		{"build"},
		{"build", "--version", "0.1.0", "extra"},
		{"notes", "--version", "0.1.0", "--commit", "HEAD", "--out", "x"},
	} {
		var out, errOut bytes.Buffer
		if code := runMain(t.Context(), args, &out, &errOut, failRun(t)); code != 2 || strings.Count(errOut.String(), "usage:") != 1 {
			t.Errorf("%q: exit %d, stderr %q; want exit 2 with the usage once", args, code, errOut.String())
		}
	}
}

// failRun returns a runFunc that fails the test if the program runs
// anything.
func failRun(t *testing.T) runFunc {
	t.Helper()
	return func(_ context.Context, c command) ([]byte, error) {
		t.Errorf("ran %s", c)
		return nil, errors.New("unexpected command")
	}
}
