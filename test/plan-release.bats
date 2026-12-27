#!/usr/bin/env bats
# shellcheck shell=bats
# shellcheck disable=SC2154 # bats sets BATS_*, status and output; helpers.bash sets SRC
# Tests of scripts/plan-release, which checks a CLI release's version.
# As CONTRIBUTING.md asks of the scripts' tests, each case guards a way
# a release could be made at a wrong version or with wrong notes, that
# review would likely miss, and says which.
#
# The template's tags are cli/v0.1.0-rc.1, cli/v0.1.0, cli/v0.2.0-rc.2,
# and cli/vx and cli/v0.10.0-beta.1, which name no version.
#
# Requires: bats (version in mise.toml) and git.

load helpers

setup_file() {
  setup_suite_env
  export TEMPLATE="${BATS_FILE_TMPDIR}/template"
  REPO=${TEMPLATE}
  mkdir -p "${REPO}/scripts/lib"
  cp -- "${SRC}/scripts/plan-release" "${REPO}/scripts/"
  cp -- "${SRC}/scripts/lib/common.sh" "${REPO}/scripts/lib/"
  commit_template
  local t
  for t in cli/v0.1.0-rc.1 cli/v0.1.0 cli/v0.2.0-rc.2 cli/vx cli/v0.10.0-beta.1; do
    g tag "${t}"
  done
}

setup() {
  use_template
}

# plan <version>: run the case's copy of plan-release.
plan() {
  run "${REPO}/scripts/plan-release" "$1"
}

# Guards a version that its tag, the release's title or Go's module
# versions would read differently, or that a newline would slip past a
# check that reads lines.
@test "plan-release refuses a version of another form" {
  local v
  for v in 0.2 01.2.0 1.2.0-rc.0 1.2.0-beta.1 v1.2.0 -h "$(printf '1.2.0\n1.2.0')" ''; do
    plan "${v}"
    assert_status 1 || {
      printf 'version: %s\n' "${v}"
      return 1
    }
    assert_output_has "is not X.Y.Z or X.Y.Z-rc.N"
  done
}

# Guards a second release of the highest version, which the order
# check lets through and the tag ruleset and immutable releases would
# refuse only after the build and approval.
@test "plan-release refuses a version whose tag exists" {
  plan 0.2.0-rc.2
  assert_status 1
  assert_output_has "cli/v0.2.0-rc.2 exists"
}

# Guards SemVer order: a pre-release below its release, numbers compared
# as numbers, not text, and tags that name no version left out.
@test "plan-release takes only a version above every earlier release" {
  local v
  for v in 0.0.9 0.1.1 0.2.0-rc.1; do
    plan "${v}"
    assert_status 1 || {
      printf 'version: %s\n' "${v}"
      return 1
    }
    assert_output_has "is not above cli/v0.2.0-rc.2"
  done
  for v in 0.2.0-rc.10 0.2.0 0.10.0; do
    plan "${v}"
    assert_status 0 || {
      printf 'version: %s\n' "${v}"
      return 1
    }
  done
}

# Guards notes that start from the wrong release, as the reference
# page's Notes section sets them.
@test "plan-release prints the release the notes start from" {
  plan 0.2.0
  assert_status 0
  assert_output_is "$(printf 'version=0.2.0\nprevious=0.1.0')"
  plan 0.2.0-rc.3
  assert_output_is "$(printf 'version=0.2.0-rc.3\nprevious=0.2.0-rc.2')"
  g tag -d cli/v0.1.0 cli/v0.2.0-rc.2 > /dev/null
  plan 0.1.0
  assert_output_is "$(printf 'version=0.1.0\nprevious=0.1.0-rc.1')"
  g tag -d cli/v0.1.0-rc.1 > /dev/null
  plan 0.1.0
  assert_output_is "$(printf 'version=0.1.0\nprevious=')"
}
