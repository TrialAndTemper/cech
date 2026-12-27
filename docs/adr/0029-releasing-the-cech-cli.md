# 29. Releasing the cech CLI

- Status: accepted
- Date: 2026-12-09
- Deciders: Michał Bożek

## Context

Users run `cech` without Go or mise ([ADR 15](0015-the-cech-cli.md) item 7), so a CLI release ships binaries for their systems.
The CLI has its own versions on `cli/` tags, which the host keeps from moving or being deleted ([ADR 14](0014-releases-and-versions.md) item 2), but any token that may write the repository can create one.
Modules built into the CLI ask that their licence notices travel with every copy ([ADR 3](0003-licence-and-contributions.md) item 4).
Any writer can also create, change or publish a release on an existing tag.
Checksums published beside the archives show they are intact, not who built them.
The merge queue runs CI on the commit that becomes `main`'s head, and `main` takes no force push.

Checked on 2026-12-08: the free GoReleaser 2.20.5 refuses a `cli/v0.1.0` tag, and git-cliff 2.14.2 lists the commits of a range that change a path.
Checked on 2026-12-08: the organisation turns deploy keys off.
Checked on 2026-12-11 and 2026-12-13: the host publishes a draft whose tag does not exist only for an actor that may create the tag, makes the tag in the same request, and refuses a second published release on a tag.
Read on 2026-12-24 in the host's documentation: an immutable release's tag never takes another release.
Read on 2026-12-24 in the source of GitHub CLI 2.86.0: `gh release create` with files makes the release as a draft, uploads the files, then publishes it.

## Decision

1. **Who tags.**
   Extending [ADR 14](0014-releases-and-versions.md) item 2 to `cli/` tags, only a workflow creates them, after a maintainer approves the run.
   It uses a short-lived token of a GitHub App, the only actor a tag ruleset lets create them.
2. **What is released.**
   A release takes the newest commit of `main` when a maintainer starts the run, at a version above every earlier CLI release.
   Known vulnerabilities block it, an exception to [ADR 16](0016-building-the-cech-cli.md) item 3: a vulnerable merge is fixed by the next one, but users keep a release they installed.
3. **What it ships.**
   A release holds an archive for each of Linux, macOS and Windows on amd64 and arm64, and their SHA-256 checksums.
   Each archive holds `cech`, its version stamped in, and the licences of everything built into it, Go's included.
   Each archive has a build provenance attestation, signed for the release workflow.
4. **How it is published.**
   The approved job, which runs only the workflow's own steps, makes the release as a draft with the files built and publishes it at once, which makes the tag.
   Immutable releases then lock its files and tag, and a last check compares them with what was built.
5. **How it is built.**
   Shell steps on the host's Linux runner build the archives with the pinned tools, and pack and publish them with the runner's tar, zip and GitHub CLI, an exception to [ADR 5](0005-gates-and-tool-pins.md) item 8.
   git-cliff writes the notes from the commits that change `cli/`.

## Consequences

- A release needs a maintainer's approval.
- Owners manage the app; admins, the rulesets and the environment that holds its key.
- A vulnerability report can hold a release back until an upgrade.
- A writer who changes the draft is caught only after publishing, and its tag is lost.

## Options considered

- **`go install` to install:** users would need Go.
- **Tag protection rules:** replaced by tag rulesets in 2024.
- **Tags made with the workflow's own token:** any workflow that may write the repository could make them.
- **A personal access token or a bot account:** long-lived, and every push of that account could make tags.
- **Releasing on a tag push:** the tag would exist before checks and approval.
- **Pushing the tag, then publishing:** two requests, and a bare tag if the second fails.
- **A draft made before the approval:** a writer could change it during the whole wait.
- **A release pull request, as release-please makes:** merging it approves the code, not the files built.
- **A deploy key:** turning deploy keys on lets any admin add one, and a ruleset exempts every deploy key at once.
- **GoReleaser:** the free edition refuses `cli/` tags.
- **JReleaser:** too large for the archive step.
- **A Go program for the archives:** only the runner builds releases.
- **Building the archives twice:** on one runner it proves little.
- **Running the gates again:** the merge queue ran them on the commit.
- **Bare binaries:** copies would lose the licence notices.
- **cocogitto for the notes:** cocogitto writes its notes in a release commit, and a gate already checks messages.
- **The host's generated notes:** no filter by path.
- **Signed binaries:** they need Apple and Windows certificates.
