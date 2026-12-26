#!/usr/bin/env bats
# shellcheck shell=bats
# shellcheck disable=SC2154 # bats sets BATS_*, status and output; helpers.bash sets SRC
# Tests of scripts/approval-diff, which writes the approval diff comment
# that shows what changed since each dismissed approval (ADR 6 item 5),
# and of the option checks of scripts/approval-comment, which posts it.
# Each approval-diff case builds a pull request in the case's
# repository, which serves as the remote: an approved head, then a
# current head made from it, and checks the diff comment the script
# writes. The names match the criteria in
# changes/done/2026-11-16-approval-diff/spec.md and
# changes/2026-12-21-approval-diff-size/spec.md.
#
# Requires: bats (version in mise.toml), git >= 2.40, and what
# approval-diff requires.

load helpers

setup_file() {
  setup_suite_env
  export TEMPLATE="${BATS_FILE_TMPDIR}/template"
  REPO=${TEMPLATE}
  mkdir -p "${REPO}"
  printf 'one\ntwo\nthree\n' > "${REPO}/a.txt"
  commit_template
  # The approved head is unreachable once the branch is rewritten, as
  # on GitHub, which still serves it by SHA.
  g config uploadpack.allowAnySHA1InWant true
}

setup() {
  use_template
  OUT="${BATS_TEST_TMPDIR}/out"
  mkdir -p "${OUT}"
  : > "${BATS_TEST_TMPDIR}/reviews"
  : > "${BATS_TEST_TMPDIR}/dismissed"
}

# put <file> <text> <message>: write a file and commit it.
put() {
  printf '%s\n' "$2" > "${REPO}/$1"
  g add -- "$1"
  g commit -q -m "$3"
}

# review <login> <state> <rev>: add a review of a revision, newest
# last, with the next review id; a revision that does not resolve is
# taken as a SHA. The state DISMISSED_APPROVAL adds a review in the
# state DISMISSED and lists its id as a dismissed approval, as the
# workflow does.
review() {
  local sha id state
  sha=$(g rev-parse -q --verify "$3^{commit}") || sha=$3
  id=$(($(wc -l < "${BATS_TEST_TMPDIR}/reviews") + 1))
  state=$2
  if [[ ${state} == DISMISSED_APPROVAL ]]; then
    state=DISMISSED
    printf '%s\n' "${id}" >> "${BATS_TEST_TMPDIR}/dismissed"
  fi
  printf '%s\t%s\t%s\t%s\n' "$1" "${state}" "${sha}" "${id}" >> "${BATS_TEST_TMPDIR}/reviews"
}

# branch_with_fixup: on branch pr from main, commit c1, a fixup of it
# and c2; leave pr checked out.
branch_with_fixup() {
  g checkout -q -b pr main
  put a.txt "$(printf 'one\ntwo\nthree\nfour')" "feat: add four"
  put a.txt "$(printf 'one\ntwo\nthree\nFOUR')" "fixup! feat: add four"
  put b.txt "bee" "feat: add b"
}

# main_moves: add a commit to main that touches no file of the branch.
main_moves() {
  g checkout -q main
  put c.txt "sea" "feat: add c"
  g checkout -q pr
}

# squash_and_rebase: fold the fixups into pr and rebase it onto main.
squash_and_rebase() {
  GIT_SEQUENCE_EDITOR=true g rebase -q -i --autosquash main
}

# run_diff: run the script on pr against main, writing the comment to
# OUT.
run_diff() {
  local base head
  base=$(g rev-parse main)
  head=$(g rev-parse pr)
  run "${SRC}/scripts/approval-diff" --remote "${REPO}" \
    --base "${base}" --head "${head}" \
    --reviews "${BATS_TEST_TMPDIR}/reviews" \
    --dismissed-approvals "${BATS_TEST_TMPDIR}/dismissed" --comment "${OUT}"
}

# assert_comment_has <text>: fail the case unless the comment holds text.
assert_comment_has() {
  if ! grep -qF -- "$1" "${OUT}/body.md"; then
    printf 'comment lacks %s; comment:\n' "$1"
    cat "${OUT}/body.md"
    return 1
  fi
}

# refute_comment_has <text>: fail the case if the comment holds text.
refute_comment_has() {
  if grep -qF -- "$1" "${OUT}/body.md"; then
    printf 'comment holds %s; comment:\n' "$1"
    cat "${OUT}/body.md"
    return 1
  fi
}

# assert_comment_line <line>: fail the case unless the comment has the
# whole line.
assert_comment_line() {
  if ! grep -qxF -- "$1" "${OUT}/body.md"; then
    printf 'comment lacks the line %s; comment:\n' "$1"
    cat "${OUT}/body.md"
    return 1
  fi
}

# make_clone: clone the case's repository as a reviewer's clone of
# main, unless the case made one already.
make_clone() {
  CLONE="${BATS_TEST_TMPDIR}/clone"
  if [[ ! -d ${CLONE} ]]; then git clone -q -b main -- "${REPO}" "${CLONE}"; fi
}

# run_commands [<env assignments>...]: run the newest section's commands
# as a reviewer would, in the reviewer's clone, with the given
# environment; `run` keeps what they print.
run_commands() {
  make_clone
  awk '/^```sh$/ { on = 1; next } on && /^```$/ { exit } on' "${OUT}/body.md" > "${BATS_TEST_TMPDIR}/commands"
  # shellcheck disable=SC2016 # the inner sh expands them
  run env "$@" sh -c 'cd -- "$1" && . "$2"' sh "${CLONE}" "${BATS_TEST_TMPDIR}/commands"
}

