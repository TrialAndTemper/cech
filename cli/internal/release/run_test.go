package main

import (
	"strings"
	"testing"
)

// execRun keeps the process's environment and lets a command's env
// override it, which the build relies on for each target's settings.
func TestExecRunEnv(t *testing.T) {
	t.Setenv("GOFLAGS", "-tags=outer")
	t.Setenv("GOAMD64", "v3")
	out, err := execRun(t.Context(), command{name: "go", args: []string{"env", "GOFLAGS", "GOAMD64"}, env: []string{"GOFLAGS=-tags=inner"}})
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(string(out)); len(got) != 2 || got[0] != "-tags=inner" || got[1] != "v3" {
		t.Errorf("go env printed %q; want -tags=inner, then v3", out)
	}
}
