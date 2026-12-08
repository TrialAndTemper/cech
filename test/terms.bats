#!/usr/bin/env bats
# shellcheck shell=bats
# shellcheck disable=SC2154 # bats sets BATS_*, status and output; helpers.bash sets SRC
# Tests of scripts/check-terms, the term check (ADR 4). As CONTRIBUTING.md asks
# of gate tests, each case guards a way the check could pass when it
# should fail, where review would likely miss it, and says which. A few
# guard the reverse, a check that stops a clean push and so teaches
# people to skip the hook with --no-verify. The other ways were checked
# by hand when their cases were dropped. Every case also checks that the
# output never shows the private term. Values the check would flag in
# this file are built at run time.
#
# Requires: bats (version in mise.toml), git >= 2.28 (init -b), and what
# check-terms requires.

load helpers

readonly CORP=bigcorp

setup_file() {
  setup_suite_env
  export SECRET="zq-$$-planted"
  WIDE="zq$(printf '\305\202')$$"
  export WIDE

  export TEMPLATE="${BATS_FILE_TMPDIR}/template"
  REPO=${TEMPLATE}
  mkdir -p "${REPO}/scripts"
  cp -- "${SRC}/scripts/check-terms" "${REPO}/scripts/"
  cp -R -- "${SRC}/scripts/lib" "${REPO}/scripts/"
  cp -R -- "${SRC}/checks" "${REPO}/"
  printf 'Quuxly Cloud\nZorp++\n' >> "${REPO}/checks/terms/names.txt"
  commit_template
}

setup() {
  use_template
  printf '# test list\n%s\n' "${SECRET}" > "${BATS_TEST_TMPDIR}/private.txt"
  export CECH_PRIVATE_TERMS="${BATS_TEST_TMPDIR}/private.txt"
  unset GITHUB_HEAD_REF
}

# run_terms [terms args...]: run the term check; the output must never
# show the private term.
run_terms() {
  run "${REPO}/scripts/check-terms" "$@"
  refute_output_has "${SECRET}"
}

# plant <text>: stage a file holding text.
plant() {
  printf '%s\n' "$1" > "${REPO}/planted.md"
  g add planted.md
}

# Public tiers

# Guards a Betterleaks bump that changes how keywords or allowlists match,
# so that a rule in checks/terms/rules.toml stops reporting its shape,
# an allowlisted address hides another on its line, or the inline
# marker hides a hit on another line.
@test "every rule of the file tier reports its shape" {
  local acct=987654321098 guid=3f2b1c4d-5e6f-4a7b-8c9d-0e1f2a3b4c5d rule
  # Line 8 ends in the allowlisted address, so that an allowlist applied
  # to the whole line would hide the other one.
  printf '%s\n' "Write to jane@${CORP}.com." \
    "git clone git@gitlab.${CORP}.com:team/repo.git" \
    "arn:aws:iam::${acct}:role/deploy" \
    "/subscriptions/${guid}/resourceGroups/rg" \
    "https://console.cloud.google.com/home?project=${CORP}-prod-42" \
    "https://bucket.example/f?X-Amz-""Signature=0123456789abcdef0123" \
    "jane_${CORP}.com#EXT""#@tenant" \
    "Write to bob@${CORP}.com or a@sub.example.com" \
    "Write to eve@${CORP}.com." "ok cech-terms: allow a reason" > "${REPO}/planted.md"
  g add planted.md
  run_terms --staged
  assert_status 1
  for rule in 1:email 2:email 3:aws-arn 4:azure-subscription 5:gcp-project \
    6:signed-url 7:sso-user 8:email 9:email; do
    assert_output_has "planted.md:${rule%%:*}: ${rule#*:}:"
  done
}

