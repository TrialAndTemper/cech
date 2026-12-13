# 29. Releasing the cech CLI

- Status: accepted
- Date: 2026-12-09
- Deciders: Michał Bożek

## Context

Users run `cech` without Go or mise ([ADR 15](0015-the-cech-cli.md) item 7), so a CLI release ships binaries for their systems.
The CLI has its own versions on `cli/` tags, which the host keeps from moving or being deleted ([ADR 14](0014-releases-and-versions.md) item 2), but any token that may write the repository can create one.
Modules built into the CLI ask that their licence notices travel with every copy ([ADR 3](0003-licence-and-contributions.md) item 4).
Any writer can also create, change or publish a release on an existing tag.
A release from a commit lacking an earlier release would drop what that one shipped, despite a higher version.
The merge queue puts every commit of a pull request on `main`, but CI and review check only the last one.

Checked on 2026-12-08: the free GoReleaser 2.20.5 refuses a `cli/v0.1.0` tag, and git-cliff 2.14.2 lists the commits of a range that change a path.
Checked on 2026-12-08: the organisation turns deploy keys off.
Checked on 2026-12-11 and 2026-12-13: the host publishes a draft whose tag does not exist only for an actor that may create the tag, makes the tag in the same request, and refuses a second published release on a tag.

## Decision

1. **Who tags.**
   Extending [ADR 14](0014-releases-and-versions.md) item 2 to `cli/` tags, only a workflow creates them, after a maintainer approves the run.
   It uses a short-lived token of a GitHub App, the only actor a tag ruleset lets create them.
   Narrowing ADR 14 item 2, a repository admin may delete a `cli/` tag whose release was never published, since until then any writer can publish a release on it; its version is released again only on the same commit, which the Go module proxy may have recorded.
2. **What is released.**
   A release takes the newest commit of `main`, which must hold the commit of the newest earlier CLI release and pass CI's gates, at a version above every earlier one.
   Known vulnerabilities block it, an exception to [ADR 16](0016-building-the-cech-cli.md) item 3: a vulnerable merge is fixed by the next one, but users keep a release they installed.
3. **What it ships.**
   A release holds an archive for each of Linux, macOS and Windows on amd64 and arm64, and their SHA-256 checksums.
   Each archive holds `cech`, its version stamped in, and the licences of everything built into it.
   The release is made as a draft before its tag exists, and publishing it, only while the host holds exactly the files built, makes the tag.
4. **How it is built.**
   A standard-library Go program in the module builds the archives, and git-cliff writes the notes from the commits that change `cli/`.

## Consequences

- A release needs a maintainer's approval.
- Organisation owners keep the app and its key, and repository admins keep the rulesets.
- A Go bump can change the archives' bytes.
- A vulnerability report can hold a release back until an upgrade.
- `SHA256SUMS` shows an archive is intact; the host's signed release attestation ties it to its release and commit.

## Options considered

- **`go install` to install:** users would need Go.
- **Tag protection rules:** replaced by tag rulesets in 2024.
- **Tags made with the workflow's own token:** any workflow with write access could make them.
- **A personal access token or a bot account:** long-lived, and every push of that account could make tags.
- **Releasing on a tag push:** the tag would exist before checks and approval.
- **Pushing the tag, then publishing:** in the seconds between, a writer's script could publish its own release on it.
- **A release pull request, as release-please makes:** merging it approves the code, not the files built.
- **Skipping the version of a failed tag:** a writer could still publish a release on it.
- **A deploy key:** turning deploy keys on lets any admin add one, and a ruleset exempts every deploy key at once.
- **GoReleaser:** the free edition refuses `cli/` tags.
- **JReleaser:** too large for the archive step.
- **tar and zip in a shell script:** GNU and BSD tar differ, and Git Bash has no zip.
- **Bare binaries:** copies would lose the licence notices.
- **Building the archives twice:** their code sets every entry and is tested on all three systems, a second runner of the same host proves little, and the drafting job would run the commit's code with a write token.
- **cocogitto for the notes:** cocogitto writes its notes in a release commit, and a gate already checks messages.
- **The host's generated notes:** no filter by path.
- **Signed binaries or build provenance:** not now; signing needs Apple and Windows certificates.
