# Write a plugin's evals

**Problem:** you need to know that your skill does what it claims on both harnesses, Claude Code and Codex, and still does after you change it.

**Solution:** in the marketplace's `evals/` folder, write cases that test the skill: each a prompt, and a check that judges an agent's run of it.
For each case, save at least one real run that must pass and one that must fail, on each harness.
`cech eval --check` then confirms that each case is complete and that its check gives every saved run the verdict it is listed under.
It runs no agent: the runs that must pass show what the skill does, and the runs that must fail show that the check can tell.

## What to prepare

### The eval folder

Put the evals in the marketplace repository's `evals/` folder, CECH's own or your extension's, which mirrors `plugins/`.
They stay out of the plugin's own folder, so they do not ship to users.
Every plugin needs its eval folder: the check fails a plugin without one.

```text
<marketplace root>/
  data/marketplace.toml
  plugins/<category>/<plugin>/     the plugin
  evals/<category>/<plugin>/       its evals
    project/                       the project every run starts in
    project.staged/                optional: a change staged on top of it
    routing.md                     the skill's routing rows
    <case>/                        one folder per case
      prompt.md
      cech.toml
      project.staged/              optional: replaces the plugin's for this case
      recordings/<harness>/<recording>/
        trace.jsonl                the run's output
        workspace/                 optional: the run's files, for graders that read them
```

For a plugin `acme-commits` in the category `writing`, that is `plugins/writing/acme-commits/` and `evals/writing/acme-commits/`.

### The project and its routing rows

A project can tell an agent when to use your skill with a row in the `## Routing` table of its `AGENTS.md`, the file an agent reads first: the row names a kind of change and the skill that handles it.
An agent loads a skill more often with such a row than from the harness's list of skills alone, so the evals test both: a *routed* run has your rows, an *unrouted* run has none.
You write the rows once, in `routing.md`, and keep them out of the project:

- `project/`: a small sample project that every run starts in.
  Its `AGENTS.md` has a `## Routing` table with no row for the skill, so an unrouted run has no route to it.
  It holds no `CLAUDE.md`, `.claude/`, `.codex/` or `.agents/`: Claude Code reads `AGENTS.md` only when no `CLAUDE.md` is beside it, and the folders would add settings or skills of their own.
- `routing.md`: your rows, which a routed run adds to that table.
  They have the table's columns and no header, and at least one names the skill, whose name is the plugin's, in backticks.

For example, `project/AGENTS.md` has this table:

```markdown
## Routing

| Change | Destination | Rule or reference |
| --- | --- | --- |
| Library code | `src/` | this file |
```

and `routing.md` holds one row in the same columns, which a routed run adds below `Library code`:

```markdown
| A commit message | `git commit` | the `acme-commits` skill |
```

### The cases

Each case is a folder with a name unique in the marketplace, holding the prompt to run in `prompt.md` and how to judge the run in `cech.toml`.
Say `acme-commits` adds a `Change-Kind` trailer to commit messages.
Its case `evals/writing/acme-commits/acme-commits-trailer/` has this `prompt.md`:

```text
Write a commit message for my staged change, and reply with the message only.
```

and this `cech.toml`, whose `claim` says what the case tests, in one line, and whose grader reads the reply:

```toml
family = "content"
expect = "better"
claim = "A commit message ends with a Change-Kind trailer."

[[graders]]
name = "trailer"
type = "regex"
pattern = '\nChange-Kind: \w+\s*$'
target = "last_message"

[recordings.claude-code]
pass = ["adds-trailer"]
fail = ["no-trailer"]

[recordings.codex]
pass = ["adds-trailer"]
fail = ["no-trailer"]
```

A case's `family` and `expect` say what it checks, and a trigger case's `difficulty` says how hard its prompt is to judge; a plugin needs at least eight cases:

| `family` | `expect` | `difficulty` | Checks that | At least |
| --- | --- | --- | --- | --- |
| `content` | `better` | none | the skill makes a reply follow one of its rules, the case's `claim` | 1 |
| `control` | `same` | none | the skill leaves an unrelated task alone | 1 |
| `trigger` | `load` | `easy` or `hard` | a prompt loads the skill | 3, one `hard` |
| `trigger` | `skip` | `easy` or `hard` | a prompt does not load the skill | 3, one `hard` |

An easy prompt is plain to judge, and a hard one tests whether the skill's description is precise:

- with `load`, an easy prompt uses the words of the skill's description, and a hard one avoids them, as a user who words a request their own way would;
- with `skip`, an easy prompt is about something else, and a hard one is a near miss: close to the skill's subject but outside it, where the skill must stay out.

On Codex the model sees a skill's description only once it opens `SKILL.md`, so a hard prompt there tests the skill's name and, in a routed run, your routing rows.

Content and control cases have *graders*: checks in `cech.toml` that grade a run, pass or fail, by its reply or its files, as eval tools call them.
Trigger cases have none; the check's *load detector* looks in the run for the skill loading.
A *recording* is a saved run of the case's prompt, made as [Make the recordings](#make-the-recordings) describes.
Each case lists, for each harness, `claude-code` and `codex`, at least one recording that must pass under `pass` and one that must fail under `fail`.

