#!/usr/bin/env bats
# shellcheck shell=bats
# shellcheck disable=SC2154 # bats sets BATS_*, status, output and lines; helpers.bash sets SRC
# Tests of the mise tasks and the git hooks (ADR 5). As CONTRIBUTING.md asks of
# gate tests, each case guards a way a gate task or a hook could pass
# when it should fail, where review would likely miss it, and says
# which: most are a tool bump that changes what a gate sees, or a hook,
# which checks the staged tree or, for pre-push, what a push sends. The
# other ways, such as a task whose command changes in mise.toml, or the
# line in ci.yml that runs commits, show in the diff and were checked
# by hand; the one exception is the line in ci.yml that runs check:os,
# which the case that guards mise also runs. Two cases guard the
# [hooks] table in mise.toml, which turns the hooks on. The vuln task
# never blocks a merge (ADR 16 item 3), so it has no case.
#
# Requires: mise and bats (run it with `mise run test`), git >= 2.28
# (init -b), and what the gates require.

load helpers

setup_file() {
  setup_suite_env
  export SECRET="zq-$$-planted"

  # The suite runs inside `mise run test`; the cases start their own mise
  # runs, which must not take the outer task's settings.
  local v
  for v in $(compgen -v MISE_TASK_) MISE_CONFIG_ROOT MISE_ORIGINAL_CWD \
    MISE_PROJECT_ROOT __MISE_DIFF __MISE_SESSION __MISE_ORIG_PATH; do
    unset "${v}"
  done
  # Trust the copies' mise.toml without writing to the user's trust list.
  export MISE_TRUSTED_CONFIG_PATHS="${BATS_RUN_TMPDIR}"
  # Cases match mise's output, which must be plain text.
  unset CLICOLOR_FORCE
  export NO_COLOR=1

  download_go_modules

  export TEMPLATE="${BATS_FILE_TMPDIR}/template"
  REPO=${TEMPLATE}
  mkdir -p "${REPO}"
  git -C "${SRC}" ls-files > "${BATS_FILE_TMPDIR}/tracked"
  local f
  while IFS= read -r f; do
    if [[ -f ${SRC}/${f} ]]; then
      mkdir -p -- "$(dirname -- "${REPO}/${f}")"
      cp -p -- "${SRC}/${f}" "${REPO}/${f}"
    fi
  done < "${BATS_FILE_TMPDIR}/tracked"
  commit_template
}

setup() {
  use_template
  printf '%s\n' "${SECRET}" > "${BATS_TEST_TMPDIR}/private.txt"
  export CECH_PRIVATE_TERMS="${BATS_TEST_TMPDIR}/private.txt"
  # Keep go off the network: a case that needs a module fails at once.
  export GOPROXY=off
  cd -- "${REPO}" || return
}

# plant <text>: stage a file holding text.
plant() {
  printf '%s\n' "$1" > "${REPO}/planted.txt"
  g add planted.txt
}

# commit_with_hooks <git commit args...>: commit through scripts/hooks,
# signed off.
commit_with_hooks() {
  run g -c core.hooksPath=scripts/hooks commit -q -s "$@"
  refute_output_has "${SECRET}"
}

# Guards a gate dropped from check:os's depends, and a mise bump after
# which a pattern there, such as lint:*, matches fewer tasks, so that
# CI's check jobs skip a gate. check itself depends only on check:os
# and commits, which CI runs in a job of its own.
@test "check:os runs every gate task but commits" {
  local tasks task
  tasks=$(mise tasks ls --name-only --hidden) || return
  # An empty list would let the loop check nothing.
  run printf '%s\n' "${tasks}"
  assert_output_has "lint:shell"
  run mise run -n check:os
  assert_status 0
  for task in ${tasks}; do
    case "${task}" in
      terms | docs:check | build:check | lint:* | format:check:* | test:*)
        assert_output_has "[${task}] \$"
        ;;
      *) ;;
    esac
  done
}