# Guards BSD sed on macOS building a name rule that misses a spelling or
# a name that ends in punctuation.
@test "names in every spelling" {
  local v
  for v in "Quuxly Cloud" "Quuxly-Cloud" "quuxly_cloud" "QuuxlyCloud" "Zorp++"; do
    plant "Runs on ${v} today."
    run_terms --staged
    # Name the spelling that broke.
    assert_status 1 || {
      echo "spelling: ${v}"
      return 1
    }
    assert_output_has "planted.md:1: name-" || {
      echo "spelling: ${v}"
      return 1
    }
  done
}

# Ignore files

# Guards an untracked root file missed by an index-only check.
@test "a root .gitleaksignore stops the check" {
  touch "${REPO}/.gitleaksignore"
  run_terms --staged
  assert_status 2
  assert_output_has "remove .gitleaksignore"
}

# Guards a tracked nested file missed by a root-only or legacy-name check.
@test "a nested .betterleaksignore stops the check" {
  mkdir -p "${REPO}/nested"
  touch "${REPO}/nested/.betterleaksignore"
  g add nested/.betterleaksignore
  rm -- "${REPO}/nested/.betterleaksignore"
  run_terms --staged
  assert_status 2
  assert_output_has "remove .betterleaksignore"
}

# Private tier

# Guards a Betterleaks bump after which --ignore-gitleaks-allow no longer
# makes it ignore the gitleaks:allow marker.
@test "the gitleaks marker hides nothing" {
  plant "see ${SECRET} here gitleaks"":allow"
  run_terms --staged
  assert_status 1
  assert_output_has "planted.md:1: private-term-2"
}

# Guards the flag continuing to cover the legacy marker but allowing
# Betterleaks' own marker to suppress findings.
@test "the betterleaks marker hides nothing" {
  plant "see ${SECRET} here betterleaks"":allow"
  run_terms --staged
  assert_status 1
  assert_output_has "planted.md:1: private-term-2"
}

# Guards a Betterleaks bump that changes how the private tier reports a hit,
# so that the public hit around the term shows the term or its location.
@test "private term inside a public hit" {
  plant "Write to jane@${SECRET}.com."
  run_terms --staged
  assert_status 1
  assert_output_has "email (location hidden)"
}

# Guards a private list saved on Windows, whose carriage returns and
# trailing spaces would leave each term matching nothing.
@test "private list with CRLF and spaces" {
  printf '# crlf list\r\n%s \r\n' "${SECRET}" > "${BATS_TEST_TMPDIR}/crlf.txt"
  plant "see ${SECRET} here"
  CECH_PRIVATE_TERMS="${BATS_TEST_TMPDIR}/crlf.txt" run_terms --staged
  assert_status 1
  assert_output_has "planted.md:1: private-term-2"
}

# Guards a list named on purpose but missing, empty, as from an unset
# shell variable, or a folder, which would let a check by hand pass
# without its private tier.
@test "a missing named list stops the check" {
  local list
  for list in "${BATS_TEST_TMPDIR}/nonexistent" '' "${BATS_TEST_TMPDIR}"; do
    CECH_PRIVATE_TERMS="${list}" run_terms --staged
    assert_status 2
    assert_output_has "CECH_PRIVATE_TERMS is set but is not a readable file"
  done
}

# Guards a named list the check cannot read failing with the shell's
# own error, which prints the list's path.
@test "an unreadable named list stops the check without its path" {
  local list="${BATS_TEST_TMPDIR}/locked.txt"
  printf 'x\n' > "${list}"
  chmod 000 "${list}"
  if [ -r "${list}" ]; then skip "this system cannot make a file unreadable"; fi
  CECH_PRIVATE_TERMS="${list}" run_terms --staged
  assert_status 2
  assert_output_has "CECH_PRIVATE_TERMS is set but is not a readable file"
  refute_output_has "locked.txt"
}

# Guards the public tiers dropped along with a missing list: in CI,
# where there is no list, public hits would then pass.
@test "no list skips only the private tier" {
  unset CECH_PRIVATE_TERMS
  plant "Write to jane@${CORP}.com."
  run_terms --staged
  assert_status 1
  assert_output_has "private tier skipped (no list)"
  assert_output_has "planted.md:1: email"
}