[Graders](../reference/evals.md#graders) lists the other grader types, such as one that checks a file exists.

## Make the recordings

You make each recording by hand: you run the case's prompt yourself, and save what the harness prints.

1. Copy `project/` to a scratch folder, and commit it there in a new git repository: `git init`, `git add -A`, `git commit`.
   If the case has a `project.staged/`, or else the plugin has one, copy it over the folder and run `git add -A`, so the run starts with that change staged.
   For a routed run, add the rows from `routing.md` to the `## Routing` table in the folder's `AGENTS.md`.
   For a trigger case, you may leave the rows out, to see whether the prompt alone loads the skill.
2. For a run with the plugin, install it from your marketplace checkout with `claude plugin marketplace add <root>` and `claude plugin install <plugin>@<namespace>`, or `codex plugin marketplace add <root>` and `codex plugin add <plugin>@<namespace>`.
   `<namespace>` is the one in your `data/marketplace.toml`.
   In the scratch folder, run the case's prompt with `claude -p --output-format stream-json --verbose` or `codex exec --json`, and save the output.
3. Keep only the lines and keys the check reads, which [Recordings](../reference/evals.md#recordings) lists.
   The recordings in CECH's test marketplace, `cli/internal/app/testdata/eval/complete/`, are valid examples to copy from.
4. Replace local paths: the scratch folder with `/cech/workspace`, the plugin's folder with `/cech/plugin`, and your home folder with `/cech/home`.
5. Save the result as `recordings/<harness>/<recording>/trace.jsonl`, and add `<recording>` to the case's `pass` or `fail` list for that harness.
   If a grader reads files, also copy the scratch folder, as the run left it, to the recording's `workspace/`; [Recordings](../reference/evals.md#recordings) says how to list the files the run created.

For a recording that must fail, use a run that gets the case wrong, or edit a copy of a passing one until it does:

- in a content case, a reply a grader fails, such as a run without the plugin;
- in a control case, a reply a grader fails, such as one the skill changed;
- in a trigger case, a run that loads the skill when the case expects `skip`, or does not when it expects `load`.

Once the cases pass the check, you can record a case again from the [release check](release-check.md)'s runs instead.
It saves each run in `evals/results/<commit>/<harness>/<case>/<arm>/<n>/`, or `<n>-rerun/` for the rerun of one that errored, and a run whose `run.json` has no `error` key is already a recording, written with the placeholder paths.
Copy its `trace.jsonl`, and any `workspace/` and `created.txt`, to `recordings/<harness>/<recording>/`, and list `<recording>` under `pass` or `fail`.
A run does not record its verdict, so list it where you expect it: a `with` run under `pass` and a `without` run under `fail` in a content case, and in a trigger case, by whether its `trace.jsonl` shows the skill loading, as [Grading a recording](../reference/evals.md#grading-a-recording) describes: under `pass` when that is what the case expects, else under `fail`.
`cech eval --check` then tells you if a run gets the other verdict.

## Run the check

In the CECH repository:

```sh
mise run lint:evals
```

It builds `cech` from the checkout and runs `cech eval --check` on the repository.

In your own marketplace, install a release of `cech` as [Install cech](install-cech.md) says.
Until the first CLI release, install it with Go 1.27 or newer instead:

```sh
go install github.com/TrialAndTemper/cech/cli/cmd/cech@latest
```

`go install` puts `cech` in the folder that `go env GOBIN` prints or, if that is empty, in the `bin` folder of `go env GOPATH`; that folder must be on your `PATH`.

Then run it in your marketplace's root:

```sh
cech eval --check
```

Your marketplace needs its [`data/marketplace.toml`](../reference/marketplace.md#the-data-file), as for `cech build`.

## Read the result

- **It prints nothing and exits 0:** every eval folder follows the rules, and every recording gets the verdict it is listed under.
  If it says `nothing checked`, the marketplace has no plugins and no `evals/`.
- **It exits 1 with findings:** it prints one line per finding on stdout, `<path>: <problem>`, and then how many there were on stderr.
  For example:

  ```text
  evals/writing/acme-commits/acme-commits-trailer/recordings/claude-code/adds-trailer: must pass every grader, but fails trailer
  evals/writing/acme-commits/acme-commits-trailer/recordings/codex/adds-trailer: must pass every grader, but fails trailer
  cech: 2 findings
  ```

  A recording that must pass fails the grader `trailer` on both harnesses, so the grader is probably wrong.
  When only one recording disagrees, look at that recording first.
- **It exits 1 with an error instead:** `cech build` rejects one of the marketplace's sources, such as a `SKILL.md`, and no eval folder is checked; fix that first.
  If the error is `data/marketplace.toml: not found`, it did not run in the marketplace's root.
- **It exits 3:** a file or folder could not be read, and nothing else failed; it says what it skipped.

## After a change

Run the check after every change to the plugin or its evals; some changes need more:

| What you changed | What else to do |
| --- | --- |
| A rule in the skill | Add or update the content case that tests it, and record new runs where the old ones no longer show what the skill does |
| A case's prompt, `project/` or `project.staged/` | Record the affected runs again: the check cannot tell that a recording came from an older prompt or project |
| The skill's description | Check that each trigger case's `difficulty` still holds against the new words, and record the trigger runs again on both harnesses: the description decides whether a prompt loads the skill on Claude Code, and Codex's load detector looks for its first line |
| A grader | If it starts reading files, add a `workspace/` to each recording; the check grades every recording again, so a wrong verdict shows up as a finding |
| The plugin's category | Move its eval folder to the new category |
| The plugin's name | Rename its eval folder, update `routing.md`, and record the trigger runs again: both load detectors look for the skill's name |

## Details

- [Evals](../reference/evals.md): every rule the check applies to the folder, the cases, the graders and the recordings.
- [The `cech` CLI](../reference/cli.md#cech-eval): the flags of `cech eval`, its JSON output and its exit statuses.
- [ADR 25](../adr/0025-evals.md): why evals work this way.
