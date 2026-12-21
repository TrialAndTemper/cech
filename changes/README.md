# Working material for changes

`changes/` holds the working material of each change, written by people and agents alike: specs, test plans, briefs, research and spike results ([ADR 2](../docs/adr/0002-where-each-kind-of-text-lives.md) item 3).
It is not a changelog; release notes are written from the commits.
What CECH does now is in [`docs/reference/`](../docs/reference/README.md) and the code, and why is in the [ADRs](../docs/adr/README.md).

## Layout

```text
changes/YYYY-MM-DD-short-title/        a change in progress
  spec.md                              its rules and test plan, or specs/ for several
  brief.md, research/, spikes/         anything else the change needs
changes/done/YYYY-MM-DD-short-title/   a finished change, kept as history
```

The date is the day the folder is created; it stays when the folder moves.

Only `spec.md` or `specs/` has a fixed name; add other files and subfolders as the change needs them.

## When a change needs a folder

A change needs a folder when it adds or alters a rule that users, scripts or later changes rely on, such as a key, a flag, an exit status or a message.

- If a page in `docs/reference/` describes that behaviour, the change edits the page, and the edit is its spec; it also edits any guide in `docs/guides/` that describes it.
  The folder's spec then lists the criteria and points to the page for the rule itself.
- Any other rule, such as how a gate behaves or what a command not yet built must do, is written in full in the folder's spec.

A bug fix that restores what a spec, a reference page or a test already says, and any change not listed above, needs no folder.
Add a brief, research or spike results when they help review, or help the next person or session pick the change up.

## A spec

Keep it short: someone writing by hand should not face a form.

```markdown
# <Change title>

<Goal: one to three sentences, or a link to the issue.>

## Acceptance criteria

1. <A rule that always holds, such as a format or a layout.>
   Test: automated
2. WHEN <input or event>, THEN <result>.
   Test: automated
3. IF <bad input or failure>, THEN <exit status and what it reports>.
   Test: to be written
4. <See docs/reference/<page>.md#<section>, edited with the code, plus anything the page does not say.>
   Test: by hand on YYYY-MM-DD: <steps>; <result>

## Out of scope

- <What this change leaves alone on purpose.>

## Open questions

- <Each is answered before the folder moves to done/.>
```

- The goal, the criteria and their `Test:` lines are required; the last two sections are optional.
- A spec says what must happen, not which tests check it.
  A criterion's `Test:` line says only how it is checked:
  - `Test: automated` once a test checks it;
  - `Test: by hand on YYYY-MM-DD: <steps>; <result>` for a criterion checked without a test, such as by reading a workflow;
  - `Test: to be written` until one of those holds.
- Write each criterion, or the part a reference page does not say, in one of three forms:
  - a plain sentence, for a rule that always holds;
  - `WHEN …, THEN …`, for behaviour that something triggers;
  - `IF …, THEN …`, for unwanted behaviour: bad input, such as a malformed line, or a failure, such as a missing tool.
- Each `IF` criterion has at least one test that gives the bad input or causes the failure.
- Where a criterion says what input is valid, an `IF` criterion says what happens to input it rejects.
- Number the criteria, so commits and test comments can cite them.
- Group the criteria under subheadings, or add a section such as an example, where that helps.
- The reasons for a decision belong in its ADR or commit message; the steps and raw results behind its findings, and long evidence for a check by hand, such as the runs of a probe, go in research beside the spec.
- Write a new spec from this template, not from an older spec.
- A spec in an open change that predates this template may keep its form, and link and typo fixes do not change that; specs in `done/` keep theirs.
- A task list may sit beside the spec as its own file while the change is in progress.

## Tests that cite a criterion

A test that covers a criterion names it in a comment just above the test, one line per criterion, by the folder's name and the criterion's number:

```sh
# spec: 2026-01-15-example#8
```

```go
// spec: 2026-01-15-example#8
```

- The comment leaves out `changes/` and `done/`, so moving the folder to `done/` does not break it.
- A change that alters what a test checks replaces that comment with its own criterion.
- Review of a pull request that marks a criterion `automated` finds the tests that cite it, and checks that they test what it says.

## From start to done

- Write the spec before or with the code, and review it like code.
- Change the folder with the code until a test, or a recorded check by hand that says how, covers every criterion.
- The pull request that finishes the change sets the last `Test:` lines, moves the folder with `git mv` to `done/`, updates links to it in the tree, and adds the line `Implemented YYYY-MM-DD; not maintained: the code and its tests are current.` under the spec's title, dated the day that pull request is written.
- A folder without a spec moves to `done/` with the pull request that finishes its change, with no `Implemented` line.
- Never edit a folder in `done/` apart from typos and links; a later change starts a new folder.

## Rules for everything here

- Never commit notes that quote private or unpublished sources; rewrite their findings in your own words ([ADR 4](../docs/adr/0004-vendor-neutrality.md)).
- An ADR or a reference page never links here: it states what it rests on in its own words, since folders here move.
- A commit message links here only at a fixed commit, for the same reason.