# Guards the list kept once per user, which the hooks of every clone and
# worktree must find without any setting.
@test "a list in the user's config folder is read" {
  unset CECH_PRIVATE_TERMS
  mkdir -p -- "${XDG_CONFIG_HOME}/cech"
  cp -- "${BATS_TEST_TMPDIR}/private.txt" "${XDG_CONFIG_HOME}/cech/private-terms.txt"
  plant "${SECRET}"
  run_terms --staged
  rm -- "${XDG_CONFIG_HOME}/cech/private-terms.txt"
  assert_status 1
  assert_output_has "planted.md:1: private-term-2"
}

# Guards a Betterleaks bump that skips a rule it cannot compile instead of
# failing, which would drop the private tier unseen.
@test "a broken private list stops the check" {
  printf '%s\na++\n' "${SECRET}" > "${BATS_TEST_TMPDIR}/broken.txt"
  plant "Write to jane@${SECRET}.com."
  CECH_PRIVATE_TERMS="${BATS_TEST_TMPDIR}/broken.txt" run_terms --staged
  assert_status 2
  assert_output_has "private tier could not run"
}

# Paths

# Guards a platform, such as macOS, or git path settings that hand a
# non-ASCII path to the scan in a form the term misses.
@test "non-ASCII private term in a path" {
  printf '%s\n' "${WIDE}" > "${BATS_TEST_TMPDIR}/wide.txt"
  printf 'Write to jane@%s.com.\n' "${CORP}" > "${REPO}/notes-${WIDE}.md"
  g add .
  CECH_PRIVATE_TERMS="${BATS_TEST_TMPDIR}/wide.txt" run_terms --staged
  assert_status 1
  assert_output_has "paths:"
  refute_output_has "${WIDE}"
}

# Guards the same for a path that only history holds.
@test "non-ASCII private term in a removed path" {
  printf '%s\n' "${WIDE}" > "${BATS_TEST_TMPDIR}/wide.txt"
  commit_and_drop "notes-${WIDE}.md" clean
  CECH_PRIVATE_TERMS="${BATS_TEST_TMPDIR}/wide.txt" run_terms
  assert_status 1
  assert_output_has "paths:"
  refute_output_has "${WIDE}"
}

# History

# Guards a Betterleaks bump after which its git scan reads --log-opts
# differently or no longer scans removed lines, and --range ignored: the
# maintainer's check before queueing would then scan the default range
# and could pass.
@test "private term added then removed, in a range" {
  commit_and_drop gone.md "note ${SECRET}"
  g update-ref refs/remotes/origin/main HEAD
  run_terms --range HEAD~2..HEAD
  assert_status 1
  assert_output_has "private-term-2 in commit"
}

# Guards CECH_RANGE ignored: in CI the gate would then check its default
# range instead of the one the workflow sets, and could pass.
@test "CECH_RANGE replaces the default range" {
  commit_and_drop gone.md "Write to jane@${CORP}.com."
  g update-ref refs/remotes/origin/main HEAD
  CECH_RANGE=HEAD~2..HEAD run_terms
  assert_status 1
  assert_output_has "gone.md:1: email in commit"
}

# Guards GITHUB_HEAD_REF unread: a pull request's branch exists only in
# CI, where the public tiers check its name.
@test "vendor name in the CI branch name" {
  GITHUB_HEAD_REF="topic-quuxly-cloud" run_terms
  assert_status 1
  assert_output_has "ref-names:"
}

# Guards a range holding a newline splitting into ranges read one per
# line, which would let a later line reach git as an option.
@test "a range with a newline stops the check" {
  run_terms --range "HEAD
--all"
  assert_status 2
  assert_output_has "must not hold a newline"
}

# Push mode

# push_line <local ref> <local object> <remote ref> <remote object>:
# append one line of git's pre-push input to the case's input file.
push_line() {
  printf '%s %s %s %s\n' "$@" >> "${BATS_TEST_TMPDIR}/push"
}

