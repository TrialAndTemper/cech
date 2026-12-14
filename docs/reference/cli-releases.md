# CLI releases

How a release of the `cech` CLI is made, and the files it publishes ([ADR 26](../adr/0026-releasing-the-cech-cli.md)).
[Install cech](../guides/install-cech.md) walks a user through downloading one, and [Release the CLI](../guides/release-the-cli.md) walks a maintainer through making one.

## Tags and versions

A CLI release is tagged `cli/vX.Y.Z`, or `cli/vX.Y.Z-rc.N` for a pre-release, on a commit of `main` ([ADR 14](../adr/0014-releases-and-versions.md) item 2).
`X`, `Y`, `Z` and `N` are decimal with no leading zeros, and `N` starts at 1.
Versions are ordered as SemVer orders them: `0.2.0-rc.1` is below `0.2.0-rc.2`, which is below `0.2.0`, which is below `0.10.0`.

Each version is above every earlier CLI release, pre-releases included, so an older line gets no patch release.
Its commit holds the commit of the newest earlier CLI release, so a release never leaves out what an earlier one shipped.
The catalogue's tags `vX.Y.Z` are a separate series and play no part.

The tag points at the commit itself, as a lightweight tag.
Go reads the module's version from it, so for major versions 0 and 1, `go install github.com/TrialAndTemper/cech/cli/cmd/cech@vX.Y.Z` also installs the release, for anyone with Go; from 2.0.0 on, Go needs a module path ending in `/v2`, which the module does not have.

## The release workflow

`.github/workflows/release-cli.yml` is the only way a `cli/` tag is created.
A maintainer starts it on `main` with two inputs; started on another branch or tag, it fails at once.

| Input | Value |
| --- | --- |
| `version` | `X.Y.Z` or `X.Y.Z-rc.N`, without the `v` |
| `commit` | The newest commit of `main`, or for a version whose tag exists the tag's commit, by its full hash, as `git rev-parse` prints it |

Its jobs:

1. **plan** stops the run if:
   - the version has another form, is not above every earlier CLI release, or names a release whose tag points to another commit;
   - the commit is not on `main`, is not its newest commit when **plan** runs, or does not hold the newest earlier CLI release;
   - the version has no tag and the commit is not the one the run started on, since a new release runs that commit's own workflow.

   If the version's tag already points to the commit, **plan** skips the checks that the commit is `main`'s newest and the run's own, and ignores releases above the version, so a run can finish that version after `main` moves on.
   Its summary on the run's page shows the version, tag and commit it checked, who started the run, and the commit whose workflow the run follows.
2. After **plan**, three jobs run side by side:
   - **gates** runs `check:os` on the commit on Linux, macOS and Windows, as CI does, without the commits gate; its licence check covers the modules built for those three runners, Linux and Windows on amd64 and macOS on arm64;
   - **vuln** runs `mise run vuln` on the commit, for the Linux build, and a known vulnerability fails it;
   - **build** builds every archive on Linux and writes the notes; its summary shows `SHA256SUMS` and the notes.
3. **rebuild** builds the archives again on Windows, which must give a byte-identical `SHA256SUMS`.
4. **draft** builds the archives a third time and checks them against the same `SHA256SUMS`.
   Before the tag exists, it deletes every draft of the version, whoever made it, and makes the release as a draft with the files and notes; if the tag was made since **plan** ran, as by a newer run of the same version, the run is stale and stops.
   It then checks that the draft holds exactly the files built, by the SHA-256 digest the host keeps for each, and that no file has a label.
5. **publish** waits for a maintainer to approve the `release` environment, then, with a token of the release app that lasts an hour and can only write the repository's contents, in one step:
   - goes straight to the check below if the release is this run's, already published, as when the job runs again;
   - stops if the release is no longer this run's draft on the tag and commit, since a writer can change, move or delete it while the run waits;
   - stops if the tag was made on another commit, as by a newer run of the same version, so the run is stale;
   - stops if **plan** saw the version's tag and it is gone, as after an admin deleted it;
   - unless the version's tag is already on the commit, stops if the host's CLI release tags differ from those **plan** saw, as when a job of an old run is re-run; only tags that name a version count, so a tag such as `cli/v1/x` plays no part;
   - stops if the tag has another release;
   - stops if the draft's files changed, checked last, so nothing is published;
   - publishes the draft, which makes the tag on the commit in the same request, and sets its title, notes and pre-release flag again; after a failed request it reads the release, and sends the request again, up to three times in all, unless the release is now published.

   A second step, which runs whenever publishing may have happened, even if the run is cancelled, then checks that the published release holds the files built and that its tag points to the commit.
   **publish** builds nothing and runs no program of the commit, only its own steps, which come from the run's copy of the workflow: for a new release the commit's, and otherwise that of `main`'s newest commit.
   It stops at once if someone other than the person who started the run re-runs it, since the run's title and summary name who started it.

