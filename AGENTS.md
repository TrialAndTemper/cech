# Agent operating contract

## Where am I?

The root of CECH, a marketplace of agent skills for Claude Code and Codex that organisations extend rather than fork ([README](README.md)).
It has no skills yet: the tree holds the decision records; the pages on what CECH does now; the guides to one job each; a first `cech` CLI that prints its version, generates a marketplace's files, validates a marketplace's plugins, checks and runs a marketplace's eval cases, and sets up a project with a marketplace release; the workflow that releases the CLI; the image `cech eval` runs them in; the gates that check every change; and their tests.
This layer answers for every path, with [`images/AGENTS.md`](images/AGENTS.md) adding the rules for container images; an `AGENTS.md` in an eval fixture project (`project/` or `project.staged/`), whether under `evals/` or in a fixture marketplace under `cli/internal/app/testdata/`, is test data for eval runs, not a layer.

## What belongs to this layer?

Everything tracked in the repository.
People and agents follow the same rules: [CONTRIBUTING.md](CONTRIBUTING.md) says how to work and the ADRs say why, and this file routes to them and adds the few that matter most to agents.

## Local boundaries

A lower `AGENTS.md`, such as `images/AGENTS.md`, adds or narrows rules for its own paths and never weakens one from this file.

- The ADRs in `docs/adr/` record decisions and their reasons, not the detail that carries them out ([ADR 1](docs/adr/0001-record-architecture-decisions.md) item 2): what CECH does now is in `docs/reference/` and the code, the guides are in `docs/guides/`, how contributors work is in `CONTRIBUTING.md`, and a change's own rules and tests are in `changes/` ([ADR 2](docs/adr/0002-where-each-kind-of-text-lives.md)).
  Read the ADRs a change touches before designing it; a new or reversed decision needs a new ADR or a change to an accepted one, in the form ADR 1 item 5 sets.
  Read `changes/done/` only for the history of a change.
- Keep files, commit messages, and branch and tag names vendor-neutral ([ADR 4](docs/adr/0004-vendor-neutrality.md)): nothing specific to a private organisation, and invented examples such as `example.com` and `acme`.
  Never copy text from git-ignored notes into the tree; rewrite it, run `mise run terms`, and let a person read it.
- Text from another project needs a compatible licence, its notice and, in a skill, a source note naming the upstream project and commit ([ADR 3](docs/adr/0003-licence-and-contributions.md)); a skill that forks such text follows [ADR 23](docs/adr/0023-forking-upstream-skills.md).
  The notice for text in a skill goes in the skill folder's `NOTICE`; any other goes in the root `NOTICE`.