# run_push: run the check in push mode on the case's input file.
run_push() {
  run "${REPO}/scripts/check-terms" --push origin < "${BATS_TEST_TMPDIR}/push"
  refute_output_has "${SECRET}"
}

# Guards push mode scanning the clone as --range does, so that staged
# work or a local branch the push does not send stops a clean push, and
# people learn to skip the hook.
@test "push mode scans only what the push sends" {
  local base head
  base=$(g rev-parse HEAD)
  g commit -q --allow-empty -m "docs: add note"
  head=$(g rev-parse HEAD)
  g branch "topic-${SECRET}" "${base}"
  plant "note ${SECRET}"
  push_line refs/heads/main "${head}" refs/heads/main "${base}"
  run_push
  assert_status 0
}

# Guards the name a push gives a ref on the remote going unchecked when
# it differs from the local name, or when only its namespace holds the
# term.
@test "push mode checks the name a ref gets on the remote" {
  local head
  head=$(g rev-parse HEAD)
  push_line refs/heads/main "${head}" "refs/heads/topic-${SECRET}" \
    0000000000000000000000000000000000000000
  run_push
  assert_status 1
  assert_output_has "ref-names:1: private-term-2"
  : > "${BATS_TEST_TMPDIR}/push"
  push_line refs/heads/main "${head}" "refs/notes-${SECRET}/topic" \
    0000000000000000000000000000000000000000
  run_push
  assert_status 1
  assert_output_has "ref-names:1: private-term-2"
}

# Guards an annotated tag's message going unchecked, above all when the
# push names the tag by its object rather than by a local tag ref.
@test "push mode checks the message of a tag it sends" {
  local tag
  g tag -a v0 -m "docs: note ${SECRET}"
  tag=$(g rev-parse v0)
  push_line "${tag}" "${tag}" refs/tags/v1 0000000000000000000000000000000000000000
  run_push
  assert_status 1
  assert_output_has "tag-messages:1: private-term-2"
}

# Guards hook input that names an object the clone lacks being skipped,
# which would let the push go on unchecked.
@test "push mode stops on an object it cannot read" {
  push_line refs/heads/main ffffffffffffffffffffffffffffffffffffffff refs/heads/main \
    0000000000000000000000000000000000000000
  run_push
  assert_status 2
  assert_output_has "bad revision range"
}

# Guards the ranges of several refs passed to one git log, which reads
# them as one set and drops a commit that one ref sends and another's
# base reaches.
@test "push mode scans each ref's range on its own" {
  local base planted head
  base=$(g rev-parse HEAD)
  printf 'note %s\n' "${SECRET}" > "${REPO}/gone.md"
  g add gone.md
  g commit -q -m "docs: add note"
  planted=$(g rev-parse HEAD)
  g commit -q --allow-empty -m "docs: tidy note"
  head=$(g rev-parse HEAD)
  push_line refs/heads/a "${head}" refs/heads/a "${planted}"
  push_line refs/heads/b "${planted}" refs/heads/b "${base}"
  run_push
  assert_status 1
  assert_output_has "gone.md:1: private-term-2 in commit"
}

# Guards a remote tip this clone lacks, as after someone else's push,
# being used as the range's base, which stops the check, instead of the
# remote's main.
@test "push mode falls back to the remote's main for an unknown tip" {
  local head
  g update-ref refs/remotes/origin/main HEAD
  g commit -q --allow-empty -m "docs: add note on ${SECRET}"
  head=$(g rev-parse HEAD)
  push_line refs/heads/topic "${head}" refs/heads/topic \
    ffffffffffffffffffffffffffffffffffffffff
  run_push
  assert_status 1
  assert_output_has "private-term-2"
}

# Guards a deleted ref read as one the push sends, which would fail on
# its all-zero object and stop a push that deletes a branch.
@test "push mode skips a deleted ref" {
  local head
  head=$(g rev-parse HEAD)
  push_line '(delete)' 0000000000000000000000000000000000000000 refs/heads/old "${head}"
  run_push
  assert_status 0
}
