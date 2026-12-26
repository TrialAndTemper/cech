#!/usr/bin/env bats
# shellcheck shell=bats
# shellcheck disable=SC2154 # bats sets BATS_*, status and output; helpers.bash sets SRC
# Tests of scripts/check-go, the script behind the CLI's Go gates; the
# CLI itself is tested by go test in cli/. As CONTRIBUTING.md asks of gate tests,
# each case guards a way the gates could pass when they should fail,
# where review would likely miss it, and says which. The rest of the script was
# checked by hand when it was added.
#
# Requires: bats (version in mise.toml), and the tools that check-go
# requires.

load helpers

setup_file() {
  setup_suite_env
  download_go_modules
  export TEMPLATE="${BATS_FILE_TMPDIR}/template"
  local f
  mkdir -p "${TEMPLATE}/scripts"
  cp -- "${SRC}/scripts/check-go" "${TEMPLATE}/scripts/"
  cp -R -- "${SRC}/scripts/lib" "${TEMPLATE}/scripts/"
  git -C "${SRC}" ls-files -- cli .github/go-notices > "${BATS_FILE_TMPDIR}/tracked"
  while IFS= read -r f; do
    if [[ -f ${SRC}/${f} ]]; then
      mkdir -p -- "$(dirname -- "${TEMPLATE}/${f}")"
      cp -p -- "${SRC}/${f}" "${TEMPLATE}/${f}"
    fi
  done < "${BATS_FILE_TMPDIR}/tracked"
}

setup() {
  use_template
  # Keep go off the network: a case that needs a module fails at once.
  export GOPROXY=off
}

# run_go <mode> [args...]: run the Go check.
run_go() {
  run "${REPO}/scripts/check-go" "$@"
}

# plant <path> <text>: write a file under the module.
plant() {
  mkdir -p -- "$(dirname -- "${REPO}/cli/$1")"
  printf '%s' "$2" > "${REPO}/cli/$1"
}

# Lint

# Guards a golangci-lint bump that stops errcheck reporting, and a check
# the script skips after an earlier one's finding.
@test "lint runs every check after a finding" {
  plant internal/bad/bad.go 'package bad

import (
	"fmt"
	"os"
)

// Bad prints a string as a number.
func Bad() { fmt.Printf("%d\n", "x") }

// Remove drops its error.
func Remove() { os.Remove("x") }
'
  printf '\nrequire example.com/unused v1.0.0\n' >> "${REPO}/cli/go.mod"
  run_go lint
  assert_status 1
  assert_output_has "fmt.Printf format %d has arg"
  assert_output_has "(errcheck)"
  assert_output_has "-require example.com/unused v1.0.0"
}

# Licences

# Guards a check of the host's dependencies only, which misses a module
# that only another release target builds in: mousetrap, Apache-2.0, is
# built in only on Windows. bats does not run on Windows, so the host
# never has it.
@test "licenses checks every release target" {
  sed 's/,Apache-2.0//' "${REPO}/scripts/check-go" > "${BATS_TEST_TMPDIR}/check-go"
  cp -- "${BATS_TEST_TMPDIR}/check-go" "${REPO}/scripts/check-go"
  run_go licenses
  assert_status 1
  assert_output_has "github.com/inconshreveable/mousetrap"
}

# Guards a Go upgrade merged without its notices file, which only the
# next release would find.
@test "licenses finds the Go notices file missing" {
  local notices
  notices=".github/go-notices/$(GOTOOLCHAIN=local go -C "${REPO}/cli" env GOVERSION).txt"
  mv -- "${REPO}/${notices}" "${REPO}/.github/go-notices/go1.0.0.txt"
  run_go licenses
  assert_status 1
  assert_output_has "${notices} is missing"
}

# Guards vuln checking only the host's target, which would let a
# vulnerability in code built only for another system pass vuln.yml and
# a release.
@test "vuln checks every release target" {
  # shellcheck disable=SC2016 # the fake expands them when it runs
  fake_tool govulncheck '[ "${GOOS}/${GOARCH}" != windows/arm64 ] || { echo "found for windows/arm64"; exit 3; }'
  run_go vuln
  assert_status 1
  assert_output_has "found for windows/arm64"
}

# Guards a target added to the release workflow alone, whose modules
# lint:licenses and vuln would then never check.
@test "release targets match the release workflow" {
  local want got
  want=$(sed -n "s/^RELEASE_TARGETS='\(.*\)'$/\1/p" "${SRC}/scripts/check-go")
  got=$(sed -n 's/^ *for target in \(.*\); do$/\1/p' "${SRC}/.github/workflows/release-cli.yml")
  [ -n "${want}" ]
  [ "${got}" = "${want}" ]
}

