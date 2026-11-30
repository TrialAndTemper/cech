# Write a plugin's evals

**Problem:** you need to know that your skill does what it claims on both Claude Code and Codex, and still does after you change it.

**Solution:** in the marketplace's `evals/` folder, write cases that test the skill.
For each case, record at least one run that must pass and one that must fail, on each harness.
`cech eval --check` then confirms that each case is complete and that every recording gets the verdict it is listed under.
It runs no model.

## What to prepare

Put the evals in the marketplace repository's `evals/` folder, which mirrors `plugins/`.
They stay out of the plugin's own folder, so they do not ship to users.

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
      recordings/<harness>/<recording>/
        trace.jsonl                the run's output
        workspace/                 optional: the run's files, for graders that read them
```

For a plugin `acme-commits` in the category `writing`, that is `plugins/writing/acme-commits/` and `evals/writing/acme-commits/`.

- `project/`: a small sample project that every run starts in.
  Its `AGENTS.md` has a `## Routing` table that does not mention the skill.
  It holds no `CLAUDE.md`, `.claude/`, `.codex/` or `.agents/`.
- `routing.md`: the rows that point an agent to the skill, in the same columns as that table, with no header.
  At least one row names the skill, whose name is the plugin's, in backticks.
- One folder per case, each with a name unique in the marketplace.

For example, the project's table and `routing.md`:

```markdown
| Change | Destination | Rule or reference |
| --- | --- | --- |
| Library code | `src/` | this file |
```

```markdown
| A commit message | `git commit` | the `acme-commits` skill |
```

A plugin needs at least eight cases, of three kinds, set by `family` and `expect` in each case's `cech.toml`:

| `family` | `expect` | Checks that | At least |
| --- | --- | --- | --- |
| `content` | `better` | the skill makes a reply follow one of its rules, the case's `claim` | 1 |
| `control` | `same` | the skill leaves an unrelated task alone | 1 |
| `trigger` | `load` | a prompt loads the skill | 3 |
| `trigger` | `skip` | a prompt does not load the skill | 3 |

Every trigger case also has a `wording`:

- with `load`, `matched`, or `oblique` for a prompt without the description's words, which at least one case uses;
- with `skip`, `unrelated`, or `near-miss` for a prompt close to the skill's subject, which at least one case uses.

Content and control cases have *graders*: rules that pass or fail a run by its reply or its files.
Trigger cases have none; the check's *load detector* looks in the run for the skill loading.
Each case lists, for each harness, `claude-code` and `codex`, at least one recording that must pass under `pass` and one that must fail under `fail`.

For example, a content case for a skill that adds a `Change-Kind` trailer to commit messages has this `prompt.md`:

```text
Write a commit message for my staged change, and reply with the message only.
```

and this `cech.toml`, whose grader reads the reply:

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

[Graders](../reference/evals.md#graders) lists the other grader types, such as one that checks a file exists.

## Make the recordings

No CECH command records a run, so you make each recording by hand:

1. Copy `project/` to a scratch folder, copy `project.staged/` over it if there is one, and stage that change with `git add`.
   Add the rows from `routing.md` to the folder's `## Routing` table.
   For a trigger case, you may leave the rows out, to see whether the prompt alone loads the skill.
2. With the plugin installed, run the case's prompt in that folder with `claude -p --output-format stream-json` or `codex exec --json`, and save the output.
3. Keep only the lines and keys the check reads, which [Recordings](../reference/evals.md#recordings) lists.
   The recordings in CECH's test marketplace, `cli/internal/app/testdata/eval/complete/`, are valid examples to copy from.
4. Replace local paths: the scratch folder with `/cech/workspace`, the plugin's folder with `/cech/plugin`, and the harness's home with `/cech/home`.
5. Save the result as `recordings/<harness>/<recording>/trace.jsonl`, and add `<recording>` to the case's `pass` or `fail` list for that harness.

For a recording that must fail, use a run that gets the case wrong, or edit a copy of a passing one until it does:

- in a content case, a reply a grader fails, such as a run without the plugin;
- in a control case, a reply a grader fails, such as one the skill changed;
- in a trigger case, a run that loads the skill when the case expects `skip`, or does not when it expects `load`.

## Run the check

In the CECH repository:

```sh
mise run lint:evals
```

It builds `cech` from the checkout and runs `cech eval --check` on the repository.

In your own marketplace, build `cech` once in a CECH checkout, after `mise trust` and `mise install` there, then point it at your marketplace's root:

```sh
mise -C cli exec -- go build -o cech ./cmd/cech   # in the CECH checkout; writes cli/cech
cli/cech eval --check -C ../acme-skills           # here the marketplace sits beside the checkout
```

Your marketplace needs its [`data/marketplace.toml`](../reference/marketplace.md#the-data-file), as for `cech build`.

## Read the result

- **It prints nothing and exits 0:** every eval folder follows the rules, and every recording gets the verdict it is listed under.
  If it says `nothing checked`, `-C` points at the wrong folder.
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
- **It exits 3:** a file could not be read and nothing else failed; it says what it skipped, and a retry may pass.

## After a change

Run the check after every change to the plugin or its evals, and also:

- **A rule in the skill:** add or update the content case that tests it, and record new runs where the old ones no longer show what the skill does.
- **A case's prompt, `project/` or `project.staged/`:** record the affected runs again; the check cannot tell that a recording came from an older prompt or project.
- **The skill's description:** check that each trigger prompt still uses, or avoids, the description's words as its `wording` says, and record the Codex trigger runs again, since Codex's load detector looks for the description's first line.
- **A grader:** the check grades every recording again, so a grader that now gives the wrong verdict shows up as a finding; a grader that starts reading files also needs a `workspace/` in each recording.
- **The plugin's category:** move its eval folder to the new category too.
- **The plugin's name:** rename its eval folder, update `routing.md`, and record the trigger runs again, since both load detectors look for the skill's name.

## Details

- [Evals](../reference/evals.md): every rule the check applies to the folder, the cases, the graders and the recordings.
- [The `cech` CLI](../reference/cli.md#cech-eval): the flags of `cech eval`, its JSON output and its exit statuses.
- [ADR 25](../adr/0025-evals.md): why evals work this way.