- ADR evidence cites tree files, dates and the versions of harnesses and tools, never pull request or issue numbers, so each ADR stands alone.
- Commit messages and other published text link only to public, lasting pages, never to an agent session or a page that needs a login ([ADR 6](docs/adr/0006-change-record.md)).
- Push, open a pull request, or merge or queue one only when a person asks; run the private term tier before each push ([CONTRIBUTING.md](CONTRIBUTING.md#a-private-term-list)) and before queueing ([For maintainers](CONTRIBUTING.md#for-maintainers)).

## Routing

| Change | Destination | Rule or reference |
| --- | --- | --- |
| A new decision that is costly to reverse, also added to `docs/adr/README.md` | `docs/adr/` | [ADR 1](docs/adr/0001-record-architecture-decisions.md) |
| The detail of a file, command or check that users or scripts rely on, or a guide to one job, in the same commit as the behaviour | `docs/reference/`, or `docs/guides/` for a guide | [ADR 2](docs/adr/0002-where-each-kind-of-text-lives.md) items 2 and 6 |
| A change's spec, test plan, brief, research or spike results, before or with its code, in a folder `YYYY-MM-DD-short-title/`; moved to `done/` once a test or a recorded check by hand covers each criterion | `changes/` | [changes/README.md](changes/README.md) |
| A gate's behaviour, with its task in `mise.toml` and tests in `test/` | `scripts/` | [ADR 5](docs/adr/0005-gates-and-tool-pins.md) |
| A harness probe that runs unattended, named after its entry in the harness data file, which has `unattended = true` | `scripts/probes/` | [ADR 9](docs/adr/0009-native-harness-features-first.md) item 4, [harness data file](docs/reference/harness-data.md) |
| A CLI command or package, with its Go tests, or the CLI's release workflow `release-cli.yml` with its scripts `plan-release` and `build-release`, their cases in `test/plan-release.bats` and `test/build-release.bats` and the targets in `scripts/lib/release-targets.sh`, its notes settings `cliff.toml` and Go's notices for each Go version in `go-notices/` | `cli/`, `.github/`, `scripts/`, `test/` | [ADR 15](docs/adr/0015-the-cech-cli.md); [ADR 18](docs/adr/0018-generated-files.md) for what `cech build` reads and writes; [ADR 29](docs/adr/0029-releasing-the-cech-cli.md) and [CLI releases](docs/reference/cli-releases.md) for releases |
| The catalogue's namespace, description or owner, or the roles it defines, then `mise run build:fix` | `data/marketplace.toml` | [ADR 17](docs/adr/0017-repository-data-and-state.md) item 7 |
| Adding, removing or merging one of CECH's categories, then `mise run build:fix` | `cli/internal/marketplace/categories.toml` | [ADR 12](docs/adr/0012-categories-and-names.md) item 1; [ADR 24](docs/adr/0024-what-a-version-change-means.md) for removing or merging |
| A plugin's evals: its fixture project, routing rows and cases, each case with its `cech.toml` and recorded runs of both harnesses, checked by `mise run lint:evals`; the release check's report `evals/reports/<commit>.md`, which `cech eval` writes and a pull request commits, never edited by hand | `evals/<category>/<plugin>/`, `evals/reports/` | [ADR 25](docs/adr/0025-evals.md) item 2, [evals](docs/reference/evals.md) |
| A Go dependency, with its reason on its line | `cli/go.mod` | [ADR 16](docs/adr/0016-building-the-cech-cli.md) item 1 |
| A public term rule or an allowlisted email address | `checks/terms/` | [ADR 4](docs/adr/0004-vendor-neutrality.md) |
| A tool pin, a task or the hook that turns the git hooks on, then `mise lock` for a pin | `mise.toml` | [ADR 5](docs/adr/0005-gates-and-tool-pins.md) for a pin, [ADR 5](docs/adr/0005-gates-and-tool-pins.md) item 1 for a task, item 4 for the hook |
| A CI step that is not a gate task; a new gate is a task in `check:os` once what it checks exists | `.github/workflows/ci.yml` | [ADR 5](docs/adr/0005-gates-and-tool-pins.md) items 1, 5 and 6 |
| A check that reports or runs on a schedule but never blocks a merge | `.github/workflows/` | [ADR 5](docs/adr/0005-gates-and-tool-pins.md) items 6 and 7 |
| The approval diff comment's script `approval-diff`, with its cases in `test/approval.bats` | `scripts/approval-diff` | [ADR 6](docs/adr/0006-change-record.md) item 5, [the diff comment](docs/reference/approval-diff.md) |
| The script `approval-comment` that posts the approval diff comment, with its option cases in `test/approval.bats` and the hand check the page describes | `scripts/approval-comment` | [ADR 6](docs/adr/0006-change-record.md) item 5, [the diff comment](docs/reference/approval-diff.md#how-it-runs) |
| The approval diff comment's workflows `approval-relay.yml` and `approval.yml` | `.github/` | [ADR 6](docs/adr/0006-change-record.md) item 5, [ADR 5](docs/adr/0005-gates-and-tool-pins.md) item 6, [the diff comment](docs/reference/approval-diff.md) |
| A rule for contributors; route agents to it from here | `CONTRIBUTING.md` | [ADR 2](docs/adr/0002-where-each-kind-of-text-lives.md) item 1 |

## Direct ownership

| Path | Responsibility |
| --- | --- |
| `docs/` | Documents for people: decision records in `adr/`, the pages on what CECH does now in `reference/`, guides to one job each in `guides/`, and the catalogue page `catalogue.md` that `cech build` generates; an accepted ADR is edited in place until the catalogue's first final release `v0.1.0`, and from then on changes only by an amendment note or a superseding ADR, apart from fixes to typos, links and wording that keep the meaning |
| `changes/` | Working material for people and agents, one folder per change, finished ones in `done/`; not a changelog |
| `scripts/` | Gate, CI and harness probe scripts in POSIX sh that run under dash, macOS sh and Git Bash, the harness probes and `build-release` on Linux and macOS only; `scripts/lib/` holds the helpers they source and the release targets, `scripts/hooks/` the git hooks that `mise install` turns on, `scripts/probes/` the harness probes that `run-probes` runs |
| `data/` | Hand-written data on the marketplace: `marketplace.toml`, its namespace, description, owner and roles ([ADR 17](docs/adr/0017-repository-data-and-state.md) item 7) |
| `.claude-plugin/` | The marketplace catalogue `marketplace.json`, which `cech build` generates |
| `checks/` | Public tiers of the term check; the private tier lives outside git |
| `cli/` | The `cech` CLI, Go module `github.com/TrialAndTemper/cech/cli`: `cmd/cech` for `main`, `internal/` for the rest, golden files and fixture marketplaces in `testdata/`, linter settings in `.golangci.yml`; `internal/marketplace/skill-fields.toml` pins the Agent Skills fields for `cech validate` |
| `images/` | Container images that CECH builds and publishes, with their own layer, [`images/AGENTS.md`](images/AGENTS.md) |
| `test/` | bats suites for the scripts and tasks; a script change adds the cases, and the hand checks in the pull request, that [CONTRIBUTING.md](CONTRIBUTING.md#writing) asks for |
| `mise.toml` | Exact tool pins, every task, and the install hook that turns the git hooks on; the single entry point for the gates |
| `mise.lock` | Downloads and checksums for each pin and platform, or only the version of a pin built from source, written by `mise lock` |
| `.github/` | The CI workflow, the approval diff, vulnerability check, harness probe, CLI release and eval image workflows, git-cliff's settings for release notes in `cliff.toml` and Go's notices in `go-notices/`, issue forms, pull request template, and the hand-written code owners file, which says who reviews which paths ([ADR 13](docs/adr/0013-attribution.md) item 4) |
| `.rumdl.toml` | Markdown lint and format settings: sentence per line, no line limit; leaves out eval recordings and routing rows, and lets eval prompts start without a heading |
| `lychee.toml` | Link check settings: file types, hidden files, and the paths left out (`.git/`, eval recordings) |
| `.shellcheckrc` | shellcheck settings for every shell file |
| `.editorconfig` | Encoding, indentation and the shfmt dialect per path; leaves build fixtures and eval recordings as written |
| `.gitattributes` | LF line endings for every text file, which the scripts need on Windows |
| `.gitignore` | Keeps private notes, local overrides, tool caches and eval run results out of git |
| `README.md` | What CECH is and its status; no install steps until there is something to install |
| `CONTRIBUTING.md` | The full contributor rules this file routes to |
| `SECURITY.md` | How to report a vulnerability privately |
| `CODE_OF_CONDUCT.md` | Adapted Contributor Covenant under CC BY-SA 4.0; edit only its CECH-specific parts |
| `LICENSE` | MIT licence; `cech build` copies it into each skill folder ([ADR 18](docs/adr/0018-generated-files.md)) |
| `NOTICE` | Notices of third-party material outside skill folders, one entry per copied or adapted text; a skill keeps its own in its folder |

## How to work

mise is the task runner: use `mise run …` rather than the tools it pins, and run `mise tasks` before inventing a command.

- **Verification:** `mise run check` runs every gate, as CI does; `mise run <gate>` runs one, and `mise run format:fix` rewrites files into their checked format.
- **Trust:** after any change to `mise.toml`, run `mise trust`; with mise's `paranoid` setting the change revokes trust, and every mise tool then fails.
- **Per-commit checks:** check the commits out one by one in a separate `git worktree` and run `mise run check` there; under `git rebase --exec` the suites run inside a git process whose environment can point them at the real repository.
- **Go:** the Go gates run in `cli/` through `scripts/check-go`; use `mise run lint:go`, `format:check:go` or `test:go`, and `mise -C cli exec -- go test ./internal/app -update` to rewrite golden files and the fixtures' `out/` trees after an intended output change.
  After a change to `data/marketplace.toml` or a plugin, `mise run build:fix` rewrites the generated files; never edit them by hand.
- **Markdown:** one sentence per line, never wrapped ([ADR 7](docs/adr/0007-markdown-source-format.md)).
- **Commits:** follow [CONTRIBUTING.md](CONTRIBUTING.md#commits); `mise run commits` checks them.
  Sign off with `git commit -s`, credit yourself with a `Co-authored-by:` trailer, and fold review fixes in with `git commit -s --fixup=<commit>` and, after approval, `git rebase --autosquash origin/main`.
- **Issue tracker:** GitHub issues on `TrialAndTemper/cech`, for bugs and for proposals whose form you can fill in, labelled as [CONTRIBUTING.md](CONTRIBUTING.md#issues) describes; questions and ideas go to Discussions.

## Self-update and layer growth

Keep this file on five questions: where an agent is, what the layer owns, which boundaries hold, where a change goes, and how to do and verify it.
Update the routing and ownership tables in the same change that adds, moves or removes a path.
Put a recurring instruction in the layer that owns it, and point to `CONTRIBUTING.md`, a `docs/reference/` page or an ADR rather than repeating it.
Past 100 lines, split: give a directory with its own boundary, routing or work method its own `AGENTS.md`, move its answers there, and route to it from here.