# Format

# Guards a golangci-lint bump after which fmt --diff exits 0 on a diff.
@test "format finding" {
  plant internal/bad/bad.go 'package bad
// Bad is badly formatted.
var  Bad = 1
'
  run_go format
  assert_status 1
  assert_output_has "internal/bad/bad.go"
}

# Test

# Guards the exit status of go test lost under dash or macOS sh, which
# would let every Go test fail unseen. bats does not run on Windows, so
# Git Bash is not covered here.
@test "failing test" {
  plant internal/bad/bad_test.go 'package bad

import "testing"

func TestFails(t *testing.T) { t.Fatal("planted failure") }
'
  run_go test
  assert_status 1
  assert_output_has "planted failure"
  assert_output_has "go: test findings"
}

# Guards GOTOOLCHAIN=local lost from check-go, which shows only when a
# later go.mod bump makes go download a newer toolchain and run it
# instead of the pinned one.
@test "the pinned Go runs, not one go would download" {
  # go stops before it builds anything, which this script counts as a
  # finding, as it does code that does not build.
  sed 's/^go .*/go 1.999.0/' "${REPO}/cli/go.mod" > "${BATS_TEST_TMPDIR}/go.mod"
  cp -- "${BATS_TEST_TMPDIR}/go.mod" "${REPO}/cli/go.mod"
  GOTOOLCHAIN=auto run_go test
  assert_status 1
  assert_output_has "GOTOOLCHAIN=local"
}

# Generated files

# fake_cech_first: put a cech that passes everything first on PATH, as
# an older release a contributor installed might.
fake_cech_first() {
  mkdir -p -- "${BATS_TEST_TMPDIR}/bin"
  printf '#!/bin/sh\nexit 0\n' > "${BATS_TEST_TMPDIR}/bin/cech"
  chmod 755 "${BATS_TEST_TMPDIR}/bin/cech"
  PATH="${BATS_TEST_TMPDIR}/bin:${PATH}"
}

# Guards the gate running a cech found on PATH, such as an older release
# a contributor installed, instead of the one built from the checkout:
# the verdict would then depend on the machine, and a stale cech could
# pass where the checkout's build fails.
@test "build runs the cech built from the checkout, not one on PATH" {
  fake_cech_first
  cp -R -- "${REPO}/cli/internal/app/testdata/build/acme/in/." "${REPO}/"
  run_go build
  assert_status 1
  assert_output_has "update .claude-plugin/marketplace.json"
  assert_output_has "go: build findings"
  assert_output_has "mise run build:fix"
}

# Guards the eval gate running a cech found on PATH, which could pass
# eval cases that the checkout's cech fails, as the build case above
# guards cech build.
@test "evals runs the cech built from the checkout, not one on PATH" {
  fake_cech_first
  cp -R -- "${REPO}/cli/internal/app/testdata/eval/complete/." "${REPO}/"
  rm -- "${REPO}/evals/writing/cech-example/cech-example-control/cech.toml"
  run_go evals
  assert_status 1
  assert_output_has "cech-example-control: has no cech.toml"
  assert_output_has "go: evals findings"
}

# Guards the validator gate using a stale cech on PATH or swallowing
# the checkout's finding when invoked from outside the fixture root.
@test "validate runs the cech built from the checkout on the marketplace" {
  fake_cech_first
  cp -R -- "${REPO}/cli/internal/app/testdata/validate/extension/." "${REPO}/"
  printf '{"name":"acme-guide"}\n' > "${REPO}/plugins/brand/acme-guide/plugin.json"
  run_go validate
  assert_status 1
  assert_output_has "plugins/brand/acme-guide/plugin.json: error:"
  assert_output_has "go: validate findings"
}

# fake_go: a fake go on linux/amd64 with cgo on, whose race runtime
# builds; it prints the arguments of any other command.
fake_go() {
  # shellcheck disable=SC2016 # the fake expands them when it runs
  fake_tool go 'case "$1:${2:-}" in
  env:CGO_ENABLED) echo 1 ;;
  env:GOOS) echo linux ;;
  env:GOARCH) echo amd64 ;;
  build:-race) ;;
  *) printf "%s\\n" "$*" ;;
esac'
}

# Guards a change to check-go that drops -race on linux/amd64 with cgo
# on: a reviewer without cgo or a race detector sees no difference, and
# an accidental drop prints nothing.
@test "tests run with -race where cgo is on" {
  fake_go
  run_go test
  assert_status 0
  assert_output_has "test -race ./..."
}
