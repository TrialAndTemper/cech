# Run the release check

**Problem:** before a release that adds or changes a plugin, you need to know that each such skill works with a real model on both harnesses, and has not got worse since the latest release.

**Solution:** in the marketplace's root, run `cech eval`.
It finds the plugins new or changed since the latest final release and runs their eval cases on Claude Code and Codex, each run in a fresh container, adding runs until each bar passes, fails or has no result.
It saves every run under `evals/results/<commit>/`, and writes the report `evals/reports/<commit>.md`, which you commit before the release; `<commit>` is the full id of the commit you ran it on.

The check uses a few terms of its own:

- The *latest final release* is the tag `vX.Y.Z`, with no pre-release suffix such as `-rc.1`, that has the highest version among the tags in your clone of the marketplace repository.
  A plugin is *new* when that release did not have it, and *changed* when a file in its folder under `plugins/` differs from the `main` commit the release was cut from, or a plugin it depends on is new or changed; a change only in its evals does not count.
- An *arm* is one way a case runs: `with` and `without` the plugin, `latest-release` with the plugin as last released, for a content case of a changed plugin that the latest final release also had, and, for a trigger case, `routed` and `unrouted`, with and without the project's route to the skill.
- A *bar* is a test over an arm's runs, such as "the `with` arm passes in more than 80% of runs"; [How the release check decides](../reference/evals.md#how-the-release-check-decides) lists them all.
  The unrouted runs, and the runs without the plugin of a content case, are in the report for comparison, but no bar reads them.

## What to prepare

- **Changes you have read:** run the check only on plugins and evals whose changes you have read, a contributor's pull request included.
  A skill under test can tell the model to run any command, and only the run's container holds it in ([ADR 26](../adr/0026-eval-runs-in-containers.md) item 5).
- **`cech`:** in your own marketplace, install it as in [Run the check](plugin-evals.md#run-the-check).
  In the CECH repository, install it from the checkout with `mise -C cli exec -- go install ./cmd/cech`; `cech version` should then print `cech 0.0.0-dev`; if the command is not found, put the folder [Run the check](plugin-evals.md#run-the-check) names on your `PATH`.
- **The commit to release:** the report names the commit it ran on, so run the check on the commit of `main` you will release, not on a feature branch: `git switch main`, then `git pull`.
- **The release tags:** a plain `git pull` brings no new release tag, so also run `git fetch --tags`.
- **Evals that pass the check:** each changed plugin's cases and recordings, as [Write a plugin's evals](plugin-evals.md) describes, with `cech eval --check` passing.
  The check refuses uncommitted changes in `plugins/`, `evals/`, `.claude-plugin/`, `data/marketplace.toml` or `LICENSE`.
- **A container engine:** Podman or Docker, with Podman preferred when both are there.
- **The eval image:** none is published yet, so clone CECH with `git clone https://github.com/TrialAndTemper/cech` and, in its root, build the image and name it.
  `cech eval` uses Podman whenever it finds it, so build with Podman if you have it:

  ```sh
  podman build --tag cech-eval:local images/eval/
  export CECH_EVAL_IMAGE=localhost/cech-eval:local
  ```

  With Docker, when Podman is not installed:

  ```sh
  docker build --tag cech-eval:local images/eval/
  export CECH_EVAL_IMAGE=cech-eval:local
  ```

  Then go back to your marketplace's root.
- **One credential for each harness:** for Claude Code, `ANTHROPIC_API_KEY` or a `CLAUDE_CODE_OAUTH_TOKEN` from `claude setup-token`; for Codex, `CODEX_API_KEY` or your ChatGPT login from `codex login`.
  A ChatGPT login must stay valid for at least another day; if `cech eval` says it expires too soon, run `codex login` again.
  [The release check](../reference/cli.md#the-release-check) says where it looks for each, such as the system keyring.
  Every run spends that key's credit or that subscription's quota.

## Plan the runs

See how many runs the check will make, and roughly how long they take, before you start:

```sh
cech eval --dry-run
```

For a marketplace with no release yet and one plugin, it prints:

```text
cech: no final release in the local tags, so every plugin is new; run git fetch --tags if one is out
claude-code: 80 runs to start, at most 4535; about 2 to 126 minutes
codex: 80 runs to start, at most 4535; about 7 to 378 minutes
```

The first line names the release the check compares with, or says there is none; if a newer one is out, fetch the tags and plan again.
Then, for each harness, the first number is five runs for each arm of each case.
The second is the most it may make: up to 500 runs for each arm a bar reads and the five for each other arm, and at most 10,000 for each harness.
It adds runs only while a bar's result is still uncertain, so it usually stops far below that.

## Run the check

```sh
cech eval
```

To check only some plugins, name them with `--plugin acme-commits,acme-review`.
To run one harness, use `--harness claude-code` or `--harness codex`.
Its report leaves the other harness out, so do not commit it: run `cech eval` without `--harness` before you commit, and it reuses the runs already finished.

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

- **It exits 0:** every bar passed, or no plugin changed, in which case it writes no report.
  Commit the report alone, on a branch, and open a pull request for it.
  The report changes only `evals/reports/`, not a plugin or its evals, so it needs no new run.
- **It exits 1:** for example, a bar failed or has no result, a harness had no credential, or the check refused to start or was interrupted; the message says which.
  - A failed bar means the skill misses its bar or got worse.
    Read the report's Bars, Arms and Graders sections to see which case and grader.
    Fix the skill or the case in a pull request, and once it merges, pull `main` and run the check again.
  - A bar with no result means the runs could not tell.
    A bar with no result never counts as a pass: commit the report in a pull request, as for exit 0, and a maintainer reads it and decides whether to release ([ADR 27](../adr/0027-the-release-check.md) item 5).
- **It exits 2:** the command line is wrong, such as `--plugin` naming no plugin of the marketplace.
- **It exits 3:** something outside your evals stopped it, such as no container engine, an image it cannot pull, or a harness whose runs all errored; fix that and run it again.
  When the other harness did not pass, it exits 1 instead.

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