Any failed check stops the run.
**plan** runs the release program of `main`'s newest commit; **build**, **rebuild** and **draft** run the commit's release program and `.github/cliff.toml`.
Anyone who may write the repository can re-run a run's jobs for 30 days after the run starts.
Runs wait for each other: a run started while another runs waits for it, and a third cancels the second while it waits.

Only publishing makes a version's tag.
A run for a version whose tag points to the commit skips **gates**, which passed before the tag could exist; **vuln** still runs, since finishing a draft can come long after the first run, and the builds still run and must match.
**draft** then leaves a release already published with the files built unchanged.
If the tag has a draft on the commit with those files, as when a publishing request made the tag and failed, **draft** deletes the other drafts, which no run made, and **publish** finishes that one once approved.
If the tag has neither a published release with the files built nor such a draft, **draft** deletes nothing, lists the drafts on the tag and stops.
Before deleting any draft, **draft** logs who made it, when, and who uploaded each file.
It warns of each other draft it deletes on a tag that exists, and, before the tag exists, of a draft that anyone but `github-actions[bot]` made or uploaded a file to; a draft that another workflow's token made draws no warning, since every workflow's token acts as `github-actions[bot]`.
Once **draft** stops this way, a repository admin may delete the tag, unless a release on it was published once; the version can be released again only on the tag's commit, since the Go module proxy may have recorded the version there ([ADR 26](../adr/0026-releasing-the-cech-cli.md) item 1).

A writer, anyone who may write the repository, can make a release on a tag that exists.
Before publishing, no one else can publish a release of the version, since publishing would create the tag, which only the release app may do; after it, the host refuses a second published release on the tag.
The one gap is a publishing request that made the tag and failed: until the release is published or the tag is deleted, a writer can publish a release on the tag.
A writer can edit the notes, title or pre-release flag of any release, draft or published, so publishing sets them again; immutable releases fix only the files and the tag.
A published release with other files fails the run.
A writer can delete a published release; its tag stays, the host refuses any new release with that tag name, even from the release app, and the version is lost.

### The Plan block

The **plan** job's summary names who started the run and the commit whose workflow it runs, then shows one `name=value` line for each of these:

| Line | Meaning |
| --- | --- |
| `version` | The version to release |
| `tag` | Its tag, `cli/vX.Y.Z` |
| `commit` | The full hash of the commit checked |
| `previous` | The release tag the notes start from, empty for the first release |
| `exists` | `true` if the version's tag already exists |
| `prerelease` | `true` for a version ending in `-rc.N` |
| `tags` | The other CLI release tags, joined by commas |

## The release

The release is titled `cech X.Y.Z`, and a version with `-rc.N` is marked as a pre-release.
It is published without being marked as the repository's latest release, so it never takes the latest mark from a catalogue release; while no release is marked, the host shows the newest published one as latest.
Once published, the host's immutable releases keep its files and tag from changing.

### Files

| File | Contents |
| --- | --- |
| `cech_X.Y.Z_linux_amd64.tar.gz`, `cech_X.Y.Z_linux_arm64.tar.gz` | Linux |
| `cech_X.Y.Z_darwin_amd64.tar.gz`, `cech_X.Y.Z_darwin_arm64.tar.gz` | macOS |
| `cech_X.Y.Z_windows_amd64.zip`, `cech_X.Y.Z_windows_arm64.zip` | Windows |
| `SHA256SUMS` | The SHA-256 checksum of each archive |

Each archive holds, at its top level:

| Entry | Mode | Contents |
| --- | --- | --- |
| `cech`, or `cech.exe` on Windows | 0755 | The CLI, built from the commit with cgo off, `-trimpath`, and the version that `cech version` prints |
| `LICENSE` | 0644 | CECH's licence |
| `NOTICE` | 0644 | CECH's notices of third-party material |
| `licences/` | 0755 | The licence and notice files of every module built into that binary, by module path, and in `go/` Go's `LICENSE` and `PATENTS` and a `NOTICE` for the third-party code in its standard library and runtime |

`go/NOTICE` is `cli/internal/release/go-notices/<version>.txt` for the Go that builds, such as `go1.27.5.txt`, and lists the code each target's binary holds that is not by The Go Authors, with its notice and a link to its source in that Go.
`build` exits 1 when the file is missing, and `go test` fails on the Go that `mise.toml` pins when its file is missing or links to another Go's sources, so a Go upgrade fails CI until its notices are added.

