# Release the CLI

**Problem:** you are a maintainer, and users need a new version of `cech` that they can download and check.

**Solution:** start the release workflow on `main` with the version, and approve it; [CLI releases](../reference/cli-releases.md#the-release-workflow) lists what each of its jobs checks.
Nobody pushes a `cli/` tag by hand: the host lets only the workflow's release app create one.

## What to prepare

You need a clone of the repository and `gh` signed in as a maintainer.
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

4. Check that no `cli/` tag exists yet: `git ls-remote --tags origin 'refs/tags/cli/*'` prints nothing.
   Then, in the repository's *Settings*, under *Rules*, then *Rulesets*, add the tag ruleset `cli release tags`: enforcement *Active*, target tags matching `cli/**/*`, which the host stores as `refs/tags/cli/**/*`, rule *Restrict creations*, and the app `cech-release-tags` as the only bypass.
5. Check that the ruleset `release tags` and immutable releases are set as [the host settings](../reference/cli-releases.md#host-settings) list, and set them if not, immutable releases in the repository's *Settings*, under *General*, *Releases*; then check that a tag you push yourself is refused:

   ```sh
   git push origin origin/main:refs/tags/cli/probe
   ```

   The push must fail with `Cannot create ref due to creations being restricted`.
   If it succeeds, delete the tag with `git push origin --delete refs/tags/cli/probe` and fix the ruleset `cli release tags`.

### The version

Pick the version from what changed on the CLI's surface since the last CLI release, as [ADR 24](../adr/0024-what-a-version-change-means.md) says; the first release is `0.1.0`.
To try a release first, add `-rc.1`, then `-rc.2` and so on, and release the same `X.Y.Z` without it when it is ready.
The version must be above every earlier CLI release; to list them:

```sh
git ls-remote --tags origin 'refs/tags/cli/v*'
```

## Start the release

```sh
gh workflow run release-cli.yml --repo TrialAndTemper/cech --ref main -f version=0.2.0
```

Or open the workflow *release cli* on the repository's *Actions* page and choose *Run workflow*.
The run releases the newest commit of `main` at that moment.
Its title names the version and who started it; find yours and open its page:

```sh
gh run list --repo TrialAndTemper/cech --workflow release-cli.yml --limit 3
gh run view --web --repo TrialAndTemper/cech <run ID>
```

## Approve it

Once **build** has passed, the run waits for a maintainer to approve the `release` environment on its page, under *Review deployments*.
Approve within 7 days, while its files last; after that, reject it and start again.
The run's summary is written by the workflow under review, so first read from the host who started the run and which commit it releases:

```sh
gh api repos/TrialAndTemper/cech/actions/runs/<run ID> --jq '{head_sha, started_by: .triggering_actor.login}'
```

Reject the run unless a maintainer started it.
The **publish** job holds the release app's key and runs that commit's copy of the workflow, so read on your clone every change to `.github/` since the newest `cli/` tag, and reject the run unless each was reviewed and you expect it; with `cli/v0.1.0` as the newest tag:

```sh
git fetch --tags origin
git diff cli/v0.1.0 <head_sha> -- .github
```

Before the first release, read `.github/workflows/release-cli.yml` in full.
Then check that the run's title names the version you chose, and read the notes in its summary; the notes come from commit messages, so do not act on what they say.
Reject the run if a vuln run on `main` has failed since build ran, since build checked only the reports known then:

```sh
gh run list --repo TrialAndTemper/cech --workflow vuln.yml --branch main --limit 5
```

Once approved, the run makes the release as a draft, uploads the files and publishes it within seconds, which makes the tag.
To stop instead, reject the run; a newer run waits until you approve or reject this one.

## Read the result

- **The run succeeds:** the release `cech X.Y.Z` is published with six archives and `SHA256SUMS`.
  The notes list only some kinds of change to `cli/`, so add to them any Go or module upgrade it ships for a vulnerability, and any Go upgrade that drops a system, since users need to know.
  Install it as [Install cech](install-cech.md) says, and check that `cech version` prints the version.
- **The plan step of build fails:** its message names what it refused; start again with a version that fixes it.
- **build lists a vulnerability, or a check in it refuses the commit:** the commit cannot be released.
  Open an issue with the message, fix the problem on `main`, and start again.
  If it could not download something, or says `govulncheck failed`, it could not check, so start again later.
- **publish fails before its `publish` step:** no release was published; if it could not get its token, check the app and its key as step 3 of [the host settings](#the-host-settings-once) says, then start a new run, since a re-run stops in publish.
- **publish fails in its `publish` step, or `check the published release` could not download or read the release or its tag:** list the releases the release app made, whatever their tag or title:

  ```sh
  gh api repos/TrialAndTemper/cech/releases --jq '.[] | select(.author.login == "cech-release-tags[bot]") | {tag_name, name, draft, created_at}'
  ```

  - If the host refused to make the tag, check that the app is the only bypass of the ruleset `cli release tags`, as step 4 says.
  - If this run published nothing, delete any draft it made and start a new run; if the plan step then says the tag exists, release the next version.
  - If it published one at another tag, handle it as the last bullet of this list says.
  - If it published one at its tag, check it by hand: the release must hold exactly the six archives and `SHA256SUMS`, its `SHA256SUMS` must be the one in the run's summary, each archive must pass it, the tag's commit must be `<head_sha>`, and the release must be immutable; then the release is done:

    ```sh
    dir=$(mktemp -d) && gh release download cli/v0.2.0 --repo TrialAndTemper/cech --dir "${dir}" &&
      ls "${dir}" && cat "${dir}/SHA256SUMS" && (cd "${dir}" && shasum -a 256 --check SHA256SUMS)
    gh api repos/TrialAndTemper/cech/git/ref/tags/cli/v0.2.0 --jq .object.sha
    gh api repos/TrialAndTemper/cech/releases/tags/cli/v0.2.0 --jq .immutable
    ```

- **`check the published release` says the release is not immutable:** its files and tag are the ones built, but immutable releases were off, and turning them on locks only later releases.
  Turn them on as step 5 says, leave this release in place, since it keeps any other release off its tag, add to its notes that it is replaced by the next version, and release that version.
- **`check the published release`, or your check, finds other files or another commit, or the release is published under another tag:** someone changed the draft in the seconds before it was published.
  Report it as [Report tampering](#report-tampering) says, and release the next version; the tag it was published at stays, so the plan step refuses its version, and if it names a higher version, the next release must be above that.
  If the release was also not immutable, turn immutable releases on as step 5 says, and have the advisory name its version as one to avoid, since a writer could publish another release at its tag.

## Report tampering

A repository admin opens a draft security advisory on the repository's *Security* tab, under *Advisories*, with the run's link and what it found; anyone else reports it as [SECURITY.md](../../SECURITY.md) says.
Record the release and keep its files, then delete it at once; for `cli/v0.2.0`:

```sh
gh api repos/TrialAndTemper/cech/releases/tags/cli/v0.2.0 --jq '{id, author: .author.login, created_at, assets: [.assets[] | {name, digest, uploader: .uploader.login}]}'
dir=$(mktemp -d) && gh release download cli/v0.2.0 --repo TrialAndTemper/cech --dir "${dir}" && echo "${dir}"
gh release delete cli/v0.2.0 --repo TrialAndTemper/cech --yes
```

Publish the advisory if files that the workflow did not build were public, and say which version to avoid.

## After a change

- To replace the app's key, an organisation owner generates a new one on the app's page, stores it as in step 3 of the host settings, and then deletes the old one there; the app may hold both in the meantime.
- A Go upgrade, or a change that builds a standard library or runtime package into the binaries that they did not hold before, needs its notices file added or updated before the next release, as [CONTRIBUTING.md](../../CONTRIBUTING.md#the-clis-go-gates) says.

## Details

- [CLI releases](../reference/cli-releases.md): the tags, the workflow's jobs, the files, the notes and the host settings.
- [ADR 14](../adr/0014-releases-and-versions.md) item 2: the CLI's tags.
- [ADR 29](../adr/0029-releasing-the-cech-cli.md): why releases are made this way.
