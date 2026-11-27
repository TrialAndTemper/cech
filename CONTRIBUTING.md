# Contributing to CECH

Thank you for helping.
This page covers set-up, the gates, writing, commits, issues, pull requests and keeping CECH vendor-neutral.
Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md).
Report security problems privately, as [SECURITY.md](SECURITY.md) explains, not in an issue.

## Before you start

The [architecture decision records](docs/adr/README.md) (ADRs) hold the decisions CECH rests on and the reasons for them, the [reference](docs/reference/README.md) describes what CECH does now, and the [guides](docs/guides/README.md) walk through one job each, step by step.
A change that fits the accepted ADRs needs no new one.
A new or reversed decision, or a change that adds repo-wide machinery such as a command, a hook or a file format, needs a new ADR or a change to an accepted one ([ADR 1](docs/adr/0001-record-architecture-decisions.md)).
An ADR holds no detail such as keys, flags and messages: a change to such detail edits its reference page, or has a spec in `changes/`, with a test for each rule, as [changes/README.md](changes/README.md) explains.
For a larger change, open an issue first so we can agree on the approach.
Ask questions and share ideas in [Discussions](https://github.com/TrialAndTemper/cech/discussions); issues are for bugs and proposals.

You may use an agent, but you answer for anything you submit: read all of it, and be able to explain each decision in your own words.

By contributing you agree that your work is licensed under the licence of the files it adds or changes: MIT unless a file or folder says otherwise ([ADR 3](docs/adr/0003-licence-and-contributions.md)).
Text copied or adapted from another project needs a licence that [ADR 3](docs/adr/0003-licence-and-contributions.md) item 4 accepts (permissive, not copyleft), and so does a Go module the CLI builds in.
Copied text also needs its notice and, in a skill, a source note naming the upstream project and the commit it came from; rewrite it where you can.
[ADR 23](docs/adr/0023-forking-upstream-skills.md) says what a fork's `NOTICE` records and how a fork takes in upstream changes:

- A fork's `NOTICE` keeps upstream's notices word for word: a term check hit in one goes in the check's allowlist, never in a rewrite.
- To take in upstream changes, diff upstream's listed paths from the pinned commit to a newer one, and apply only the changes CECH wants, rewritten to its rules.
  The change moves the pinned commit, updates the entry, and names the old and new upstream commits, so the reviewer can read it beside that range.
- Remove an entry only when no derived text is left, say so in the change, and move upstream's credit to `CREDITS.md`.

The notice for text in a skill goes in the skill folder's `NOTICE`; any other goes in [NOTICE](NOTICE).
A skill based on a person's unpublished work ships only once they agree; credit published work by citing it.

## Set up

You need git, zip, unzip and [mise](https://mise.jdx.dev/getting-started.html) 2026.10.3 or later.
mise installs the exact tool versions pinned in `mise.toml` and runs the gates as tasks ([ADR 5](docs/adr/0005-gates-and-tool-pins.md)).
On Windows, use Git Bash: the tasks run with `sh`.

In a new clone, trust the repository's `mise.toml` and install the tools, which also turns on the [git hooks](#git-hooks):

```sh
mise trust
mise install
```

mise reads `mise.toml` only after `mise trust`.
If your mise runs with its `paranoid` setting, every change to `mise.toml` takes the trust away again, including a change from a pull, checkout or rebase.
Run `mise trust` after such a change.
Until then mise refuses the file, and every tool it provides, even one from your global config, fails with an error about untrusted config files.

## Run the gates

```sh
mise run check
```

This runs every gate, as CI does.
`mise run <gate>` runs one, and `mise tasks` lists every task:

| Task | Checks |
| --- | --- |
| `commits` | commit message format and sign-off |
| `terms` | names and data that must not be in the repository |
| `lint` | Markdown, ADR numbering, index, length and links, shell scripts, workflows, the CLI's Go code, the marketplace's plugins and the eval folders |
| `format:check` | formatting of Markdown, shell scripts and Go code |
| `test` | the tests of the CLI, and of the gate scripts (not on Windows) |
| `docs:check` | links in the Markdown, YAML and text files; needs the network |
| `build:check` | the files `cech build` generates match their sources |

`mise run format:fix` rewrites the files the format check would change.

The link check also reads hidden directories such as `.github/`.
GitHub rate-limits anonymous requests and hides private repositories from them, so links to github.com may fail without a token.
lychee sends `GITHUB_TOKEN`, if set, only to GitHub:

```sh
GITHUB_TOKEN=$(gh auth token) mise run docs:check
```

With a token, lychee checks only that a GitHub repository exists, not the file or heading a link names.

CI runs the gates on every pull request and every push to `main`: `mise run check:os`, every gate but `commits`, on Linux, macOS and Windows, and `commits` once on Linux, in its own job.
A new gate goes into `check:os` in `mise.toml`; the workflow needs no change.
A pull request merges only when CI passes.

A test that fails only sometimes is not fixed by a green rerun: open an issue for it, then fix it, or skip it with a reason that names the issue.
A skipped test of a gate script leaves a way for that gate to pass when it should fail (see [Writing](#writing)), so fix it before the next change to that gate.

### The CLI's Go gates

The `cech` CLI is a Go module in `cli/` ([ADR 15](docs/adr/0015-the-cech-cli.md)).
mise installs the tools these tasks need, and `scripts/check-go` runs them in `cli/` with the pinned Go only:

| Task | Runs |
| --- | --- |
| `lint:go` | `go vet`, golangci-lint with the linters in `cli/.golangci.yml`, and `go mod tidy -diff` |
| `lint:licenses` | go-licenses: licences outside the list in `scripts/check-go`, or unidentified, in the CLI command's external dependencies, including transitive imports, on each system a release builds for, whatever the machine ([ADR 3](docs/adr/0003-licence-and-contributions.md) item 4); and a missing Go notices file |
| `format:check:go` | the diff that gofumpt and goimports would apply; `format:fix:go` applies it |
| `test:go` | `go test`, with the race detector where the platform has one, cgo is on (it needs a C compiler) and the race runtime builds |
| `vuln` | govulncheck: known vulnerabilities in the CLI and its Go release, for each release target; needs the network |

Golden files in `cli/internal/app/testdata/` hold the exact output of each command except the scripts `completion` prints, which are Cobra's; `commandline.golden` holds the help of every command.
The `out/` tree of each fixture marketplace under `testdata/build/` holds what `cech build` writes.
After an intended change to the output, rewrite them and review the diff:

```sh
mise -C cli exec -- go test ./internal/app -update
```

`check` leaves out `vuln`, since a new report in its database can fail a branch that has not changed.
CI runs `vuln` on pull requests that touch the CLI or its tools, without blocking them, and daily on `main`, where a failure opens an issue; a CLI release runs it too, and a report blocks the release ([ADR 29](docs/adr/0029-releasing-the-cech-cli.md)).

`mise run build:check`, part of `check`, builds `cech` from the checkout and runs `cech build --check` on the repository ([ADR 18](docs/adr/0018-generated-files.md) item 7).
It fails when a generated file differs from its sources: `data/marketplace.toml` ([ADR 17](docs/adr/0017-repository-data-and-state.md) item 7), CECH's categories in `cli/internal/marketplace/categories.toml`, the root `LICENSE`, and each plugin's `plugin.json`, `SKILL.md` and reviewer agents.
Change the source, then let `mise run build:fix` rewrite the generated files with the same `cech`.

A new Go dependency says on its line in `cli/go.mod` why it is there ([ADR 16](docs/adr/0016-building-the-cech-cli.md) item 1), and `lint:licenses` checks its licence.
Upgrade a module only for a fix or a feature the CLI needs.
A Go upgrade adds `.github/go-notices/<version>.txt`, which [CLI releases](docs/reference/cli-releases.md#files) describes, and `lint:licenses` fails without it; a change that builds a standard library or runtime package into the binaries that they did not hold before, such as a new import or module, updates it:

1. In the standard library and runtime packages that `go list -deps` gives for `./cmd/cech` on each release target, list the files that hold others' code or data, such as a copyright that is not The Go Authors' or tables generated from Unicode's data.
2. Check with `go tool nm` on a build without `-s -w` which of their functions the binaries hold.
3. Copy each notice from that Go's source.

Output that scripts rely on ([the CLI reference](docs/reference/cli.md)) has golden files.

`mise run lint:evals`, the eval gate, builds `cech` from the checkout, as `build:check` does, and runs `cech eval --check` on the eval folders in `evals/` ([ADR 25](docs/adr/0025-evals.md) item 5).
It runs no agent; [Evals](docs/reference/evals.md) says what it checks, what an eval folder holds and how a recorded run is trimmed.
[Write a plugin's evals](docs/guides/plugin-evals.md) walks through making an eval folder and reading the check's result.

`mise run lint:plugins` builds `cech` from the checkout and runs `cech validate` offline as part of `check`.
Warnings and errors follow the [CLI reference](docs/reference/cli.md#cech-validate).

### Git hooks

The hooks in `scripts/hooks/` run some of the gates before git records a commit or sends a push.
`mise install` turns them on: it sets `core.hooksPath` to `scripts/hooks` in your clone, unless git already has a hooks path, from your clone or your global config.
The path is relative, so each worktree runs the hooks in its own checkout.

`pre-commit` runs the term check, lint and format checks on what is staged, `commit-msg` checks the message, and `pre-push` runs the term check on what the push sends; none runs the tests or the checks that need the network.
They save a round trip to CI, which is the authority for every rule but the [private term tier](#a-private-term-list).

To skip the hooks for one commit or push, pass `--no-verify`.
To turn them off for good, set `core.hooksPath` to another folder, such as `.git/hooks`, and `mise install` leaves it alone.
If you set it to an absolute path before, every worktree runs that one checkout's hooks: run `git config --unset core.hooksPath`, then `mise install`.

## Writing

- Markdown has one sentence per line, never wrapped; shorten a long sentence rather than break it ([ADR 7](docs/adr/0007-markdown-source-format.md)).
  `mise run format:fix` reflows it.
  Text copied word for word from upstream keeps its own layout: exempt its file, or a marked part, in rumdl's settings or with a disable comment, and give the reason next to it.
- Refer to Claude Code and Codex as harnesses, the programs that run an agent ([ADR 8](docs/adr/0008-a-marketplace-you-extend-not-fork.md)).
  "Tool" means something else: a tool pinned in `mise.toml`, the `tool` plugin category, a tool an agent calls, or a command-line program.
- Exported Go declarations need doc comments, except test entry points and methods on unexported receiver types; comments on unexported declarations are optional.
  A function or method's comment starts with its name and explains what it returns or does, following [Go Doc Comments](https://go.dev/doc/comment#func).
  Refer to each parameter or named result by name when its meaning is not clear from the signature alone.
- Keep CLI messages and other user-facing text, such as a gate's findings, task descriptions and issue forms, free of ADR citations: the reader may have no copy of the ADRs.
  Cite the ADR and its item in a comment next to the message instead.
  A message whose subject is an ADR, such as a finding of `mise run lint:adr` on a link to a later ADR, may name that ADR.
- Shell scripts are POSIX sh, pass shellcheck and shfmt, and run under dash, macOS sh and Git Bash, apart from the harness probes and `scripts/build-release`, which run on Linux and macOS only.
  A change to a gate script comes with a test in `test/` for each way the gate could pass when it should fail, such as a lost finding or a skipped check, where review would likely miss it: most such faults lie outside the diff, after a tool bump, on another platform or on the staged tree.
  A comment on each case names the way it guards, and the case runs the script, task or config file that could let the gate pass, not the tool on its own.
  Check any other way by hand when the gate is added or changed, and say so in the pull request.
  A gate that fails when it should pass shows itself the first time it runs, and needs no test.
- A test in `test/` or `cli/` checks CECH's own code: a script, a task, a config or data file, the CLI's logic, or an option CECH chooses for a tool or library.
  A case that guards how that code handles a difference between shells or platforms checks CECH's code too.
  A case that only a change in Go, the shell, a tool or a library could break stays out.
  Where CECH relies on a tool or library feature, one case that runs CECH's code shows that the feature still works.
  A case that takes the same branch of CECH's code as another, with no new kind of input, stays out too.
- A skill that uses a role ([ADR 21](docs/adr/0021-roles.md)) carries an eval with and without `.cech/roles.toml`, on every harness.
- A skill that reads its file in `.cech/` ([ADR 17](docs/adr/0017-repository-data-and-state.md)) carries an eval with and without that file, on every harness.
- Keep an ADR under 800 words of prose outside fenced code blocks, and link only to earlier ADRs, except in a `superseded by` status ([ADR 1](docs/adr/0001-record-architecture-decisions.md) item 6); `mise run lint:adr` counts the words and checks the links and their form `[ADR N](NNNN-title.md)`.
- Until the catalogue's first final release `v0.1.0`, an accepted ADR is edited in place, and the commit says why; neither a release candidate nor a CLI release ends that time.
  From then on, it is not rewritten, apart from fixes to typos, links and wording that keep the meaning, which review checks: a refinement goes in a dated amendment note, and a different choice in a new ADR that supersedes it ([ADR 1](docs/adr/0001-record-architecture-decisions.md)).

## Commits

Commits are the record of the project ([ADR 6](docs/adr/0006-change-record.md)): reviewers read each one, and the reason for a change belongs in its message, not only in the pull request.

- Make each commit one logical change that leaves the gates passing.
- Bump a formatter or linter in its own commit, together with the changes it makes to files.
- Write the header in the [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/) form `type(scope): summary`, at most 72 characters, imperative, with no final full stop.
  Types: `feat`, `fix`, `docs`, `refactor`, `perf`, `test`, `build`, `ci`, `chore`, `revert`.
  The scope is a plugin name or an area such as `cli`, `adr`, `ci` or `checks`, in lower-case words joined by `-`; leave it out when a change spans areas.
  A revert uses `revert:` and the reverted header, not git's default `Revert "…"`.
- Leave a blank line after the header.
  In the body, say why, wrapped at 72 characters.
- Mark a breaking change with `!` after the scope and a `BREAKING CHANGE:` footer saying what users must do.
  Before the first release of the CLI or of the catalogue, a change to that one is not breaking: leave out the `!` and the footer ([ADR 24](docs/adr/0024-what-a-version-change-means.md) item 6).
- Add a `Co-authored-by:` trailer for each other author, human or tool.
- When a commit works on an issue, name the issue in a `Refs: #N` trailer, one for each issue; a closing keyword such as `Closes` goes only in the pull request description.
- Link only to public pages that last, such as a CECH issue, a spec or an upstream commit.

The `commits` gate checks each commit's header, that its `Signed-off-by:` carries the commit author's email, and that its `Refs: #N` lines (colon included) and `Co-authored-by:` lines are trailers git reads; it fails while a fixup, squash, amend or merge commit remains, and reviewers check the rest of these rules.

### Sign-off

Every commit carries a `Signed-off-by:` trailer with your name and the email git records as the commit's author.
It states that you may submit the work under its licence ([Developer Certificate of Origin](https://developercertificate.org/)).
`git commit -s` adds it.

The term check flags email addresses that are not on its allowlist, including those in sign-off and `Co-authored-by:` trailers.
Either set your email for this repository to your GitHub no-reply address:

```sh
git config user.email "<id>+<user>@users.noreply.github.com"
```

or add each such address, in the same pull request, to the allowlist of authors and sign-offs under the `email` rule in `checks/terms/rules.toml`.
Please use a personal address, not one from your employer.

## Issues

Issues are for bugs and for proposals whose form you can fill in; an idea not yet ready for a proposal form goes to the Ideas category of [Discussions](https://github.com/TrialAndTemper/cech/discussions/categories/ideas).
A new issue gets `triage` and its kind, `bug` or `proposal`, from its form.
A maintainer then gives it one status label at a time, replacing the last:

| Label | Meaning |
| --- | --- |
| `triage` | New; not looked at yet |
| `backlog` | Accepted, but not ready to start |
| `todo` | Ready: someone could start without more questions |
| `in progress` | Someone owns it and is working on it |

A new plugin is proposed with the [Plugin form](https://github.com/TrialAndTemper/cech/issues/new?template=plugin.yml), which proposes its skill too ([ADR 11](docs/adr/0011-one-plugin-one-skill.md)).
The form asks for a decided design: the skill's rules, the prompts that should and should not load it, and the options rejected; several answers become the plugin's eval cases ([ADR 25](docs/adr/0025-evals.md)).
Maintainers challenge the design in the issue's comments, and the person who filed it answers there or edits the issue.
A maintainer moves an accepted plugin proposal to `todo` only once it names an owner, or the maintainers agree to own the plugin ([ADR 13](docs/adr/0013-attribution.md)); until then it stays in `backlog`, where a maintainer may add `help wanted`.
Proposing a plugin does not grant write access.

When an issue is finished, a maintainer removes its status label.
The pull request that finishes an issue closes it when it merges ([Pull requests](#pull-requests)); a maintainer closes by hand any other issue, such as a settings change, with GitHub's reason (completed, not planned or duplicate) and a comment saying what was done or which issue it duplicates.

A maintainer may add area labels beside the status, one for each part of the repository the issue touches:

| Label | Area |
| --- | --- |
| `documentation` | The docs, ADRs or guides |
| `cli` | The `cech` CLI in `cli/` |
| `gates` | Gate scripts in `scripts/`, mise tasks and the term check in `checks/` |
| `tests` | Work on the tests themselves, such as gaps, flaky cases or the bats helpers in `test/`; a test for a change in another area takes that area's label |
| `ci` | CI and scheduled workflows in `.github/workflows/` |
| `dependencies` | Tool pins in `mise.toml` and Go modules in `cli/go.mod` |
| `portability` | Behaviour that differs by operating system, shell or harness |
| `skills` | Skills and plugins in the marketplace |

A maintainer may also add `security` for a public security finding, such as a vulnerable dependency, `accessibility` for a barrier for people with disabilities, `good first issue` for an issue suited to a newcomer, and `help wanted` for one where outside help is welcome.
A vulnerability report itself goes through [SECURITY.md](SECURITY.md), not an issue.

## Pull requests

- In the description, write `Closes #N` for each issue the pull request finishes, so that merging it closes the issue and links the two.
  Write `Refs #N` for an issue it does only part of.
- To ask a plugin's owner or maintainers about a change to it, mention them in the pull request by GitHub user name: `author.url` in its `plugin.json` links to the owner's GitHub page, and `metadata.maintainers` lists the others.
- Rebase your branch on the latest `main` rather than merging `main` into it.
- Push review fixes as fixup commits, aimed at the commit they fix:

  ```sh
  git commit -s --fixup=<commit>
  ```

- While a pull request is in review, its author and reviewers push only small fixes to it, such as a typo, a broken link or a failing gate.
  A change to what the pull request decides, such as a different option, a new rule or a dropped criterion, starts as a review comment and is pushed only once a maintainer agrees in the thread; a maintainer decides such a change on their own.
- Where a pull request needs an ADR or a spec ([Before you start](#before-you-start)), its reviewers judge the ADR or spec before the code; in any pull request, they leave to the gates what the gates check.
- A reviewer who runs an agent posts in their own review only the findings they have checked and agree with, never the agent's raw output.
- After the reviewers approve, fold the fixups in, rebasing if `main` moved:

  ```sh
  git fetch origin
  git rebase --autosquash origin/main
  git push --force-with-lease
  ```

  The commit gate fails while any `fixup!`, `squash!` or `amend!` commit remains.
- Folding the fixups in, or rebasing with no conflict, keeps the approval: GitHub's rule for stale approvals decides ([how](docs/reference/approval-diff.md)).
  A change made while folding, such as a resolved conflict, makes GitHub dismiss the approval, and the approval diff comment on the pull request then shows the reviewer what changed since they approved.
- A maintainer adds the pull request to the merge queue.
  The queue runs the gates on the latest `main`, then merges by rebase, so `main` keeps your commits in a straight line.
  A branch needs a rebase only for a real conflict.
- A reviewer who withdraws an approval while the pull request waits in the queue also removes it from the queue.

## Keep CECH vendor-neutral

CECH holds nothing specific to a private organisation: no internal names, hosts, emails, products, ids or quotes in files, commit messages, or branch and tag names ([ADR 4](docs/adr/0004-vendor-neutrality.md)).
Examples use invented data such as `example.com`, `*.example`, `*.test` and the company `acme`.

The term check enforces this with rules in `checks/terms/`.
For a false positive from a public rule, add an allowlist entry there, or put `cech-terms: allow <reason>` on the same line.

### A private term list

If you work with private material, such as an employer's internal host names, code names or customer names, keep your own list of terms that must never reach CECH.
The term check reads it from the file named by `CECH_PRIVATE_TERMS`; when that is unset, from `.private/denylist.txt` in the clone, which git ignores, or else from `~/.config/cech/private-terms.txt`, or from `cech/private-terms.txt` under `XDG_CONFIG_HOME` if that is set.
To use another list for one run:

```sh
CECH_PRIVATE_TERMS=~/private-terms.txt mise run terms
```

Put one case-insensitive regular expression in Go's RE2 syntax on each line; a line that starts with `#` is a comment, and a line may not contain `'''`.
A hit names the file, the line and the term's line number in the list, never the term.
The allowlists and the inline marker do not apply to this tier: fix a false positive in the list itself, for example with a narrower expression.
If `CECH_PRIVATE_TERMS` is set but is not a readable file, the check stops with an error that leaves out the path; without either default file, this tier is skipped, and the check says so.
CI never runs this tier; it runs only in the git hooks and when you run the check yourself.
If you keep a list, leave the [hooks](#git-hooks) on: `pre-push` stops a push that would make a term public, unless you push with `--no-verify`.
Keep the list in `~/.config/cech/private-terms.txt`: the hooks then find it in every clone and worktree, even when an editor or another git client starts them without your shell profile, which a variable set only in your profile does not reach.
Do not set `CECH_PRIVATE_TERMS` in mise's config, since mise's value overrides one given on the command line.

### For maintainers

The code owners file, written by hand, names the maintainers team for every path, so the team gets every review request ([ADR 13](docs/adr/0013-attribution.md) item 4).

Run `cech eval` only on changes you have read, a contributor's pull request included: a run is held in by its container alone, and a skill under test can tell the model to run any command ([ADR 26](docs/adr/0026-eval-runs-in-containers.md) item 5).

Two rulesets guard `main`.
The gate ruleset holds the gates, the branch rules and the merge queue, and nobody bypasses it; to repair `main` or a gate, an organisation owner may lift it for that change and opens an issue saying what was done and why.
The review ruleset requires the approval of a code owner, here any maintainers team member, and dismisses stale approvals.
The maintainers team is exempt from it, so a maintainer can queue their own pull request without review ([ADR 5](docs/adr/0005-gates-and-tool-pins.md) item 3).

Before you queue a pull request, run the private tier over its commits with your own list, from a clean checkout of `origin/main`:

```sh
git fetch origin main
git fetch origin pull/<number>/head
head=$(git rev-parse FETCH_HEAD)
git switch --detach origin/main
CECH_PRIVATE_TERMS=<your list> mise run terms -- --range "$(git merge-base origin/main "${head}")..${head}"
git switch -
```

It catches only the terms in your list.
The check also scans what you have staged, the ref names in your clone and its tag messages: only a hit that names a commit belongs to the pull request, and any other comes from your clone or from `main` itself, so do not report it on the pull request.
On a hit in the pull request, do not queue it: tell its author which commit and line to reword or rewrite, without naming the term, or narrow your list if the hit is a false positive.
The term is already public in the pull request's branch; rewording keeps it out of `main` only.

Then queue the commit you checked, so that a later push to the branch cannot reach the queue unchecked:

```sh
gh api graphql -f query='mutation($id:ID!,$oid:GitObjectID!){enqueuePullRequest(input:{pullRequestId:$id,expectedHeadOid:$oid}){mergeQueueEntry{state}}}' \
  -f id="$(gh pr view <number> --json id -q .id)" -f oid="${head}"
```

`gh pr merge` does not queue a pull request while auto-merge is off.