The binaries run on the systems that the Go release pinned in `mise.toml` supports, as Go's [minimum requirements](https://go.dev/wiki/MinimumRequirements) list them; a Go upgrade can drop an old system.

The entries are in name order, each with the commit's time, owner 0 and no owner name, and archives of one commit built with the same Go have the same bytes on every system.
A Go upgrade can change them.

`SHA256SUMS` has one line per archive, in name order: the checksum in lower-case hex, two spaces, and the file name, as `sha256sum --check` and `shasum -a 256 --check` read it.

### Notes

git-cliff writes the notes with the settings in `.github/cliff.toml`, from the commits that change `cli/`:

- for a final release, the commits since the last final release;
- for a pre-release, the commits since the last release of either kind.

The range counts CLI release tags, not releases, so a tag whose release was deleted still starts it.

Breaking changes come first, then features, fixes, performance changes and reverts, each a commit's summary and short hash, and for a breaking change its description; other kinds of commit are left out unless they break something.
A release with none says `No changes that users notice.` instead.
The first release, and the first final release, say ``The first release of `cech`.`` in place of the list: before a first release no one relies on the CLI, so its history means nothing to a user ([ADR 24](../adr/0024-what-a-version-change-means.md) item 6).
The notes of every release end with a link to [Install cech](../guides/install-cech.md) at the released commit.

## Build a release locally

`mise run release:cli` runs the same program as the workflow, in `cli/internal/release`:

```sh
mise run release:cli -- build --version 0.1.0
```

It writes the archives and `SHA256SUMS` to `dist/` at the repository root, or to the folder that `--out` names, which must be empty or missing.
It builds only a clean checkout: with changes or untracked files, it exits 1.
It runs the binary for the machine it builds on, and exits 1 unless `cech version` prints the version.
With `--expect FILE`, it exits 1 unless its `SHA256SUMS` has the same bytes as that file, and names the lines that differ.
A relative `--out` or `--expect` is read from the repository root.
On a machine that is none of the six targets, `build` exits 1, since it cannot run the binary.
`plan` prints what the workflow's **plan** job checks, and `notes` prints the release notes; both take `--version` and `--commit`.
`plan` prints the lines of [the Plan block](#the-plan-block).
`--main` names what the commit must be on, and for `plan` what it must be the newest commit of.
It defaults to `refs/remotes/origin/main`, the full name the workflow uses, so that no tag named `origin/main` stands in for it.
`notes` adds the link to the install guide only with `--repo`, the repository's web address.
`notes` does not need the commit to be the newest of the main branch, which may have moved on since **plan** ran.
Each exits 0 on success, 1 when it refuses or fails, and 2 on a usage error; through `mise run release:cli`, which uses `go run`, every failure exits 1.

## Host settings

These are set on the host by a repository admin, except the release app, which an organisation owner sets; every organisation owner is also a repository admin, and a change to these settings is checked by hand:

| Setting | Value |
| --- | --- |
| Tag ruleset `release tags` | Blocks updating and deleting tags matching `refs/tags/v*`, `refs/tags/cli/v*` and `refs/tags/*--v*`, with no bypass; a repository admin turns it off only to delete a tag that has no published release, as [Delete an unpublished tag](../guides/release-the-cli.md#delete-an-unpublished-tag) says |
| Tag ruleset `cli release tags` | Restricts creating tags matching `refs/tags/cli/**/*`, with the release app as the only bypass; `refs/tags/cli/*` and `refs/tags/cli/**` leave names with a further slash, such as `cli/v1.3.0/x`, open to anyone |
| Release app `cech-release-tags` | A GitHub App of the organisation, installable only on its account and installed only on this repository; repository permission *Contents: Read and write* and no other, no webhook; its client ID is the variable `CLI_RELEASE_APP_CLIENT_ID` and its private key the secret `CLI_RELEASE_APP_KEY` of the `release` environment; only organisation owners manage it, since whoever holds a key of it can create `cli/` tags |
| Environment `release` | Required reviewers: the maintainers team, with *Allow administrators to bypass configured protection rules* off, and *Prevent self-review* off while the team has one maintainer; deployment branches: the branch `main` only, a rule of type *branch*, which no tag named `main` matches |
| Immutable releases | On |

No `cli/` tag may exist when the ruleset `cli release tags` goes on, since only the rulesets keep a release off a tag that the workflow did not make.