# assert_commands_match [<env assignments>...]: fail the case unless the
# newest section's commands, run with the given environment, run
# cleanly, leave no worktree behind, and print a range-diff with the
# commits the comment counts.
assert_commands_match() {
  local counted local_
  run_commands "$@"
  assert_status 0
  printf '%s\n' "${output}" > "${BATS_TEST_TMPDIR}/local.diff"
  counted=$(awk 'sub(/^Commits since the approval: /, "") { sub(/\.$/, ""); print; exit }' "${OUT}/body.md")
  local_=$(awk '
    substr($0, 1, 4) != "    " && match($0, /^ *[0-9-]+: +[0-9a-f-]+ [=!<>] /) {
      m = substr($0, RLENGTH - 1, 1); c[m]++
    }
    END {
      s = (c["!"] + 0) " changed"
      if (c[">"]) s = s ", " c[">"] " added"
      if (c["<"]) s = s ", " c["<"] " dropped"
      if (c["="]) s = s ", " c["="] " unchanged"
      print s
    }
  ' "${BATS_TEST_TMPDIR}/local.diff")
  if [[ ${counted} != "${local_}" ]]; then
    printf 'the comment counts %s, the commands show %s; they printed:\n' "${counted}" "${local_}"
    cat "${BATS_TEST_TMPDIR}/local.diff"
    return 1
  fi
  assert_one_worktree
}

# assert_one_worktree: fail the case unless the reviewer's clone has only
# its own worktree.
assert_one_worktree() {
  run git -C "${CLONE}" worktree list
  if [[ ${#lines[@]} -ne 1 ]]; then
    printf 'the commands left a worktree:\n%s\n' "${output}"
    return 1
  fi
}

# assert_local_line <line>: fail the case unless what the commands
# printed has the whole line, indented as range-diff indents a patch.
assert_local_line() {
  if ! grep -qxF -- "    $1" "${BATS_TEST_TMPDIR}/local.diff"; then
    printf 'the commands did not print the line %s; they printed:\n' "$1"
    cat "${BATS_TEST_TMPDIR}/local.diff"
    return 1
  fi
}

# assert_fences_close: fail the case unless every code fence in the
# comment is closed, so no text after a block ends up inside it.
assert_fences_close() {
  local open
  open=$(awk '
    !in_ && match($0, /^```+/) { fence = substr($0, 1, RLENGTH); in_ = 1; next }
    in_ && $0 == fence { in_ = 0 }
    END { print in_ + 0 }
  ' "${OUT}/body.md")
  if [[ ${open} -ne 0 ]]; then
    printf 'a code block is not closed; comment:\n'
    cat "${OUT}/body.md"
    return 1
  fi
}

# assert_outside_code <text>: fail the case unless a line that starts
# with text is in the comment outside every code block. A block left
# open swallows the line even when a later fence closes it, which
# assert_fences_close alone does not see.
assert_outside_code() {
  local found
  found=$(awk -v text="$1" '
    !in_ && match($0, /^```+/) { fence = substr($0, 1, RLENGTH); in_ = 1; next }
    in_ && $0 == fence { in_ = 0; next }
    !in_ && index($0, text) == 1 { n++ }
    END { print n + 0 }
  ' "${OUT}/body.md")
  if [[ ${found} -eq 0 ]]; then
    printf 'no line outside a code block starts with %s; comment:\n' "$1"
    cat "${OUT}/body.md"
    return 1
  fi
}

# assert_every_changed_commit_accounted: fail the case unless each
# changed commit of the newest section has a block, or the comment says
# how many have none.
assert_every_changed_commit_accounted() {
  local changed blocks missing
  changed=$(awk 'sub(/^Commits since the approval: /, "") { print $1 + 0; exit }' "${OUT}/body.md")
  blocks=$(grep -c '^<summary><code>! ' "${OUT}/body.md" || :)
  missing=$(sed -En 's/^([0-9]+) changed commits? (has|have) no block here:.*/\1/p' "${OUT}/body.md")
  if [[ $((blocks + ${missing:-0})) -ne ${changed} ]]; then
    printf '%s changed, %s blocks, %s said to have none; comment:\n' "${changed}" "${blocks}" "${missing:-0}"
    cat "${OUT}/body.md"
    return 1
  fi
}

# refute_file <path>: fail the case if the file exists.
refute_file() {
  if [[ -e $1 ]]; then
    printf 'unexpected file: %s\n' "$1"
    return 1
  fi
}

# assert_smaller <file> <bytes>: fail the case unless the file is
# smaller than the given number of bytes.
assert_smaller() {
  local size
  size=$(wc -c < "$1")
  if [[ ${size} -ge $2 ]]; then
    printf '%s is %s bytes, not under %s\n' "$1" "${size}" "$2"
    return 1
  fi
}

# Guards a diff that shows the squash or the new base as changes, or
# that GitHub does not colour: the range-diff's own - and + must start
# each changed line, with each changed commit's header as a hunk
# header; and a section that does not name every commit or give the
# commands that show the whole range-diff.
@test "changed line" {
  local approved head base
  branch_with_fixup
  approved=$(g rev-parse pr)
  main_moves
  squash_and_rebase
  put b.txt "bees" "fixup! feat: add b"
  squash_and_rebase
  head=$(g rev-parse pr)
  base=$(g rev-parse main)
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_output_has "git version"
  assert_output_has "base ${base}, head ${head}, merge base ${base}"
  assert_output_has "dismissed approval of ${approved}, by maint"
  assert_comment_has "<!-- approval-diff head=${head} -->"
  assert_comment_has "@maint approved ${approved:0:12}; the head is now ${head:0:12}"
  assert_comment_has "replayed onto the current base"
  assert_comment_line "<details open>"
  assert_comment_line "Commits since the approval: 1 changed, 1 unchanged."
  assert_comment_line "!    2  +1 -1        feat: add b"
  assert_comment_line "Unchanged: 1."
  assert_comment_line "<summary><code>! 2 feat: add b</code> +1 -1</summary>"
  assert_comment_line '```diff'
  assert_comment_line "-+bee"
  assert_comment_line "++bees"
  run grep -c '^@@ [0-9]*: .* @@$' "${OUT}/body.md"
  assert_output_is 1
  assert_comment_line "git fetch '${REPO}' ${base} ${approved} ${head}"
  assert_commands_match
  assert_local_line "-+bee"
  assert_local_line "++bees"
}

# Guards a comment that shows a fixup pushed after the dismissal as a
# new commit with no patch, hiding its change.
@test "a fixup after the dismissal shows its change" {
  local approved
  g checkout -q -b pr main
  put b.txt "bee" "feat: add b"
  approved=$(g rev-parse pr)
  put b.txt "bees" "fixup! feat: add b"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_has "its fixups folded in"
  assert_comment_line "-+bee"
  assert_comment_line "++bees"
  refute_comment_has 'fixup!'
  assert_commands_match
  assert_local_line "++bees"
}

# Guards a comment that misses a reworded message.
@test "a reworded message shows in the comment" {
  local approved
  g checkout -q -b pr main
  put b.txt "bee" "feat: add b"
  approved=$(g rev-parse pr)
  g commit -q --amend -m "feat: add the letter b"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_line "-    feat: add b"
  assert_comment_line "+    feat: add the letter b"
}

# Guards a replay that resolves a conflict itself, for example with a
# strategy option, and so hides a resolution nobody reviewed, and a
# fallback that shows the approved fixups as commits of their own.
@test "resolved conflict" {
  g checkout -q -b pr main
  put a.txt "$(printf 'one\nTWO\nthree')" "feat: shout two"
  put b.txt "bee" "feat: add b"
  put b.txt "bees" "fixup! feat: add b"
  review maint DISMISSED_APPROVAL pr
  g checkout -q main
  put a.txt "$(printf 'one\n2\nthree')" "feat: number two"
  g checkout -q pr
  g rebase -q main 2> /dev/null || :
  printf 'one\nTWO 2\nthree\n' > "${REPO}/a.txt"
  g add a.txt
  GIT_EDITOR=true g rebase --continue > /dev/null
  run_diff
  assert_status 0
  assert_comment_has "as approved with their fixups folded in, since they conflict with the current base"
  refute_comment_has 'fixup!'
  assert_commands_match
}

# Guards a fallback that claims to fold approved fixups that do not
# fold, here a fixup of the first commit that a later commit conflicts
# with.
@test "approved fixups that do not fold" {
  local marker
  g checkout -q -b pr main
  put a.txt "$(printf 'one\ntwo\nthree\nfour')" "feat: add four"
  put a.txt "$(printf 'one\ntwo\nthree\nFOUR')" "feat: shout four"
  put a.txt "$(printf 'one\ntwo\nthree\nfour!')" "fixup! feat: add four"
  review maint DISMISSED_APPROVAL pr
  g reset -q --hard main
  put a.txt "$(printf 'one\ntwo\nthree\nfour!')" "feat: add four"
  run_diff
  assert_status 0
  assert_comment_has "as approved, since they do not replay cleanly"
  assert_comment_has "fixup! feat: add four"
  assert_commands_match
  # With nothing to replay, the commands still read none of the
  # reviewer's configuration, such as a text conversion of every file.
  marker="${BATS_TEST_TMPDIR}/ran"
  # shellcheck disable=SC2016 # the converter expands it
  printf '#!/bin/sh\ntouch "%s"\ncat "$1"\n' "${marker}" > "${BATS_TEST_TMPDIR}/textconv"
  chmod 755 "${BATS_TEST_TMPDIR}/textconv"
  printf '* diff=conv\n' > "${BATS_TEST_TMPDIR}/attributes"
  printf '[core]\n\tattributesFile = %s\n[diff "conv"]\n\ttextconv = %s\n' \
    "${BATS_TEST_TMPDIR}/attributes" "${BATS_TEST_TMPDIR}/textconv" > "${BATS_TEST_TMPDIR}/gitconfig"
  assert_commands_match GIT_CONFIG_GLOBAL="${BATS_TEST_TMPDIR}/gitconfig"
  refute_file "${marker}"
}

# Guards a replay that misses the autosquash or the new base, after an
# approval dismissed by hand with nothing changed.
@test "a squash and rebase that changes nothing says so" {
  local approved
  branch_with_fixup
  approved=$(g rev-parse pr)
  main_moves
  squash_and_rebase
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_has "nothing changed"
}

# Guards a section for an approval that a later approval or request
# for changes replaced, and one lost to a comment.
@test "approving again posts nothing" {
  g checkout -q -b pr main
  put b.txt "bee" "feat: add b"
  review maint DISMISSED_APPROVAL pr
  put b.txt "bees" "feat: change b"
  review maint COMMENTED pr
  run_diff
  assert_status 0
  assert_comment_has "@maint approved"
  rm -f -- "${OUT}/body.md"
  review maint APPROVED pr
  run_diff
  assert_status 0
  assert_output_has "no dismissed approval"
  refute_file "${OUT}/body.md"
  review maint DISMISSED_APPROVAL pr~1
  review maint CHANGES_REQUESTED pr
  run_diff
  assert_status 0
  refute_file "${OUT}/body.md"
  # A request for changes that is later dismissed still ends the older
  # approval's need for a section.
  review maint DISMISSED_APPROVAL pr~1
  review maint DISMISSED pr
  run_diff
  assert_status 0
  refute_file "${OUT}/body.md"
}

# Guards a comment for approvals GitHub kept, and sections out of order
# or with logins compared by case.
@test "no dismissed approval" {
  local approved
  branch_with_fixup
  approved=$(g rev-parse pr)
  squash_and_rebase
  review maint APPROVED pr
  run_diff
  assert_status 0
  refute_file "${OUT}/body.md"
  # Every dismissed approval gets a section, newest first.
  : > "${BATS_TEST_TMPDIR}/reviews"
  : > "${BATS_TEST_TMPDIR}/dismissed"
  review second DISMISSED_APPROVAL "${approved}"
  review maint DISMISSED_APPROVAL "${approved}"
  review MAINT COMMENTED pr
  review third DISMISSED_APPROVAL "${approved}"
  review Second APPROVED pr
  run_diff
  assert_status 0
  sed -n 's/^<summary>@\([a-z]*\) .*/\1/p' "${OUT}/body.md" > "${BATS_TEST_TMPDIR}/order"
  run cat "${BATS_TEST_TMPDIR}/order"
  assert_output_is "$(printf 'third\nmaint')"
  # Only the newest section is open.
  run grep -c '^<details open>$' "${OUT}/body.md"
  assert_output_is 1
  assert_comment_line "<details>"
}

# Guards a section that stops the comment, or names an older approval,
# when the approved head is gone, and a script that runs on a head it
# cannot fetch.
@test "approved head unavailable" {
  local base
  g checkout -q -b pr main
  put b.txt "bee" "feat: add b"
  review maint DISMISSED_APPROVAL 0123456789abcdef0123456789abcdef01234567
  # The API gives no commit for some reviews.
  review other DISMISSED_APPROVAL ''
  run_diff
  assert_status 0
  assert_comment_has "@maint approved a commit GitHub no longer serves"
  assert_comment_has "The approved head was 0123456789abcdef0123456789abcdef01234567"
  assert_comment_has "GitHub gave no commit for the approval"
  base=$(g rev-parse main)
  run "${SRC}/scripts/approval-diff" --remote "${REPO}" \
    --base "${base}" --head 0123456789abcdef0123456789abcdef01234567 \
    --reviews "${BATS_TEST_TMPDIR}/reviews" \
    --dismissed-approvals "${BATS_TEST_TMPDIR}/dismissed" --comment "${OUT}"
  assert_status 2
  assert_output_has "cannot fetch the head"
}

# Guards a script that runs a hook, filter or merge driver from the
# runner's configuration, or lets the commits' attributes choose a
# built-in merge driver that resolves a conflict nobody reviewed.
@test "hooks in the repository do not run" {
  local marker
  marker="${BATS_TEST_TMPDIR}/ran"
  mkdir -p "${BATS_TEST_TMPDIR}/hooks"
  printf '#!/bin/sh\ntouch "%s"\n' "${marker}" > "${BATS_TEST_TMPDIR}/hooks/post-checkout"
  chmod 755 "${BATS_TEST_TMPDIR}/hooks/post-checkout"
  cp -- "${BATS_TEST_TMPDIR}/hooks/post-checkout" "${BATS_TEST_TMPDIR}/hooks/post-rewrite"
  # A template directory whose hooks git init would copy without --template=.
  mkdir -p "${BATS_TEST_TMPDIR}/template"
  cp -R -- "${BATS_TEST_TMPDIR}/hooks" "${BATS_TEST_TMPDIR}/template/hooks"
  g checkout -q -b pr main
  put .gitattributes "* filter=x merge=x" "build: add attributes"
  put b.txt "bee" "feat: add b"
  review maint DISMISSED_APPROVAL pr
  main_moves
  g rebase -q main
  printf '[core]\n\thooksPath = %s\n[filter "x"]\n\tsmudge = touch %s; cat\n\tclean = cat\n[merge "x"]\n\tdriver = touch %s; false\n' \
    "${BATS_TEST_TMPDIR}/hooks" "${marker}" "${marker}" > "${BATS_TEST_TMPDIR}/gitconfig"
  GIT_CONFIG_GLOBAL="${BATS_TEST_TMPDIR}/gitconfig" GIT_TEMPLATE_DIR="${BATS_TEST_TMPDIR}/template" run_diff
  assert_status 0
  refute_file "${marker}"
  assert_comment_has "nothing changed"
  # union needs no configuration, so only ignoring the commits'
  # attributes keeps it from merging both sides of a conflict.
  : > "${BATS_TEST_TMPDIR}/reviews"
  : > "${BATS_TEST_TMPDIR}/dismissed"
  g checkout -q -b pr2 main
  put .gitattributes "* merge=union" "build: merge by union"
  put a.txt "$(printf 'one\nTWO\nthree')" "feat: shout two"
  review maint DISMISSED_APPROVAL pr2
  g checkout -q main
  put a.txt "$(printf 'one\n2\nthree')" "feat: number two"
  g checkout -q pr2
  g rebase -q main
  g branch -q -f pr pr2
  run_diff
  assert_status 0
  assert_comment_has "since they conflict with the current base"
}

# Guards a fence that a run of backticks in the diff closes early, and
# a commit too long to show that cuts the comment or hides its files.
@test "backticks in the diff do not close the block, and a long commit shows its files" {
  g checkout -q -b pr main
  put b.txt '``````' "feat: add b"
  review maint DISMISSED_APPROVAL pr
  g reset -q --hard main
  put b.txt '``````x' "feat: add b"
  run_diff
  assert_status 0
  assert_comment_line '```````diff'
  awk 'BEGIN { for (i = 0; i < 4000; i++) printf "line %d of a long file\n", i }' > "${REPO}/b.txt"
  g add b.txt
  g commit -q --amend --no-edit
  run_diff
  assert_status 0
  assert_comment_has "+4000 -1, too long to show here"
  assert_comment_line "+4000 -1     b.txt (new)"
  refute_comment_has "line 3999 of a long file"
  refute_comment_has "is cut here"
  assert_smaller "${OUT}/body.md" 65536
}

# Guards a comment that stops at the first commit too long to show, so
# the commits after it are never named or shown.
@test "a commit too long to show does not hide the next" {
  local approved
  g checkout -q -b pr main
  awk 'BEGIN { for (i = 0; i < 600; i++) printf "line %d\n", i }' > "${REPO}/big.txt"
  g add big.txt
  g commit -q -m "feat: add big"
  put b.txt "bee" "feat: add b"
  approved=$(g rev-parse pr)
  g reset -q --hard main
  awk 'BEGIN { for (i = 0; i < 600; i++) printf "LINE %d\n", i }' > "${REPO}/big.txt"
  g add big.txt
  g commit -q -m "feat: add big"
  put b.txt "bees" "feat: add b"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_line "<summary><code>! 1 feat: add big</code> +600 -600, too long to show here</summary>"
  assert_comment_line "+600 -600    big.txt (new)"
  assert_comment_line "<summary><code>! 2 feat: add b</code> +1 -1</summary>"
  assert_comment_line "++bees"
}

# Guards a list of files with no end, and files the patches show only
# as context, which did not change, listed as if they did.
@test "a long commit lists at most 50 files, and only those it changes" {
  local i approved
  g checkout -q -b pr main
  printf 'x\n' > "${REPO}/a0.txt"
  for i in $(seq 1 55); do printf 'approved %s\n' 1 2 3 4 5 6 7 8 > "${REPO}/f${i}.txt"; done
  g add .
  g commit -q -m "feat: add many"
  approved=$(g rev-parse pr)
  g reset -q --hard main
  printf 'x\n' > "${REPO}/a0.txt"
  for i in $(seq 1 55); do printf 'current %s\n' 1 2 3 4 5 6 7 8 > "${REPO}/f${i}.txt"; done
  g add .
  g commit -q -m "feat: add many"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_line "<summary><code>! 1 feat: add many</code> +440 -440, too long to show here</summary>"
  assert_comment_line "and 5 more files"
  run grep -c '^+8 -8 *f[0-9]*\.txt (new)$' "${OUT}/body.md"
  assert_output_is 50
  refute_comment_has "a0.txt"
  assert_fences_close
}

# Guards a commit with no message, whose header range-diff ends after
# its SHA, so it was not taken for a header: its patch went to the
# commit before it, or was lost, and it was not counted.
@test "a commit with no message is counted" {
  local approved
  g checkout -q -b pr main
  printf 'approved\n' > "${REPO}/a.txt"
  g add a.txt
  g commit -q --allow-empty-message -m ''
  put b.txt "bee" "feat: add b"
  approved=$(g rev-parse pr)
  g reset -q --hard main
  printf 'current\n' > "${REPO}/a.txt"
  g add a.txt
  g commit -q --allow-empty-message -m ''
  put b.txt "bee" "feat: add b"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_line "Commits since the approval: 1 changed, 1 unchanged."
  assert_comment_line "<summary><code>! 1 </code> +1 -1</summary>"
  assert_comment_line "++current"
  assert_commands_match
}

# Guards headers that GitHub does not colour once range-diff pads the
# commit numbers, from ten commits on.
@test "ten commits or more keep their headers coloured" {
  local i approved
  g checkout -q -b pr main
  for i in 1 2 3 4 5 6 7 8 9 10 11; do put "f${i}.txt" "${i}" "feat: add f${i}"; done
  approved=$(g rev-parse pr)
  put f2.txt "two" "fixup! feat: add f2"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_line "!    2  +1 -1        feat: add f2"
  run grep -c '^@@ 2: *[0-9a-f]* ! *2: *[0-9a-f]* feat: add f2 @@$' "${OUT}/body.md"
  assert_output_is 1
}

# Guards a commit subject that GitHub renders as markup, or in which it
# links a mention, outside a code block.
@test "a subject in a summary is shown as text" {
  local subject
  subject='feat: <b>@maint</b> & #1'
  g checkout -q -b pr main
  put b.txt "bee" "${subject}"
  review maint DISMISSED_APPROVAL pr
  g reset -q --hard main
  put b.txt "bees" "${subject}"
  run_diff
  assert_status 0
  assert_comment_line "<summary><code>! 1 feat: &lt;b&gt;@maint&lt;/b&gt; &amp; #1</code> +1 -1</summary>"
  # Markdown takes a carriage return for the end of a line, so two would
  # end the summary's HTML block and render the rest as Markdown.
  subject=$(printf 'feat: x\r\r**bold** @maint')
  g reset -q --hard main
  put b.txt "bee" "${subject}"
  : > "${BATS_TEST_TMPDIR}/reviews"
  : > "${BATS_TEST_TMPDIR}/dismissed"
  review maint DISMISSED_APPROVAL pr
  g reset -q --hard main
  put b.txt "bees" "${subject}"
  run_diff
  assert_status 0
  assert_comment_line "<summary><code>! 1 feat: x  **bold** @maint</code> +1 -1</summary>"
}

# Guards older sections that crowd out the newest one's patches, and
# lists too long for one comment.
@test "older sections list their commits only, and long lists fit" {
  local i long approved
  long=$(awk 'BEGIN { for (i = 0; i < 1000; i++) printf "word " }')
  g checkout -q -b pr main
  for i in 1 2 3; do put "f${i}.txt" "a" "feat: add f${i}"; done
  approved=$(g rev-parse pr)
  g reset -q --hard main
  for i in 1 2 3; do put "f${i}.txt" "b" "feat: add f${i}"; done
  review older DISMISSED_APPROVAL "${approved}"
  review newer DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  run grep -c '^```diff$' "${OUT}/body.md"
  assert_output_is 3
  run grep -c '^!    3  +1 -1        feat: add f3$' "${OUT}/body.md"
  assert_output_is 2
  # Lists longer than the comment leave out the older sections first,
  # then cut the newest list.
  g reset -q --hard main
  for i in $(seq 1 10); do put "f${i}.txt" "a" "feat: ${i} ${long}"; done
  approved=$(g rev-parse pr)
  g reset -q --hard main
  for i in $(seq 1 10); do put "f${i}.txt" "b" "feat: ${i} ${long}"; done
  : > "${BATS_TEST_TMPDIR}/reviews"
  : > "${BATS_TEST_TMPDIR}/dismissed"
  review older DISMISSED_APPROVAL "${approved}"
  review newer DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_has "@newer approved"
  refute_comment_has "@older approved"
  assert_comment_has "Older dismissed approvals are left out"
  assert_smaller "${OUT}/body.md" 65536
  g reset -q --hard main
  for i in $(seq 1 15); do put "f${i}.txt" "a" "feat: ${i} ${long}"; done
  approved=$(g rev-parse pr)
  g reset -q --hard main
  for i in $(seq 1 15); do put "f${i}.txt" "b" "feat: ${i} ${long}"; done
  : > "${BATS_TEST_TMPDIR}/reviews"
  : > "${BATS_TEST_TMPDIR}/dismissed"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_has "The list is cut here"
  assert_outside_code "The list is cut here"
  assert_comment_has "git range-diff"
  assert_smaller "${OUT}/body.md" 65536
}

# Guards a list or count that leaves out a commit added or dropped since
# the approval, or a block for one, which has no patch to compare.
@test "added and dropped commits are listed and counted" {
  local approved
  g checkout -q -b pr main
  put b.txt "bee" "feat: add b"
  awk 'BEGIN { for (i = 0; i < 20; i++) printf "old %d\n", i }' > "${REPO}/old.txt"
  g add old.txt
  g commit -q -m "feat: add old"
  approved=$(g rev-parse pr)
  g reset -q --hard main
  put b.txt "bees" "feat: add b"
  awk 'BEGIN { for (i = 0; i < 30; i++) printf "a new line, number %d\n", i }' > "${REPO}/new.txt"
  g add new.txt
  g commit -q -m "feat: add new"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_line "Commits since the approval: 1 changed, 1 added, 1 dropped."
  assert_comment_line ">    2  added        feat: add new"
  assert_comment_line "<    -  dropped      feat: add old"
  run grep -c '^<summary><code>' "${OUT}/body.md"
  assert_output_is 1
  assert_commands_match
}

# Guards a commit whose patch is short enough but no longer fits, which
# must fall back to its files rather than be cut or dropped.
@test "a patch that no longer fits shows its files" {
  local i approved
  g checkout -q -b pr main
  for i in $(seq 1 10); do
    awk -v i="${i}" 'BEGIN { for (n = 0; n < 100; n++) printf "file %d, line %d, as the approved commit has it\n", i, n }' > "${REPO}/f${i}.txt"
    g add "f${i}.txt"
    g commit -q -m "feat: add f${i}"
  done
  approved=$(g rev-parse pr)
  g reset -q --hard main
  for i in $(seq 1 10); do
    awk -v i="${i}" 'BEGIN { for (n = 0; n < 100; n++) printf "file %d, line %d, as the current head has it\n", i, n }' > "${REPO}/f${i}.txt"
    g add "f${i}.txt"
    g commit -q -m "feat: add f${i}"
  done
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_line "<summary><code>! 1 feat: add f1</code> +100 -100</summary>"
  assert_comment_line "<summary><code>! 10 feat: add f10</code> +100 -100, too long to show here</summary>"
  assert_comment_line "+100 -100    f10.txt (new)"
  assert_every_changed_commit_accounted
  assert_fences_close
  assert_smaller "${OUT}/body.md" 65000
}

# Guards a size count that takes in files that are not part of the
# comment, and so leaves out patches that would fit.
@test "small patches all fit when there is room" {
  local i approved
  g checkout -q -b pr main
  for i in $(seq 1 250); do put "f${i}.txt" "a" "feat: add f${i}"; done
  approved=$(g rev-parse pr)
  g reset -q --hard main
  for i in $(seq 1 250); do put "f${i}.txt" "b" "feat: add f${i}"; done
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_line "Commits since the approval: 250 changed."
  refute_comment_has "too long to show here"
  refute_comment_has "no block here"
  run grep -c '^<summary><code>! ' "${OUT}/body.md"
  assert_output_is 250
  assert_smaller "${OUT}/body.md" 65000
}

# fill_to <length>: on branch pr from main, five commits of 100 lines
# each, then one whose patch is a single line of the given length; the
# approved commits and the current head differ in every line. Leave the
# current head on pr and print the approved head.
fill_to() {
  local i approved side
  g checkout -q main
  g branch -q -D pr 2> /dev/null || :
  for side in a b; do
    g checkout -q -B pr main
    for i in $(seq 1 5); do
      awk -v i="${i}" -v s="${side}" 'BEGIN { for (n = 0; n < 100; n++) printf "file %d, line %d, side %s of the change\n", i, n, s }' > "${REPO}/f${i}.txt"
      g add "f${i}.txt"
      g commit -q -m "feat: add f${i}"
    done
    awk -v l="$1" -v s="${side}" 'BEGIN { for (n = 0; n < l; n++) printf "%s", s; printf "\n" }' > "${REPO}/last.txt"
    g add last.txt
    g commit -q -m "feat: add last"
    if [[ ${side} == a ]]; then approved=$(g rev-parse pr); fi
  done
  printf '%s\n' "${approved}"
}

# Guards a patch of exactly the most lines a block shows that is listed
# by its files, since its header was counted as a line.
@test "a patch of 400 lines shows" {
  local approved
  g checkout -q -b pr main
  # The range-diff of a new file of 198 lines changed in every line has
  # 400 patch lines under its header: two hunk headers, a blank line, the
  # file header, and 198 lines each way.
  awk 'BEGIN { for (n = 0; n < 198; n++) printf "approved %d\n", n }' > "${REPO}/big.txt"
  g add big.txt
  g commit -q -m "feat: add big"
  approved=$(g rev-parse pr)
  g reset -q --hard main
  awk 'BEGIN { for (n = 0; n < 198; n++) printf "current %d\n", n }' > "${REPO}/big.txt"
  g add big.txt
  g commit -q -m "feat: add big"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  refute_comment_has "too long to show here"
  assert_comment_line "++current 197"
}

# Guards bytes held back for the note on commits with no block when
# every commit gets one, which turns a patch that fits into a list of
# its files.
@test "the last bytes go to a patch when no commit needs the note" {
  local size target length approved
  approved=$(fill_to 10)
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  # Each byte of the last line adds two to the comment, one red, one
  # green. Aim between 65000 - 300 and 65000, the bytes once held back.
  size=$(wc -c < "${OUT}/body.md")
  target=64850
  length=$((10 + (target - size) / 2))
  : > "${BATS_TEST_TMPDIR}/reviews"
  : > "${BATS_TEST_TMPDIR}/dismissed"
  approved=$(fill_to "${length}")
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  refute_comment_has "too long to show here"
  refute_comment_has "no block here"
  assert_comment_line "<summary><code>! 6 feat: add last</code> +1 -1</summary>"
  size=$(wc -c < "${OUT}/body.md")
  if [[ ${size} -le 64700 ]]; then
    printf 'the comment is %s bytes, so it does not use the last 300; choose the lengths again\n' "${size}"
    return 1
  fi
  assert_smaller "${OUT}/body.md" 65000
}

# Guards a block that is not tried when the room left after the lists
# is less than the reserve for the note plus the intro, though no note
# is needed and the block fits.
@test "a block that fits is shown when little room is left" {
  local approved subject size blocks length
  # added <subject length>: on branch pr from main, the approved commit,
  # then the current head: the commit changed, and an added commit with a
  # subject of the given length, which only the list shows.
  added() {
    g checkout -q main
    g branch -q -D pr 2> /dev/null || :
    g checkout -q -b pr main
    put a.txt "approved" "feat: change a"
    approved=$(g rev-parse pr)
    g reset -q --hard main
    put a.txt "current" "feat: change a"
    subject=$(awk -v l="$1" 'BEGIN { for (n = 0; n < l; n++) printf "s" }')
    put b.txt "b" "${subject}"
    : > "${BATS_TEST_TMPDIR}/reviews"
    : > "${BATS_TEST_TMPDIR}/dismissed"
    review maint DISMISSED_APPROVAL "${approved}"
  }
  added 10
  run_diff
  assert_status 0
  size=$(wc -c < "${OUT}/body.md")
  # The intro and the block, which do not count towards the room.
  awk '/^Each changed commit/ { on = 1 } /^These commands show/ { on = 0 } on' "${OUT}/body.md" > "${BATS_TEST_TMPDIR}/blocks"
  blocks=$(wc -c < "${BATS_TEST_TMPDIR}/blocks")
  # Leave 350 bytes of room after the lists: between the reserve of 300
  # and the reserve plus the intro.
  length=$((10 + 65000 - 350 - (size - blocks)))
  added "${length}"
  run_diff
  assert_status 0
  refute_comment_has "no block here"
  assert_comment_line "<summary><code>! 1 feat: change a</code> +1 -1</summary>"
  size=$(wc -c < "${OUT}/body.md")
  if [[ $((size - blocks)) -ne 64650 ]]; then
    printf 'the lists leave %s bytes, not 350; choose the lengths again\n' "$((65000 - size + blocks))"
    return 1
  fi
}

# Guards changed commits left without a block, with nothing to say so,
# once not even their files fit, and a cut list that leaves its code
# block open, so the rest of the comment ends up inside it.
@test "changed commits with no room are counted, and a cut list closes its block" {
  local i long approved
  long=$(awk 'BEGIN { for (i = 0; i < 1000; i++) printf "word " }')
  g checkout -q -b pr main
  for i in $(seq 1 10); do put "f${i}.txt" "a" "feat: ${i} ${long}"; done
  approved=$(g rev-parse pr)
  g reset -q --hard main
  for i in $(seq 1 10); do put "f${i}.txt" "b" "feat: ${i} ${long}"; done
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_has "no block here: the comment would be longer than GitHub allows"
  assert_every_changed_commit_accounted
  assert_fences_close
  assert_comment_line '```sh'
  assert_smaller "${OUT}/body.md" 65000
  g reset -q --hard main
  for i in $(seq 1 15); do put "f${i}.txt" "b" "feat: ${i} ${long}"; done
  run_diff
  assert_status 0
  assert_comment_has "The list is cut here"
  assert_outside_code "The list is cut here"
  assert_fences_close
  assert_comment_line '```sh'
  assert_smaller "${OUT}/body.md" 65000
}

# Guards a section that claims the current head's fixups are folded in
# when they do not fold, and commands that fold them anyway.
@test "a head whose fixups do not fold says so" {
  local approved
  g checkout -q -b pr main
  put a.txt "$(printf 'one\ntwo\nthree\nfour')" "feat: add four"
  approved=$(g rev-parse pr)
  put a.txt "$(printf 'one\ntwo\nthree\nFOUR')" "feat: shout four"
  put a.txt "$(printf 'one\ntwo\nthree\nfour!')" "fixup! feat: add four"
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  assert_comment_has "with the current head, as pushed, since its fixups do not fold cleanly"
  refute_comment_has "its fixups folded in"
  assert_commands_match
}

# Guards commands that run hooks from the pull request's tree, which a
# relative core.hooksPath, as CECH's own, would pick up in the worktree,
# or read its attributes, open the reviewer's editor for a squash!, run
# the reviewer's file system monitor in the worktree, sign, or move the
# reviewer's branches.
@test "the commands run nothing from the pull request and move nothing of the reviewer's" {
  local approved marker hook kept clone_dir
  marker="${BATS_TEST_TMPDIR}/ran"
  printf 'line %s\n' 1 2 3 4 5 6 7 8 9 10 > "${REPO}/l.txt"
  g add l.txt
  g commit -q -m "feat: add l"
  # With the attribute, the commits do not replay onto a main that
  # changed another line of l.txt; the script reads no attributes.
  g checkout -q -b pr main
  put .gitattributes "l.txt -merge" "build: merge l by hand"
  printf 'line %s\n' 1 2 3 4 5 6 7 8 9 10 11 > "${REPO}/l.txt"
  g add l.txt
  g commit -q -m "feat: add line 11"
  approved=$(g rev-parse pr)
  mkdir -p "${REPO}/scripts/hooks"
  for hook in post-checkout pre-rebase prepare-commit-msg post-rewrite reference-transaction; do
    printf '#!/bin/sh\ntouch "%s"\n' "${marker}" > "${REPO}/scripts/hooks/${hook}"
    chmod 755 "${REPO}/scripts/hooks/${hook}"
    g add --chmod=+x "scripts/hooks/${hook}"
  done
  g commit -q -m "build: add hooks"
  printf 'line %s\n' 1 2 3 4 5 6 7 8 9 10 eleven > "${REPO}/l.txt"
  g add l.txt
  g commit -q -m "squash! feat: add line 11"
  review maint DISMISSED_APPROVAL "${approved}"
  g checkout -q main
  printf 'line %s\n' one 2 3 4 5 6 7 8 9 10 > "${REPO}/l.txt"
  g add l.txt
  g commit -q -m "feat: spell out one"
  g checkout -q pr
  GIT_ATTR_SOURCE=4b825dc642cb6eb9a060e54bf8d69288fbee4904 g rebase -q main
  run_diff
  assert_status 0
  assert_comment_has "replayed onto the current base"
  make_clone
  git -C "${CLONE}" config core.hooksPath scripts/hooks
  git -C "${CLONE}" config rebase.updateRefs true
  git -C "${CLONE}" config commit.gpgsign true
  git -C "${CLONE}" config gpg.program false
  # The fetch runs in the clone, with the reviewer's own configuration,
  # so a private remote's credentials work; the steps in the worktree
  # must run no file system monitor.
  clone_dir=$(cd "${CLONE}" && pwd -P)
  # shellcheck disable=SC2016 # the monitor expands it
  printf '#!/bin/sh\n[ "$(pwd -P)" = "%s" ] || touch "%s"\n' "${clone_dir}" "${marker}" > "${BATS_TEST_TMPDIR}/fsmonitor"
  chmod 755 "${BATS_TEST_TMPDIR}/fsmonitor"
  git -C "${CLONE}" config core.fsmonitor "${BATS_TEST_TMPDIR}/fsmonitor"
  git -C "${CLONE}" branch -q kept origin/pr~1
  kept=$(git -C "${CLONE}" rev-parse kept)
  assert_commands_match GIT_EDITOR=false
  refute_file "${marker}"
  run git -C "${CLONE}" rev-parse kept
  assert_output_is "${kept}"
}

# Guards commands that leave their worktree behind when a step fails.
@test "the commands remove their worktree when they fail" {
  local path
  branch_with_fixup
  review maint DISMISSED_APPROVAL pr
  put b.txt "bees" "fixup! feat: add b"
  run_diff
  assert_status 0
  make_clone
  path=${PATH}
  # shellcheck disable=SC2016 # the fake expands them
  fake_tool git 'if [ "$1" = range-diff ]; then exit 1; fi; exec "${REAL}" "$@"'
  run_commands
  assert_failed
  assert_one_worktree
  # An earlier step that fails stops the commands before the range-diff.
  PATH=${path}
  # shellcheck disable=SC2016 # the fake expands them
  fake_tool git 'if [ "$3" = rebase ]; then exit 1; fi; exec "${REAL}" "$@"'
  run_commands
  assert_failed
  assert_one_worktree
}

# Guards a cut list that drops a commit that would fit, when only the
# numbers of the unchanged commits make the lists too long.
@test "a cut list keeps every line that fits" {
  local i long approved
  long=$(awk 'BEGIN { for (i = 0; i < 6222; i++) printf "w" }')
  g checkout -q -b pr main
  for i in $(seq 1 40); do put "u${i}.txt" "u" "chore: u${i}"; done
  for i in $(seq 1 10); do put "f${i}.txt" "a" "feat: ${i} ${long}"; done
  approved=$(g rev-parse pr)
  g reset -q --hard pr~10
  for i in $(seq 1 10); do put "f${i}.txt" "b" "feat: ${i} ${long}"; done
  review maint DISMISSED_APPROVAL "${approved}"
  run_diff
  assert_status 0
  # The lengths are chosen so the list fits and its unchanged commits do
  # not; if the comment's layout changes, choose them again.
  assert_comment_has "The list is cut here"
  assert_outside_code "The list is cut here"
  refute_comment_has "Unchanged:"
  run grep -c '^!  ' "${OUT}/body.md"
  assert_output_is 10
  assert_fences_close
  assert_smaller "${OUT}/body.md" 65000
}

# run_comment <args...>: run scripts/approval-comment with valid options,
# then the given ones, which override the earlier ones.
run_comment() {
  run "${SRC}/scripts/approval-comment" --repo acme/example --run 1 \
    --head 0123456789abcdef0123456789abcdef01234567 --head-repo acme/example \
    --image "docker.io/library/alpine@sha256:$(printf '%064d' 0)" \
    --server https://example.com "$@"
}

# Guards a posting script that takes a relay run id the API would read
# as a path, or an image without a full sha256 digest, before it calls
# gh or docker.
@test "approval-comment refuses a bad run id or an unpinned image" {
  run_comment --run '1/../2'
  assert_status 2
  assert_output_has "--run is not a run id"
  run_comment --image docker.io/library/alpine:3.24
  assert_status 2
  assert_output_has "--image is not pinned by digest"
  run_comment --image docker.io/library/alpine@sha256:
  assert_status 2
  assert_output_has "--image is not pinned by digest"
}

# Guards a posting script that runs with an option missing, or takes an
# option as another's value.
@test "approval-comment needs every option" {
  run "${SRC}/scripts/approval-comment" --repo acme/example
  assert_status 2
  assert_output_has "are required"
  run_comment --head --server
  assert_status 2
  assert_output_has "--head value must not start with -"
}
