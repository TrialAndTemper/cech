# Run the release check

**Problem:** before a release that adds or changes a plugin, you need to know that each such skill works with a real model on both harnesses, and has not got worse since the latest release.

**Solution:** in the marketplace's root, run `cech eval`.
It finds the plugins changed since the latest final release and runs their eval cases on Claude Code and Codex, each run in a fresh container, adding runs until each bar passes, fails or has no result.
It saves every run under `evals/results/<commit>/`, and writes the report `evals/reports/<commit>.md`, which the pull request commits.

## What to prepare

- **`cech`:** in your own marketplace, install it as in [Run the check](plugin-evals.md#run-the-check); in the CECH repository, install it from the checkout with `mise -C cli exec -- go install ./cmd/cech`.
- **Evals that pass the check:** each changed plugin's cases and recordings, as [Write a plugin's evals](plugin-evals.md) describes, with `cech eval --check` passing.
  Commit them: the check refuses uncommitted changes in `plugins/`, `evals/`, `.claude-plugin/`, `data/marketplace.toml` or `LICENSE`, since the report names the commit it ran on.
- **The release tags:** the check compares with the latest final release in your clone's tags, and a plain `git pull` brings no new release tag, so run `git fetch --tags` first.
- **A container engine:** Podman or Docker, with Podman preferred when both are there.
- **The eval image:** none is published yet, so build it from a CECH checkout and name it, here with Podman:

  ```sh
  podman build --tag cech-eval:local images/eval/
  export CECH_EVAL_IMAGE=localhost/cech-eval:local
  ```

- **One credential for each harness:** for Claude Code, `ANTHROPIC_API_KEY` or a `CLAUDE_CODE_OAUTH_TOKEN` from `claude setup-token`; for Codex, `CODEX_API_KEY` or your ChatGPT login from `codex login`.
  [The release check](../reference/cli.md#the-release-check) says where it looks for each, such as the system keyring.

## Plan the runs

See how many runs the check will make, and roughly how long they take, before you start:

```sh
cech eval --dry-run
```

For a marketplace whose one plugin is new, it prints:

```text
cech: no final release in the local tags, so every plugin is new; run git fetch --tags if one is out
claude-code: 80 runs to start, at most 4535; about 2 to 126 minutes
codex: 80 runs to start, at most 4535; about 7 to 378 minutes
```

The first line names the release the check compares with, or says there is none; if a newer one is out, fetch the tags and plan again.
Then, for each harness, the first number is five runs for each arm of each case, and the second the most the check may make; it stops well short of that when the bars are clear.

## Run the check

```sh
cech eval
```

To check only some plugins, name them with `--plugin acme-commits,acme-review`.
To run one harness, use `--harness claude-code` or `--harness codex`; the report then leaves the other out, so the report to commit comes from a run on both.

To stop, press Ctrl+C once: it stops the runs, keeps the finished ones, and writes no report.
A second Ctrl+C ends it at once, and may leave containers and folders behind; [The release check](../reference/cli.md#the-release-check) says how to remove them.
Run `cech eval` again on the same commit to go on: it reuses each finished run.

## Read the result

After the plan lines, it prints one line for each bar, `<harness>: <plugin> <case>: <bar>: <result>`, then where it wrote the report:

```text
claude-code: acme-commits acme-commits-trailer: content passes with the plugin: pass
claude-code: acme-commits trigger cases: routed skill loads when it should: pass
report: evals/reports/0123456789abcdef0123456789abcdef01234567.md
```

- **It exits 0:** every bar passed, or no plugin changed.
  Commit the report, if it wrote one, in the pull request for the release.
- **It exits 1:** for example, a bar failed or has no result, a harness had no credential, or the check refused to start or was interrupted; the message says which.
  A failed bar means the skill misses its bar or got worse: read the report's Bars, Arms and Graders sections to see which case and grader.
  A bar with no result never passes: a person reads the report and decides.
- **It exits 3:** something outside the evals stopped it, such as no container engine, an image it cannot pull, or a harness none of whose runs gave a result while every other harness passed; fix that and run it again.

The report also gives, for each harness, the tokens of the runs and, on Claude Code, their cost, what each skill version adds to the first request, and why runs errored.

## After a change

| What you changed | What else to do |
| --- | --- |
| A plugin or its evals, in a new commit | Run the check again: results are kept per commit, so the new commit runs again from the start |
| A new release was tagged | Fetch the tags and run the check again, since it now compares with that release |
| The eval image, or a harness's version in it | Build the image and run the check again: runs made with another image or harness version are not reused |
| `cech`, upgraded or rebuilt | Run the check again: runs made by another `cech`, or by another build of one with no version, are not reused |

## Details

- [The release check](../reference/cli.md#the-release-check): what `cech eval` refuses, its credentials, flags, output and exit statuses, and what an interrupt leaves.
- [Run results and reports](../reference/evals.md#run-results-and-reports): the files of each run, the report and the values the check uses.
- [ADR 26](../adr/0026-eval-runs-in-containers.md): why each run is in a fresh container behind a proxy.
- [ADR 27](../adr/0027-the-release-check.md): why the bars and the number of runs are what they are.
