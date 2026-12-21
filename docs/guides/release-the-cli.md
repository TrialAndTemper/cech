# Release the CLI

**Problem:** you are a maintainer, and users need a new version of `cech` that they can download and check.

**Solution:** start the release workflow on `main` with the version and the newest commit of `main`, and approve it; [CLI releases](../reference/cli-releases.md#the-release-workflow) lists what each of its jobs checks.
Nobody pushes a `cli/` tag by hand: the host lets only the workflow's release app create one.

## What to prepare

You need a clone of the repository with `mise install` run, and `gh` signed in as a maintainer.
Make no CLI release until [ADR 3](../adr/0003-licence-and-contributions.md) item 1 records that the missing patent grant of the MIT licence was revisited, as it asks before the first one.

### The host settings, once

A repository admin sets these up before the first release, and an organisation owner does steps 2 and 3, which manage the app; [CLI releases](../reference/cli-releases.md#host-settings) lists each setting.

1. In the repository's *Settings*, under *Environments*, make the environment `release`, with the maintainers team as required reviewers; a run started before this step makes the environment with no reviewers, so if it exists, set it up the same way.
   Under *Deployment branches and tags*, choose *Selected branches and tags* and add a rule of type *branch* for `main`.
   Turn off *Allow administrators to bypass configured protection rules*, and leave *Prevent self-review* off while the team has one maintainer.
2. Make the release app: in the organisation's settings, open *Developer settings*, then *GitHub Apps*, and choose *New GitHub App*.
   Name it `cech-release-tags`, give the repository's URL as its homepage, clear *Webhook: Active*, grant only the repository permission *Contents: Read and write*, and choose *Only on this account*.
   Leave its management to organisation owners: whoever can make a key for it can create `cli/` tags.
3. On the app's page, note its client ID, generate a private key, and install the app on this repository alone.
   Keep the key file the browser saved outside any clone, store both in the `release` environment, and delete the file once both are stored:

   ```sh
   KEY=~/Downloads/cech-release-tags.2026-12-12.private-key.pem
   gh variable set CLI_RELEASE_APP_CLIENT_ID --repo TrialAndTemper/cech --env release --body "<client ID>" &&
     gh secret set CLI_RELEASE_APP_KEY --repo TrialAndTemper/cech --env release < "${KEY}" &&
     rm -- "${KEY}"
   ```

4. In the repository's *Settings*, under *Rules*, then *Rulesets*, add the tag ruleset `cli release tags`: enforcement *Active*, target tags matching `cli/**/*`, which the host stores as `refs/tags/cli/**/*`, rule *Restrict creations*, and the app `cech-release-tags` as the only bypass.
5. Check that the ruleset `release tags` and immutable releases are set as [the host settings](../reference/cli-releases.md#host-settings) list, and set them if not; then check that a tag you push yourself is refused:

   ```sh
   git push origin origin/main:refs/tags/cli/v0.0.0-rc.1
   ```

   The push must fail with `Cannot create ref due to creations being restricted`.
   If it succeeds, the ruleset `cli release tags` is wrong: fix it, set the enforcement status of `release tags` to *Disabled*, delete the tag with `git push origin --delete refs/tags/cli/v0.0.0-rc.1`, and set it back to *Active*.
   Last, check that `git ls-remote --tags origin 'refs/tags/cli/*'` prints nothing: a `cli/` tag made before the rulesets lets anyone who may write the repository publish a release on it, so delete any it prints the same way, and report it as [Report tampering](#report-tampering) says.

### The version

Pick the version from what changed on the CLI's surface since the last CLI release, as [ADR 24](../adr/0024-what-a-version-change-means.md) says; the first release is `0.1.0`.
To try a release first, add `-rc.1`, then `-rc.2` and so on, and release the same `X.Y.Z` without it when it is ready.
The version must be above every earlier CLI release, as [Tags and versions](../reference/cli-releases.md#tags-and-versions) says; to list them:

```sh
git ls-remote --tags origin 'refs/tags/cli/v*'
```

Where an entry below says to release the next version, it means the version after the one that cannot be released, such as `0.2.1` after `0.2.0` or `0.2.0-rc.3` after `0.2.0-rc.2`; if a higher version was released since, take the one after that.

To see what changed, print the notes the release would get, with the version you have in mind; they list the commits that change `cli/` since the release they start from:

```sh
git fetch --prune --prune-tags origin
mise run release:cli -- notes --version 0.2.0 --commit refs/remotes/origin/main --repo https://github.com/TrialAndTemper/cech
```

## Start the release

Release the newest commit of `main`, which **plan** requires:

```sh
git fetch origin
gh workflow run release-cli.yml --repo TrialAndTemper/cech --ref main -f version=0.2.0 -f commit="$(git rev-parse refs/remotes/origin/main)"
```

Or open the workflow *release cli* on the repository's *Actions* page and choose *Run workflow*.
The run takes a few seconds to appear; its title names the version, the commit and who started it, so find yours and watch it:

```sh
gh run list --repo TrialAndTemper/cech --workflow release-cli.yml --event workflow_dispatch --limit 3
gh run watch --exit-status --repo TrialAndTemper/cech <run ID>
```

The watch waits without a word while the run waits for approval; open the run's page with `gh run view --web --repo TrialAndTemper/cech <run ID>`.

### Start again on a tag that exists

Several entries below say to start a new run.
If the version's tag already exists, start that run with the tag's commit instead of `main`'s newest, and it finishes the draft left on the tag.
Ask the host whether the tag exists, since a clone keeps a tag the host has deleted:

```sh
git ls-remote origin refs/tags/cli/v0.2.0
```

If it prints a line, its first field is the tag's commit; pass it as `commit`.
If it prints nothing, start the run as above.

## Approve it

Once the gates, the vulnerability check and the builds have passed and the draft release is made, the run waits for a maintainer to approve the `release` environment on its page, under *Review deployments*.
The run's summary is written by the workflow under review, so first read from the host who started the run and which commit's workflow it runs:

```sh
gh api repos/TrialAndTemper/cech/actions/runs/<run ID> --jq '{head_sha, actor: .actor.login, triggering_actor: .triggering_actor.login}'
```

Reject the run unless a maintainer started it and both names are the same.
The run's jobs come from that commit's workflow, and its **publish** job holds the release app's key, as would any workflow that names the `release` environment.
So read on your clone every change from the newest `cli/` tag to that commit outside the documentation, and reject the run unless each change was reviewed and you expect it; with `cli/v0.1.0` as the newest tag:

```sh
git fetch --prune --prune-tags origin
git diff cli/v0.1.0 <head_sha> -- ':(top)' ':(top,exclude)docs' ':(top,exclude)changes' ':(top,exclude)evals'
```

Before the first release, read the workflow, `mise.toml`, any other mise file and `cli/internal/release` in full.
Once that workflow is one you trust, so is its summary: check that it names `<head_sha>` in `with the workflow of`, and that the version and commit in its *Plan* block are the ones you chose, as [the Plan block](../reference/cli-releases.md#the-plan-block) says.
The summary also shows the tag, `SHA256SUMS` and the notes, and the draft is on the *Releases* page; the notes come from commit messages, so do not act on what they say.
To try the release first, download your system's archive from the draft on the *Releases* page, check it against `SHA256SUMS` and run `cech version`, as [Install cech](install-cech.md) says.
Once approved, the run publishes the draft within seconds, which makes the tag.
To stop instead, reject the run; the next run for that version replaces its draft, and if you will not release that version, delete the draft on the *Releases* page.
If the *Plan* block shows `exists=true`, the version's tag has no published release yet, and anyone who may write the repository could publish one on it; so if you reject or cancel such a run, or the host ends it while it waits, act at once as [Read the result](#read-the-result) says.
A new run waits until an earlier one ends, so reject or cancel a run that waits for approval before you start another.

## Read the result

- **The run succeeds:** the release `cech X.Y.Z` is published with six archives and `SHA256SUMS`.
  Install it as [Install cech](install-cech.md) says, and check that `cech version` prints the version.
- **A warning or error says a draft or release is not this workflow's or this run's, or that the tag has another release or more than this run's draft:** someone may have acted outside the workflow.
  Whatever the run's result, record and report it as [Report tampering](#report-tampering) says before you do anything else.
  If a release on the tag that is not this run's is published, delete that release and the version's drafts, not its tag, at once, and release the next version.
- **plan fails:** its message names what it refused, as [CLI releases](../reference/cli-releases.md#the-release-workflow) lists; start again with a version or commit that fixes it.
- **A gate fails, vuln lists a vulnerability, or rebuild or draft says the build is not reproducible:** the commit cannot be released.
  Open an issue with the message, fix the problem on `main`, and release a later commit; if the version's tag exists and no release on it is published, delete it as [Delete an unpublished tag](#delete-an-unpublished-tag) says, and give the later commit the next version.
  If vuln says `govulncheck failed`, it could not check, so act as the next entry says.
- **Anything else fails, or the run is cancelled, rejected or ended by the host:** a job that no runner took up, a request to the host that failed or a stale run says nothing about the commit.
  If **publish** could not get its token, or says `Cannot create ref due to creations being restricted`, first check the app, its key and the ruleset `cli release tags` as steps 3 and 4 of [the host settings](#the-host-settings-once) say.
  Then ask the host whether the version's tag exists, as [Start again on a tag that exists](#start-again-on-a-tag-that-exists) says:
  - If it exists, start a new run on it at once; it publishes the draft left on the tag, or checks a release already published.
    If that run cannot finish the tag either, delete the tag as [Delete an unpublished tag](#delete-an-unpublished-tag) says.
  - If it does not, but an issue says it was deleted, or a run of the version showed `exists=true` in its *Plan* block, release the version again only on the tag's commit, which that issue or *Plan* block names, as step 4 of [Delete an unpublished tag](#delete-an-unpublished-tag) says; if no issue names it yet, open one first as step 3 says.
  - Otherwise, start a new run as [Start the release](#start-the-release) says, with the next version if a higher one was released.

Re-running the **publish** job, as its message may say, does the same as a new run on the tag, but only the person who started the run can, and only while the host allows re-runs, as [CLI releases](../reference/cli-releases.md#the-release-workflow) says.

## Delete an unpublished tag

A tag on which no release was ever published must be deleted at once unless a new run finishes it now as [Start again on a tag that exists](#start-again-on-a-tag-that-exists) says.
Never delete the tag of a published release, even one you deleted because it was not this workflow's.
Once it is deleted, its version can be released again only on the tag's commit; [CLI releases](../reference/cli-releases.md#the-release-workflow) says why.
A repository admin does step 2.

1. Note the tag's commit, the first field that `git ls-remote origin refs/tags/cli/v0.2.0` prints, and record any draft the run listed as [Report tampering](#report-tampering) says.
2. Set the enforcement status of the ruleset `release tags` to *Disabled*, delete the tag, and set it back to *Active*:

   ```sh
   git push origin --delete refs/tags/cli/v0.2.0
   ```

   Then `git ls-remote origin refs/tags/cli/v0.2.0` prints nothing, and the ruleset reads *Active*.
3. Open an issue that links the runs of the version, names the tag's commit and says why they failed.
4. If they failed for a reason outside the commit and the newest commit of `main` is still the tag's commit, start a new run for the same version, as [Start the release](#start-the-release) says; it deletes the drafts of the version.
   Its approver checks that the commit **plan** checked is the one the issue names.
   Otherwise, delete the drafts of the version on the *Releases* page, which a re-run of an old run's **publish** job could still publish, and release the newest commit with the next version, once it holds any fix the failure needs.

If that new run cannot make the tag again, add its link to the issue and release the next version.

## Report tampering

A draft or release on a `cli/` tag that the workflow did not make is evidence that someone with write access, or their token, acted outside it.
A repository admin opens a draft security advisory on the repository's *Security* tab, under *Advisories*, with the run's link and what it found; anyone else reports it as [SECURITY.md](../../SECURITY.md) says.
Record every release on the tag before anything deletes it, as a new run deletes the drafts of its version; for `cli/v0.2.0`:

```sh
gh api --paginate 'repos/TrialAndTemper/cech/releases?per_page=100' --jq '.[] | select(.tag_name == "cli/v0.2.0") | {id, draft, target_commitish, author: .author.login, created_at, assets: [.assets[] | {name, digest, uploader: .uploader.login}]}'
```

The workflow made a release only if its author and the uploader of every file are `github-actions[bot]`; report any other.
Every workflow's token acts as `github-actions[bot]`, so a release that a run did not make can still show it: a run's own draft is the one whose ID its **draft** job printed, in `made draft <ID>` or `has draft <ID> on`, and a release that holds files no run built is not the workflow's either.
A draft that a run deleted is gone, but the run's log keeps the line it printed before deleting it: who made the draft, when, and who uploaded each file.

Publish the advisory once files that the workflow did not build were public, and say which version to avoid.

## After a change

- To replace the app's key, an organisation owner generates a new one on the app's page, stores it as in step 3 of the host settings, and then deletes the old one there; the app may hold both in the meantime.
- A change to the workflow takes effect with the next run on `main`, and reaches the release app's key at the next approved run, which is why the approver reads it as [Approve it](#approve-it) says.
  A change to the release program in `cli/internal/release` or to `.github/cliff.toml` takes effect for releases of commits that hold it; [CLI releases](../reference/cli-releases.md#the-release-workflow) says which jobs run the commit's copy.

## Details

- [CLI releases](../reference/cli-releases.md): the tags, the workflow's jobs, the files, the notes and the host settings.
- [ADR 14](../adr/0014-releases-and-versions.md) item 2: the CLI's tags.
- [ADR 29](../adr/0029-releasing-the-cech-cli.md): why releases are made this way.