# Guards a pin bump whose `mise lock` writes a download without a
# checksum, which review of a long lock file diff would likely miss.
@test "every locked download has a checksum" {
  # A lock file laid out in some other way has no platform section, and
  # fails.
  run awk '
    /^\[/ { if (section != "" && !sum) print section; section = "" }
    /^\[tools\..*platforms/ { section = $0; sum = 0; n++ }
    /^checksum = "sha256:[0-9a-f]+"$/ { sum = 1 }
    END { if (section != "" && !sum) print section; if (!n) print "no platform sections" }' mise.lock
  assert_status 0
  assert_output_is ""
}

# Guards a zizmor bump after which --strict-collection no longer makes
# it fail on a file it cannot read, which it would then skip.
@test "lint:actions task fails on a file zizmor cannot read" {
  printf 'version: 2\nupdates: [\n' > .github/dependabot.yml
  g add .github/dependabot.yml
  run mise run lint:actions
  assert_failed
  assert_output_has "failed to load"
}

# Guards a lychee bump after which `hidden` in lychee.toml no longer
# takes in hidden directories such as .github.
@test "docs:check task checks links in hidden directories" {
  mkdir -p .github
  printf '# Note\n\nSee [the guide](hidden-missing-guide.md).\n' > .github/note.md
  g add .github/note.md
  run mise run docs:check -- --offline
  assert_status 2
  assert_output_has "hidden-missing-guide.md"
}

# Guards a lychee bump after which `extensions` in lychee.toml no
# longer makes it read YAML files as text.
@test "docs:check task checks links in YAML files" {
  mkdir -p .github/ISSUE_TEMPLATE
  # lychee reads YAML as plain text, so only a full URL is found.
  printf 'url: file:///yaml-missing-guide.md\n' > .github/ISSUE_TEMPLATE/form.yml
  g add .github/ISSUE_TEMPLATE/form.yml
  run mise run docs:check -- --offline
  assert_status 2
  assert_output_has "yaml-missing-guide.md"
}

# Guards the exclude_path for eval recordings in lychee.toml, or a
# lychee bump's reading of it, leaving out more than evals/**/recordings/,
# so a broken link elsewhere would pass.
@test "docs:check task leaves out eval recordings" {
  local rec=evals/writing/acme-x/acme-x-case/recordings/codex/run/workspace
  mkdir -p "${rec}"
  printf '# Note\n\nSee [the guide](recording-missing-guide.md).\n' > "${rec}/note.md"
  g add evals
  run mise run docs:check -- --offline
  assert_status 0
  cp "${rec}/note.md" note.md
  g add note.md
  run mise run docs:check -- --offline
  assert_status 2
  assert_output_has "recording-missing-guide.md"
}

# Guards a rumdl bump after which fmt --check exits 0 on a file it would
# rewrite.
@test "format:check:markdown task fails on a file it would rewrite" {
  printf '# Note\n\nOne sentence. Another sentence.\n' > note.md
  g add note.md
  run mise run format:check:markdown
  assert_status 1
  assert_output_has "note.md"
}

# Guards the eval exclusions in .rumdl.toml, or a rumdl bump's reading
# of their globs, leaving out more than evals/**/recordings/ and
# evals/**/routing.md, so a badly written file elsewhere would pass.
@test "Markdown checks leave out eval recordings and routing rows" {
  local rec=evals/writing/acme-x/acme-x-case/recordings/codex/run/workspace
  mkdir -p "${rec}"
  printf 'One sentence. Another sentence.\n' > "${rec}/note.md"
  printf '| A commit message | the acme-x skill |\n' > evals/writing/acme-x/routing.md
  g add evals
  run mise run lint:markdown
  assert_status 0
  run mise run format:check:markdown
  assert_status 0
  # The same files elsewhere fail: both fail the lint, and note.md, two
  # sentences on a line, fails the format check too.
  cp "${rec}/note.md" note.md
  cp evals/writing/acme-x/routing.md routing.md
  g add note.md routing.md
  run mise run lint:markdown
  assert_failed
  assert_output_has "note.md"
  assert_output_has "routing.md"
  run mise run format:check:markdown
  assert_failed
  assert_output_has "note.md"
}

# Guards .gitignore listing evals/results/ only at the root, so the
# results cech eval writes in a fixture, which hold local paths,
# could be committed. Not a task, but spec rule 31 of the evals change
# asks for it.
@test ".gitignore keeps eval results out at any depth" {
  run g check-ignore -q evals/results/run.json
  assert_status 0
  run g check-ignore -q cli/internal/app/testdata/eval/complete/evals/results/run.json
  assert_status 0
}

# Guards a mise bump after which --continue-on-error exits 0 when a
# gate fails, or stops the other gates, and a change to the line in
# ci.yml that runs check:os, such as a flag that hides a failure or a
# dropped --continue-on-error. That line shows in the diff, but the
# case runs it, as CI's bash does, on a check:os of its own: good waits
# for bad, which fails.
@test "check fails in CI when a gate fails" {
  local dir="${BATS_TEST_TMPDIR}/ci" line
  line=$(sed -n 's/^ *run: \(mise run\( [^ ]*\)* check:os\)$/\1/p' .github/workflows/ci.yml)
  # Exactly one line, so that the case runs CI's check command and
  # nothing else.
  run printf '%s\n' "${line}"
  assert_output_has "mise run "
  [ "${#lines[@]}" -eq 1 ] || {
    printf 'want one line, got:\n%s\n' "${output}"
    return 1
  }
  mkdir -p "${dir}"
  printf '%s\n' '[task_config]' 'shell = "sh -o errexit -c"' '[tasks.bad]' \
    'run = "exit 1"' '[tasks.good]' 'wait_for = ["bad"]' 'run = "echo good-ran"' \
    '[tasks."check:os"]' 'depends = ["bad", "good"]' > "${dir}/mise.toml"
  cd -- "${dir}" || return
  run bash --noprofile --norc -eo pipefail -c "${line}"
  assert_status 1
  assert_output_has "[bad] exited with status 1"
  assert_output_has "good-ran"
}

# Guards a suite run from a hook or rebase --exec, whose git variables
# would point the cases at the calling repository.
@test "a suite run from git keeps out of the calling repository" {
  # A suite run as a hook or from rebase --exec gets git's repository
  # and identity variables. This one writes config in a repository of
  # its own and checks that git sees the cases' author there.
  local caller="${BATS_TEST_TMPDIR}/caller" suite="${BATS_TEST_TMPDIR}/probe.bats"
  git init -q "${caller}"
  printf 'load %q\n' "${SRC}/test/helpers" > "${suite}"
  cat >> "${suite}" << 'EOF'
setup_file() { setup_suite_env; }
@test "probe" {
  REPO="${BATS_TEST_TMPDIR}/own"
  git init -q "${REPO}"
  g config probe.key set
  case "$(g var GIT_AUTHOR_IDENT)" in
    "Test <test@example.com> "*) ;;
    *) return 1 ;;
  esac
}
EOF
  GIT_DIR="${caller}/.git" GIT_AUTHOR_NAME=Caller GIT_AUTHOR_EMAIL=caller@example.com \
    run bats "${suite}"
  assert_status 0
  assert_output_has "ok 1 probe"
  run git -C "${caller}" config --local probe.key
  assert_status 1
}

