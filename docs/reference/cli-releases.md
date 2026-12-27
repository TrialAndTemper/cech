# CLI releases

How a release of the `cech` CLI is made, and the files it publishes ([ADR 29](../adr/0029-releasing-the-cech-cli.md)).
[Install cech](../guides/install-cech.md) walks a user through downloading one, and [Release the CLI](../guides/release-the-cli.md) walks a maintainer through making one.

## Tags and versions

A CLI release is tagged `cli/vX.Y.Z`, or `cli/vX.Y.Z-rc.N` for a pre-release, on a commit of `main` ([ADR 14](../adr/0014-releases-and-versions.md) item 2).
`X`, `Y`, `Z` and `N` are decimal with no leading zeros, and `N` starts at 1.
Versions are ordered as SemVer orders them: `0.2.0-rc.1` is below `0.2.0-rc.2`, which is below `0.2.0`, which is below `0.10.0`.
Each version is above every earlier CLI release, pre-releases included, so an older line gets no patch release.
The catalogue's tags `vX.Y.Z` are a separate series and play no part, and neither does a `cli/` tag that names no version, such as `cli/x`.

The tag points at the commit itself, as a lightweight tag.
Go reads the module's version from it, so for major versions 0 and 1, `go install github.com/TrialAndTemper/cech/cli/cmd/cech@vX.Y.Z` also installs the release, for anyone with Go; from 2.0.0 on, Go needs a module path ending in `/v2`, which the module does not have.

## The release workflow

`.github/workflows/release-cli.yml` is the only way a `cli/` tag is created.
A maintainer starts it on `main` with the input `version`, `X.Y.Z` or `X.Y.Z-rc.N` without the `v`, and it releases the commit the run started on, which the merge queue tested.
Its jobs:

1. **build** first checks the version with `scripts/plan-release`, which stops the run if the version has another form, its tag exists, or it is not above every earlier CLI release.
   It then runs `mise run vuln` on the commit, where a vulnerability known then on any release target stops the run, builds every archive with `scripts/build-release` and writes the notes; its summary shows `SHA256SUMS` and the notes.
2. **publish** waits for a maintainer to approve the `release` environment, which takes runs on `main` only; it stops a re-run.
   It then gives each archive a build provenance attestation and, with a token of the release app that lasts an hour and can only write the repository's contents, publishes the release with the archives, `SHA256SUMS` and the notes.
   Publishing makes the tag on the commit in the same request; until then, the release is a draft for a few seconds.
   A last step downloads the published release and checks that it holds exactly the files built, that it is immutable, and that its tag points to the commit.
   **publish** checks nothing out and runs only its own steps.

Any failed check stops the run.
A newer run never cancels a running release, a run that waits for approval holds back newer ones, and a newer run replaces one that waits to start.

## The release

The release is titled `cech X.Y.Z`, and a version with `-rc.N` is marked as a pre-release.
It is published without being marked as the repository's latest release, so it never takes the latest mark from a catalogue release.
Once published, the host's [immutable releases](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases) keep its files and tag from changing, the host refuses a second published release on the tag, and the tag never takes another release, even after this one is deleted.

### Files

| File | Contents |
| --- | --- |
| `cech_X.Y.Z_linux_amd64.tar.gz`, `cech_X.Y.Z_linux_arm64.tar.gz` | Linux |
| `cech_X.Y.Z_darwin_amd64.tar.gz`, `cech_X.Y.Z_darwin_arm64.tar.gz` | macOS |
| `cech_X.Y.Z_windows_amd64.zip`, `cech_X.Y.Z_windows_arm64.zip` | Windows |
| `SHA256SUMS` | The SHA-256 checksum of each archive, one line each in name order, as `sha256sum --check` and `shasum -a 256 --check` read it |

Each archive holds, at its top level:

| Entry | Contents |
| --- | --- |
| `cech`, or `cech.exe` on Windows | The CLI, built from the commit with cgo off, `-trimpath`, and the version that `cech version` prints |
| `LICENSE` | CECH's licence |
| `NOTICE` | CECH's notices of third-party material |
| `licences/` | The licence and notice files of every module built into that binary, by module path, and in `go/` Go's `LICENSE` and `PATENTS` and a `NOTICE` for the third-party code in its standard library and runtime |

`cech` has mode 0755 and every other file 0644, and in a `.tar.gz` every entry has owner 0.
`licences/go/NOTICE` is `.github/go-notices/<version>.txt` for the Go that builds, such as `go1.27.5.txt`, and lists the code each target's binary holds that is not by The Go Authors, with its notice and a link to its source in that Go; `lint:licenses` fails when the file is missing, and [CONTRIBUTING.md](../../CONTRIBUTING.md#the-clis-go-gates) says when to update it.

The binaries run on the systems that the Go release pinned in `mise.toml` supports, as Go's [minimum requirements](https://go.dev/wiki/MinimumRequirements) list them; a Go upgrade can drop an old system.

Each archive's attestation is signed for `release-cli.yml` on `main`, and names the run and commit that built it.

### Notes

git-cliff writes the notes with the settings in `.github/cliff.toml`, from the commits that change `cli/`:

- for a final release, the commits since the last final release, or before the first final release, since the last pre-release;
- for a pre-release, the commits since the last release of either kind.

Breaking changes come first, then features, fixes, performance changes and reverts, each a commit's summary and short hash, and for a breaking change the text of its `BREAKING CHANGE:` footer; other kinds of commit are left out unless they break something.
A release with none says `No changes that users notice.` instead.
The first release says ``The first release of `cech`.`` in place of the list: before a first release no one relies on the CLI, so its history means nothing to a user ([ADR 24](../adr/0024-what-a-version-change-means.md) item 6).
The notes of every release end with a link to [Install cech](../guides/install-cech.md) at the released commit.

## Host settings

These are set on the host by a repository admin, except the release app, which an organisation owner sets; every organisation owner is also a repository admin:

| Setting | Value |
| --- | --- |
| Tag ruleset `release tags` | Blocks updating and deleting tags matching `refs/tags/v*` and `refs/tags/cli/v*`, with no bypass |
| Tag ruleset `cli release tags` | Restricts creating tags matching `refs/tags/cli/**/*`, with the release app as the only bypass; `refs/tags/cli/*` and `refs/tags/cli/**` would leave names with a further slash, such as `cli/v1.3.0/x`, open to anyone |
| Release app `cech-release-tags` | A GitHub App of the organisation, installable only on its account and installed only on this repository; repository permission *Contents: Read and write* and no other, no webhook; its client ID is the variable `CLI_RELEASE_APP_CLIENT_ID` and its private key the secret `CLI_RELEASE_APP_KEY` of the `release` environment; only organisation owners manage it, and repository admins reach its key through the environment; whoever holds a key of it can create `cli/` tags |
| Environment `release` | Required reviewers: the maintainers team, with *Allow administrators to bypass configured protection rules* off, and *Prevent self-review* off while the team has one maintainer; deployment branches: the branch `main` only, a rule of type *branch*, which no tag named `main` matches |
| Immutable releases | On |

No `cli/` tag may exist when the ruleset `cli release tags` goes on, since only the rulesets keep a release off a tag that the workflow did not make.
