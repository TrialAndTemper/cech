# CLI releases

A workflow that builds `cech` for Linux, macOS and Windows from the newest commit of `main`, makes a draft release with the archives, checksums and notes, and, once a maintainer has checked the draft and approved, publishes it, which tags `cli/vX.Y.Z`, so users install a release without Go ([issue 117](https://github.com/TrialAndTemper/cech/issues/117), [ADR 29](../../docs/adr/0029-releasing-the-cech-cli.md)).

The reference page CLI releases, written with the code, states each rule below in full; the criteria cite it and add how each is tested.
The tests named here are in `cli/internal/release/`.

## Acceptance criteria

### Starting a release

1. A release takes a version `X.Y.Z` or `X.Y.Z-rc.N` and a commit; IF the version has another form, such as `0.2`, `01.2.0`, `1.2.0-rc.0` or `1.2.0-beta.1`, THEN the **plan** job exits 1 and nothing is tagged.
   Test: `TestParseVersion` and `TestPlanRefuses`.
2. IF the version is not above every earlier CLI release in SemVer order, pre-releases included, or its tag already points to another commit, THEN **plan** exits 1 naming the tag in the way.
   Test: `TestVersionOrder` and `TestPlanRefuses`.
3. IF the commit is not on `main`, is not its newest commit, does not name a commit, or does not hold the newest earlier CLI release, or the version has no tag and the commit is not the one the run started on, THEN **plan** exits 1; a version whose tag already points to the commit skips the checks that the commit is `main`'s newest and the run's own, and checks only that it holds the newest release below the version.
   Test: `TestPlanRefuses`, `TestPlanMain`, `TestPlanRefusesAMainWithoutTheNewestRelease`, `TestPlanOrdersBySemVer` and `TestPlanFinishesAfterALaterRelease`; by hand: to be written
4. IF the workflow is started on a ref other than `main`, or with a commit that is not a full hash, THEN **plan** fails before it checks anything out.
   Test: to be written
5. WHEN the workflow runs for a tag that does not exist, THEN it makes no draft and tags nothing unless `check:os` passes on the commit on Linux, macOS and Windows and `mise run vuln` passes on it.
   Test: to be written
6. IF the version's tag does not exist when **publish** runs, and **plan** saw it or the CLI release tags differ from those **plan** saw, THEN **publish** exits 1 and publishes nothing; a tag that names no version, such as `cli/x` or `cli/v1/x`, plays no part.
   Test: `TestPlan` for the tags **plan** lists; by hand: to be written

### Building

7. WHEN a release is built, THEN each binary is built with cgo off, `-trimpath` and the version stamped in, and `cech version` prints that version; IF the binary for the building machine prints another version, THEN `build` exits 1.
   Test: `TestBuild` for the build settings, `TestBuildRefuses` for the check; by hand: on 2026-12-08, `mise run release:cli -- build --version 0.1.0` in a clean checkout, then `cech version` from the Linux amd64 archive printed `cech 0.1.0`.
8. Each archive has the name, entries, modes, times and owners that the Files section of the reference page CLI releases lists, including the licences of the modules built for its system and the licence, patent grant and notices of the Go that builds it.
   Test: `TestBuild`, `TestTarGz` and `TestZip`; by hand: to be written
9. IF the release program has no notices for the Go that builds it, THEN `build` exits 1 and writes no archive.
   Test: `TestBuildRefuses`; `TestGoNoticesForThisGo` checks that the pinned Go has them.
10. `lint:licenses` checks the licences of the modules built for every system a release builds for.
    Test: `TestLicenceCheckTargets` and the bats case `licenses checks every release target`.
11. `SHA256SUMS` lists each archive as `sha256sum --check` and `shasum -a 256 --check` read it.
    Test: `TestChecksums` and `TestBuild`; by hand: on 2026-12-08, both commands passed on that build's Linux archive, and failed once a byte was added.
12. IF the checkout has changes or untracked files, or the output folder is not empty, THEN `build` exits 1 and writes no archive.
    Test: `TestBuildRefuses`.
13. Two builds of one commit with the same Go give the same bytes; before the **draft** job adds the archives to the draft release, it checks them against the **build** job's `SHA256SUMS`.
    Test: `TestArchivesAreStable`; by hand: to be written

### Tagging and publishing

14. While the rulesets are on, only the release app, through the `release` environment, can create a `cli/` tag, and nobody can move or delete a release tag; a repository admin turns `release tags` off only to delete a tag with no published release; nobody else can publish a release whose tag does not exist, and once a release on a tag is published, nobody can publish another.
    Test: to be written
15. WHEN the checks pass for a tag that does not exist, THEN the **draft** job deletes every earlier draft of the version, logging and warning as the section on the release workflow of the reference page CLI releases says, and makes a draft release `cech X.Y.Z` that holds exactly the files built and the notes; WHEN a maintainer approves the `release` environment, THEN **publish** checks the draft again and publishes it, not marked as the latest release, in the request that makes the tag, and a second step checks the published release and its tag; a run started while another runs waits for it.
    Test: to be written
16. WHEN the workflow runs again with a version whose tag points to the commit, THEN it skips the gates, runs the vulnerability check and the build, and leaves a published release with the files built as it is, finishes a draft on the commit with those files, or else exits 1 and deletes nothing, as the section on the release workflow of the reference page CLI releases says; a repository admin can then delete such a tag, and a new run releases the version again, on the tag's commit only.
    Test: to be written
17. IF the published release or its tag is not the one built, or the draft changes, moves or is deleted while the run waits, or the tag gets another release, THEN the **draft** or **publish** job exits 1 and publishes nothing, or, once published, stops to report it; IF a request to the host fails, THEN the job exits 1 saying so, after the retries the section on the release workflow of the reference page CLI releases lists; IF someone other than the person who started the run re-runs it, THEN **publish** exits 1 before it gets its token.
    Test: to be written

### Notes

18. The notes list the commits that change `cli/` from the last final release, for a final release, or from the last release of either kind, for a pre-release; breaking changes first, then features, fixes, performance changes and reverts; `No changes that users notice.` when there are none; ``The first release of `cech`.`` for the first release, and the first final release; and a link to the guide Install cech at the commit; `notes` takes a commit that `main` has since moved past.
    Test: `TestNotes` for the range, pattern, first release, the text for no changes and the link; `TestPlanFirstRelease` and `TestPlanOrdersBySemVer` for where the range starts; `TestNotesAfterMainMoved`; `TestNotesWithGitCliff` with git-cliff and `.github/cliff.toml`, for the order of every kind and a tag on a commit outside `cli/`.

### Installing

19. The guide Install cech takes a user on Linux, macOS and Windows from picking a version to `cech version`, checking the archive against `SHA256SUMS` before it is unpacked, and optionally against the release's attestation with `gh release verify-asset`; and [Write a plugin's evals](../../docs/guides/plugin-evals.md) points to it, and offers `go install …@latest` for the time before the first release.
    Test: to be written

## Out of scope

- Package managers such as Homebrew and winget.
- Telling users about a newer release.
- Signed binaries and build provenance attestations.
- The catalogue's release workflow, which can reuse `.github/cliff.toml` per plugin folder.
- Revisiting the MIT licence's missing patent grant, which [ADR 3](../../docs/adr/0003-licence-and-contributions.md) item 1 asks for before the first CLI release; the release guide holds the first release until then.
- Removing the evals guide's `go install …@latest` fallback and changing the README's line that there is nothing to install, a change that follows the first release.