# Guards the hook dropping the private list on its way through git and
# mise, or scanning the files on disk instead of the staged ones.
@test "pre-commit hook blocks a staged private term" {
  plant "Write to ${SECRET}."
  printf 'Clean text.\n' > planted.txt
  commit_with_hooks -m "docs: add note"
  assert_status 1
  assert_output_has "planted.txt:1"
}

# Guards the hook missing the author that git passes only in its
# environment, which no run outside a commit shows.
@test "commit-msg hook checks the sign-off against the author" {
  plant "Clean text."
  commit_with_hooks --author "Other <other@example.com>" -m "docs: add note"
  assert_status 1
  assert_output_has "no Signed-off-by: trailer carries the author's email"
}

# Guards the message file that git passes to the hook not reaching the
# term check.
@test "commit-msg hook blocks a tracker key" {
  plant "Clean text."
  commit_with_hooks -m "docs: add note for ABC-123"
  assert_status 1
  assert_output_has "tracker-key"
}

# push_with_hooks <branch>: push a branch to a bare remote through
# scripts/hooks.
push_with_hooks() {
  run g -c core.hooksPath=scripts/hooks push -q origin "$1"
  refute_output_has "${SECRET}"
}

# add_remote: give the case a bare remote that holds main.
add_remote() {
  git init -q --bare "${BATS_TEST_TMPDIR}/remote.git"
  g remote add origin "${BATS_TEST_TMPDIR}/remote.git"
  g push -q origin main
}

# Guards the hook scanning nothing for a branch the remote lacks, as on
# the first push of a pull request's branch.
@test "pre-push hook blocks a private term in a new branch" {
  add_remote
  g switch -q -c topic
  g commit -q --allow-empty -m "docs: add note on ${SECRET}"
  push_with_hooks topic
  assert_status 1
  assert_output_has "private-term-1"
}

# Guards the hook scanning the wrong side of the remote's tip for a
# branch the remote already has.
@test "pre-push hook blocks a private term in an updated branch" {
  add_remote
  g switch -q -c topic
  g commit -q --allow-empty -m "docs: add note"
  g push -q origin topic
  g commit -q --allow-empty -m "docs: add note on ${SECRET}"
  push_with_hooks topic
  assert_status 1
  assert_output_has "private-term-1"
}

# Guards the term check reading the rest of the hook's input, which
# would leave every ref after the first unchecked.
@test "pre-push hook checks every ref of a push" {
  add_remote
  g branch clean
  g switch -q -c topic
  g commit -q --allow-empty -m "docs: add note on ${SECRET}"
  run g -c core.hooksPath=scripts/hooks push -q origin clean topic
  refute_output_has "${SECRET}"
  assert_status 1
  assert_output_has "private-term-1"
}

