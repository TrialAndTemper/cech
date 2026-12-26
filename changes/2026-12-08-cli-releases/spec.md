# CLI releases

A workflow that builds `cech` for Linux, macOS and Windows from the newest commit of `main` and, once a maintainer approves, publishes a release with the archives, checksums and notes, which tags `cli/vX.Y.Z`, so users install a release without Go ([issue 117](https://github.com/TrialAndTemper/cech/issues/117), [ADR 29](../../docs/adr/0029-releasing-the-cech-cli.md)).

The reference page [CLI releases](../../docs/reference/cli-releases.md), written with the code, states the release's rules in full; the criteria add how each is tested.

## Acceptance criteria

### Starting a release

1. A release takes a version `X.Y.Z` or `X.Y.Z-rc.N` above every earlier CLI release in SemVer order, pre-releases included; IF the version has another form, such as `0.2`, `01.2.0`, `1.2.0-rc.0` or `1.2.0-beta.1`, or its tag exists, or it is not above every earlier release, THEN the **plan** job exits 1 naming the reason, and nothing is tagged.
   Test: by hand on 2026-12-24: the plan step's script, run against a bare repository whose tags were `cli/v0.1.0-rc.1`, `cli/v0.1.0`, `cli/v0.2.0-rc.2`, `cli/vx` and `cli/v0.10.0-beta.1`, refused the four forms above, `0.1.0` as existing, and `0.0.9` and `0.2.0-rc.1` as not above `cli/v0.2.0-rc.2`, and accepted `0.2.0-rc.10`, `0.2.0` and `0.10.0`
2. The release is of the commit the run started on; IF the run was started on a ref other than `main`, or is a re-run, THEN **publish** publishes nothing.
   Test: to be written
3. Nothing is tagged or published unless `mise run vuln` passes on the commit for every release target, the **build** job's summary shows `SHA256SUMS` and the notes, and a maintainer approves the `release` environment.
   Test: `test/go.bats` "vuln checks every release target"; for the release, to be written

### Building

4. Each binary is built with cgo off, `-trimpath` and the version stamped in; IF the binary for the machine that builds prints another version with `cech version`, THEN **build** fails.
   Test: `test/build-release.bats` "an archive holds cech, its licences and Go's, with fixed modes and owner 0", for cgo and `-trimpath`, and "build-release fails when the built cech does not print the version"
5. Each archive has the name, entries, modes and owners that the Files section of the reference page CLI releases lists, including the licences of the modules built for its system and the licence, patent grant and notices of the Go that builds it.
   Test: `test/build-release.bats` "an archive holds cech, its licences and Go's, with fixed modes and owner 0" and "a Windows archive holds the licence of a module built only for Windows"
6. IF there are no notices for the pinned Go, THEN `lint:licenses` exits 1 naming the file.
   Test: `test/go.bats` "licenses finds the Go notices file missing"
7. `lint:licenses` checks the licences of the modules built for every system a release builds for.
   Test: `test/go.bats` "licenses checks every release target"
8. `SHA256SUMS` lists each archive as `sha256sum --check` and `shasum -a 256 --check` read it.
   Test: `test/build-release.bats` "build-release builds every release target and lists each in SHA256SUMS"; by hand on 2026-12-24, `sha256sum --check` and `shasum -a 256 --check` both passed all six archives of a run

### Publishing

9. WHEN a maintainer approves the `release` environment, THEN the **publish** job attests each archive and publishes `cech X.Y.Z`, marked as a pre-release when the version has `-rc.N` and not marked as the latest release, with exactly the files built and the notes, which makes the tag on the commit; it checks nothing out and runs only the workflow's own steps, a newer run never cancels a running release, and a newer run replaces one that waits to start.
   Test: to be written
10. While the rulesets are on, only the release app can create a `cli/` tag, nobody can move or delete a release tag, and once a release on a tag is published, nobody can publish another.
    Test: to be written
11. IF the release at the tag cannot be downloaded or read, or its tag cannot be read, or it is not immutable, or its files or its tag's commit are not the ones built, THEN **publish** exits 1 saying so.
    Test: by hand on 2026-12-24: the last step's script, run with a stub `gh`, passed a release that matched, and exited 1 with its message for a failed download, a changed file, an extra file, a failed tag read, a release that is not immutable, a tag on another commit, and a changed file in a release that is not immutable, which it reports as not built by the run

### Notes

12. The notes list the commits that change `cli/`: for a final release, since the last final release, or before the first final release, since the last pre-release; for a pre-release, since the last release of either kind; breaking changes first, then features, fixes, performance changes and reverts; `No changes that users notice.` when there are none; ``The first release of `cech`.`` for the first release; and a link to the guide Install cech at the commit.
    Test: by hand on 2026-12-24: the notes step, run on a clone with tags `cli/v0.1.0` and `cli/v0.2.0-rc.1` and added `feat(cli)!`, `chore(cli)` with a `BREAKING CHANGE:` footer, and `feat` commits outside `cli/`, wrote the expected notes for a final release over a pre-release, a pre-release, an empty range, and a first release; plan gave `previous` for a first final release after a pre-release, and none with no tags

### Installing

13. The guide Install cech takes a user on Linux, macOS and Windows from picking a version to `cech version`, checking the archive against `SHA256SUMS` before it is unpacked, and optionally against its attestation with `gh attestation verify`; and [Write a plugin's evals](../../docs/guides/plugin-evals.md) points to it, and offers `go install …@latest` for the time before the first release.
    Test: to be written

## Out of scope

- Package managers such as Homebrew and winget.
- Telling users about a newer release.
- Signed binaries.
- The catalogue's release workflow, which can reuse `.github/cliff.toml` per plugin folder.
- Revisiting the MIT licence's missing patent grant, which [ADR 3](../../docs/adr/0003-licence-and-contributions.md) item 1 asks for before the first CLI release; the release guide holds the first release until then.
- Removing the evals guide's `go install …@latest` fallback, and changing the README's line that there is nothing to install and `SECURITY.md`'s line that there is no release yet, a change that follows the first release.
