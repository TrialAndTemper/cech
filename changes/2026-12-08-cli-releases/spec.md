# CLI releases

A workflow that builds `cech` for Linux, macOS and Windows from the newest commit of `main`, makes a draft release with the archives, checksums and notes, and, once a maintainer has checked the draft and approved, publishes it, which tags `cli/vX.Y.Z`, so users install a release without Go ([issue 117](https://github.com/TrialAndTemper/cech/issues/117), [ADR 29](../../docs/adr/0029-releasing-the-cech-cli.md)).

[CLI releases](../../docs/reference/cli-releases.md) states each rule below in full; the criteria cite it and add how each is tested.
The tests named here are in `cli/internal/release/`.

## Acceptance criteria

### Starting a release

1. A release takes a version `X.Y.Z` or `X.Y.Z-rc.N` and a commit; IF the version has another form, such as `0.2`, `01.2.0`, `1.2.0-rc.0` or `1.2.0-beta.1`, THEN the **plan** job exits 1 and nothing is tagged.
   Test: `TestParseVersion` and `TestPlanRefuses`.
2. IF the version is not above every earlier CLI release in SemVer order, pre-releases included, or its tag already points to another commit, THEN **plan** exits 1 naming the tag in the way.
   Test: `TestVersionOrder` and `TestPlanRefuses`.
3. IF the commit is not on `main`, is not its newest commit, does not name a commit, or does not hold the newest earlier CLI release, or the version has no tag and the commit is not the one the run started on, THEN **plan** exits 1; a version whose tag already points to the commit skips the checks that the commit is `main`'s newest and the run's own, and checks only that it holds the newest release below the version.
   Test: `TestPlanRefuses`, `TestPlanMain`, `TestPlanRefusesAMainWithoutTheNewestRelease`, `TestPlanOrdersBySemVer`, `TestPlanFinishesAfterALaterRelease` and `TestPlanFinishingNeedsTheNewestReleaseBelow`; by hand, to be run: the plan step's check of the run's commit, with a stand-in `mise`.
4. IF the workflow is started on a ref other than `main`, or with a commit that is not a full hash, THEN **plan** fails before it checks anything out.
   Test: by hand, to be run: the step `require main and a commit hash` in `.github/workflows/release-cli.yml`, with good and bad refs and commits, and a run started on another ref in a probe.
5. WHEN the workflow runs for a tag that does not exist, THEN it makes no draft and tags nothing unless `check:os` passes on the commit on Linux, macOS and Windows and `mise run vuln` passes on it.
   Test: the job graph and the `if` of the **draft** job, read in review; `mise run lint:actions` checks the file; by hand, to be run: in a probe, check that the **draft** job starts only after every gate, the vulnerability check and the build have passed, and that **publish** waits for the approval.
6. IF the version's tag does not exist when **publish** runs, and **plan** saw it or the CLI release tags differ from those **plan** saw, THEN **publish** exits 1 and publishes nothing; a tag that names no version, such as `cli/x` or `cli/v1/x`, plays no part.
   Test: `TestPlan` for the tags **plan** lists; by hand, to be run: in a probe, a **publish** job run again from a run older than a later release.

### Building

7. WHEN a release is built, THEN each binary is built with cgo off, `-trimpath` and the version stamped in, and `cech version` prints that version; IF the binary for the building machine prints another version, THEN `build` exits 1.
   Test: `TestBuild` for the build settings, `TestExecRunEnv` for passing them to each command, `TestBuildRefuses` for the check; by hand: on 2026-12-08, `mise run release:cli -- build --version 0.1.0` in a clean checkout, then `cech version` from the Linux amd64 archive printed `cech 0.1.0`.
8. Each archive has the name, entries, modes, times and owners that the [Files](../../docs/reference/cli-releases.md#files) section of the reference page CLI releases lists, including the licences of the modules built for its system and the licence, patent grant and notices of the Go that builds it.
   Test: `TestBuild`, also for every entry's mode and time, `TestTarGz` and `TestZip`, with a licence that only the Windows build has and Go's files; by hand: on 2026-12-08, `tar -tvzf` and `unzip -Z` on the archives of that build showed them, with `mousetrap` only in the Windows ones, before Go's licence was added; to be run: the same listings of a probe's archives.
9. IF the release program has no notices for the Go that builds it, THEN `build` exits 1 and writes no archive.
   Test: `TestBuildRefuses` for a Go with no notices; `TestGoNoticesForThisGo` for the pinned Go's.
10. `lint:licenses` checks the licences of the modules built for every system a release builds for.
    Test: `TestLicenceCheckTargets` and the bats case `licenses checks every release target`.
11. `SHA256SUMS` lists each archive as `sha256sum --check` and `shasum -a 256 --check` read it.
    Test: `TestChecksums` and `TestBuild`; by hand: on 2026-12-08, both commands passed on that build's Linux archive, and failed once a byte was added.
12. IF the checkout has changes or untracked files, or the output folder is not empty, THEN `build` exits 1 and writes no archive.
    Test: `TestBuildRefuses`.
13. Two builds of one commit with the same Go give the same bytes; before the **draft** job adds the archives to the draft release, it checks them against the **build** job's `SHA256SUMS`.
    Test: `TestArchivesAreStable`; the jobs' steps, read in review; by hand: on 2026-12-08, two builds of one commit on Linux gave the same `SHA256SUMS`.

### Tagging and publishing

14. While the rulesets are on, only the release app, through the `release` environment, can create a `cli/` tag, and nobody can move or delete a release tag; a repository admin turns `release tags` off only to delete a tag with no published release; nobody else can publish a release whose tag does not exist, and once a release on a tag is published, nobody can publish another.
    Test: the workflow, read in review, for who gets the app's key; by hand, to be run: in a probe with the [host settings](../../docs/reference/cli-releases.md#host-settings), check that a maintainer's `git push origin <commit>:refs/tags/cli/v0.0.0-rc.1`, and the push of a name with a further slash such as `cli/v1.3.0/x`, are refused, that a draft published by hand before its tag exists is refused, that the app's token publishes a draft and so makes its tag, that a writer's draft moved onto that tag cannot be published, and that the rulesets' exports show the app as the only bypass and the update and deletion rules.
15. WHEN the checks pass for a tag that does not exist, THEN the **draft** job deletes every earlier draft of the version, logging and warning as [the release workflow](../../docs/reference/cli-releases.md#the-release-workflow) says, and makes a draft release `cech X.Y.Z` that holds exactly the files built and the notes; WHEN a maintainer approves the `release` environment, THEN **publish** checks the draft again and publishes it, not marked as the latest release, in the request that makes the tag, and a second step checks the published release and its tag; a run started while another runs waits for it.
    Test: by hand, to be run: in a probe, check that a run for a pre-release makes the draft before the tag, marked as a pre-release, and publishes it, which makes the tag, not marked as the latest release; in the stand-in checks, check that the **draft** job deletes an earlier run's draft and a writer's before the tag exists, logging each and warning of the writer's; read the workflow's `concurrency` block in review.
16. WHEN the workflow runs again with a version whose tag points to the commit, THEN it skips the gates, runs the vulnerability check and the build, and leaves a published release with the files built as it is, finishes a draft on the commit with those files, or else exits 1 and deletes nothing, as [the release workflow](../../docs/reference/cli-releases.md#the-release-workflow) says; a repository admin can then delete such a tag, and a new run releases the version again, on the tag's commit only.
    Test: `TestPlan` and `TestPlanFinishesAfterALaterRelease` for the plan; the job graph, in which **vuln** has no `if`, and the `if` of the **draft** job, read in review; by hand, to be run: the step `check the tagged release`, with a stand-in `gh`, with a published release with the files built, a draft on the commit with them, a writer's draft, and neither; in a probe, a run after a release, which must leave it as it is.
17. IF the published release or its tag is not the one built, or the draft changes, moves or is deleted while the run waits, or the tag gets another release, THEN the **draft** or **publish** job exits 1 and publishes nothing, or, once published, stops to report it; IF a request to the host fails, THEN the job exits 1 saying so, after the retries [the release workflow](../../docs/reference/cli-releases.md#the-release-workflow) lists; IF someone other than the person who started the run re-runs it, THEN **publish** exits 1 before it gets its token.
    Test: by hand, to be run: the draft job's two steps and the publish job's steps, with a stand-in `gh` in each state above; in a probe, a release published by hand on a tag, and a draft file replaced while the run waits for approval.

### Notes

18. The notes list the commits that change `cli/` from the last final release, for a final release, or from the last release of either kind, for a pre-release; breaking changes first, then features, fixes, performance changes and reverts; `No changes that users notice.` when there are none; ``The first release of `cech`.`` for the first release, and the first final release; and a link to [Install cech](../../docs/guides/install-cech.md) at the commit; `notes` takes a commit that `main` has since moved past.
    Test: `TestNotes` for the range, pattern, first release, the text for no changes and the link; `TestPlanFirstRelease` and `TestPlanOrdersBySemVer` for where the range starts; `TestNotesAfterMainMoved`; `TestNotesWithGitCliff` with git-cliff and `.github/cliff.toml`, for the order of every kind, a tag on a commit outside `cli/`, a breaking commit of a type left out, and a breaking change's description shown once, from its footer.

### Installing

19. [Install cech](../../docs/guides/install-cech.md) takes a user on Linux, macOS and Windows from picking a version to `cech version`, checking the archive against `SHA256SUMS` before it is unpacked, and optionally against the release's attestation with `gh release verify-asset`; and [Write a plugin's evals](../../docs/guides/plugin-evals.md) points to it, and offers `go install …@latest` for the time before the first release.
    Test: by hand: on 2026-12-08, the guide's Linux commands, with the archive and `SHA256SUMS` served from a local folder, installed `cech 0.1.0`; its PowerShell check, run with PowerShell 7.5 on Linux, printed `OK` for that build's Windows archive and threw once a byte was added.
    To be run: in a probe, a workflow that runs the guide's blocks as written on GitHub's runners for all six systems and architectures.
    The evals guide's change: its diff, read in review.

## Out of scope

- Package managers such as Homebrew and winget.
- Telling users about a newer release.
- Signed binaries and build provenance attestations.
- The catalogue's release workflow, which can reuse `.github/cliff.toml` per plugin folder.
- Revisiting the MIT licence's missing patent grant, which [ADR 3](../../docs/adr/0003-licence-and-contributions.md) item 1 asks for before the first CLI release; the release guide holds the first release until then.
- Removing the evals guide's `go install …@latest` fallback and changing the README's line that there is nothing to install, a change that follows the first release.