# mise_install: run mise install offline in the case's repository,
# where the tools are already installed, without the lockfile's online
# check.
mise_install() {
  run env MISE_OFFLINE=1 MISE_LOCKFILE=false mise install
}

# Guards the [hooks] table in mise.toml, which turns the git hooks on:
# an edit that breaks its command, or a mise bump after which install
# no longer runs postinstall, leaves a new clone without the hooks. A
# failing hook only warns, so the case checks the setting, not the
# status alone.
@test "mise install turns the git hooks on" {
  mise_install
  assert_status 0
  assert_output_has "git hooks on: core.hooksPath set to scripts/hooks"
  run git config --get core.hooksPath
  assert_output_is "scripts/hooks"
}

# Guards the condition in the [hooks] table: without it, mise install
# would replace a hooks path the contributor set, which may be how they
# turned the hooks off. Review would likely miss its loss, since
# nothing fails: the hooks just come back on.
@test "mise install keeps a hooks path the clone sets" {
  git config core.hooksPath .git/hooks
  mise_install
  assert_status 0
  run git config --get core.hooksPath
  assert_output_is ".git/hooks"
}

# Guards a change to check-shell or staged-tree after which check-shell
# lists the files on disk instead of the staged tree.
@test "pre-commit hook lints the staged shell code" {
  # shellcheck disable=SC2016 # the planted script must hold a literal $1
  printf '#!/bin/sh\necho $1\n' > scripts/bad
  g add --chmod=+x scripts/bad
  # shellcheck disable=SC2016 # the fixed copy on disk is not staged
  printf '#!/bin/sh\necho "$1"\n' > scripts/bad
  commit_with_hooks -m "chore: add script"
  assert_status 1
  assert_output_has "SC2086"
}

# Guards actionlint linting the workflows on disk instead of those in
# the hook's checkout, which has no .git.
@test "pre-commit hook lints the staged workflows" {
  mkdir -p .github/workflows
  printf 'on: push\njobs:\n  a:\n    steps: []\n' > .github/workflows/bad.yml
  g add .github/workflows/bad.yml
  rm .github/workflows/bad.yml
  commit_with_hooks -m "ci: add workflow"
  assert_status 1
  assert_output_has '"runs-on" section is missing'
}

# Guards a zizmor bump that changes what it reads in a checkout without
# .git, or which audits --pedantic adds.
@test "pre-commit hook finds a staged unpinned action" {
  mkdir -p .github/workflows
  printf '%s\n' 'name: x' 'on: push' 'permissions: {}' 'jobs:' '  a:' \
    '    name: a' '    runs-on: ubuntu-24.04' '    steps:' \
    '      - uses: actions/checkout@v4' '        with:' \
    '          persist-credentials: false' > .github/workflows/tag.yml
  g add .github/workflows/tag.yml
  rm .github/workflows/tag.yml
  commit_with_hooks -m "ci: add workflow"
  assert_status 1
  assert_output_has "unpinned-uses"
  # Reported only with --pedantic.
  assert_output_has "concurrency-limits"
}

# Guards a change to check-go or staged-tree after which check-go finds
# cli/ somewhere other than in the staged tree, so the hook checks the
# working copy and passes.
@test "pre-commit hook lints the staged Go code" {
  printf 'package bad\n\nimport "os"\n\n// Remove drops its error.\nfunc Remove() { os.Remove("x") }\n' > cli/bad.go
  g add cli/bad.go
  printf 'package bad\n' > cli/bad.go
  commit_with_hooks -m "feat(cli): add bad code"
  assert_status 1
  assert_output_has "(errcheck)"
}

# Guards a rumdl bump that changes which files it finds in the hook's
# checkout or which settings it reads there, such as the sentence per
# line that only .rumdl.toml asks for.
@test "pre-commit hook lints the staged Markdown" {
  printf '# Note\n\nOne sentence. Another sentence.\n' > note.md
  g add note.md
  printf '# Note\n\nOne sentence.\nAnother sentence.\n' > note.md
  commit_with_hooks -m "docs: add note"
  assert_status 1
  assert_output_has "note.md:3:1: [MD013]"
}

# Guards check-adr or staged-tree reading the ADRs on disk instead of
# the staged ones, so that the hook passes an ADR over the limit.
@test "pre-commit hook checks the staged ADRs" {
  local i
  for ((i = 0; i < 80; i++)); do
    printf 'w w w w w w w w w w\n'
  done > docs/adr/0099-long.md
  g add docs/adr/0099-long.md
  printf 'Short.\n' > docs/adr/0099-long.md
  commit_with_hooks -m "docs(adr): add a long one"
  assert_status 1
  assert_output_has "0099-long.md: 800 words of prose"
}
