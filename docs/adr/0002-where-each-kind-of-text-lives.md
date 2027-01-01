# 2. Where each kind of text lives

- Status: accepted
- Date: 2026-11-08
- Deciders: Michał Bożek

## Context

[ADR 1](0001-record-architecture-decisions.md) item 2 keeps contributor rules and interface detail out of the ADRs, so they need homes of their own.
Users, scripts and extensions rely on the detail of CECH's files, commands and checks, and need a page that says what is true now.
A copy of what the code does can fall behind it, and agents follow whatever a document says, so a page that describes planned behaviour as if it existed misleads them.
A user doing one job, such as writing a plugin's evals, needs its steps on one short page, without reading the ADRs or every reference page.
A change also needs a place for its rules before the code exists, for its test plan, and for the research behind it, whether a person or an agent writes them.

## Decision

1. **How contributors work** is in `CONTRIBUTING.md`.
2. **What CECH does now** is in `docs/reference/`, in pages on the files, commands and checks that others rely on.
   A page describes only what exists, and changes in the same commit as the behaviour it describes.
   Where a page and the code disagree, the code and its tests are right, and the page is fixed.
3. **A change's working material** is in `changes/YYYY-MM-DD-short-title/`, written by people and agents alike.
   - A change to behaviour that a reference page describes edits that page, and the edit is its spec.
   - Any other rule a change adds, such as how a gate behaves or what a command not yet built must do, gets a spec in the folder, reviewed before or with the code.
   - A spec says what each rule does, not which test checks it; a test written for a rule names it.
   - The folder may hold briefs, research and spike results.
   - An ADR states each finding it rests on in one sentence, with its date and the versions checked; the steps and raw results stay in the research.
   - Once a test, or a recorded check by hand, covers every rule, the folder moves to `changes/done/`, where only typos and links change.
4. An ADR, a reference page or a guide never links into `changes/`, since its folders move; it states what it rests on in its own words.
5. Notes quoting private or unpublished sources stay out of git.
6. **How a user does one job** is in `docs/guides/`, in one short guide per job.
   A guide says the user's problem, what to prepare, what to run, what the result means and what to do after a later change.
   It links to the reference pages for every detail rather than repeating it.
   Like a reference page, it describes only what exists, and changes in the same commit as the behaviour it describes.

## Consequences

- A change to how contributors work, or to an interface's detail, leaves the ADRs alone.
- A reference page or a guide can fall behind the code; review asks for them with each change.
- Behaviour that is not built yet is found in `changes/`, not in `docs/`.
- A folder in `done/` may no longer match the code.

## Options considered

- **No reference, only code and finished specs:** users and extensions have nothing current to read, and the detail creeps back into the ADRs.
- **Steps for a job in the reference pages:** a page on one file or command cannot follow a job across several, and the steps bury the detail users look up.
- **Guides that repeat the detail:** two copies of each rule drift apart.
- **A reference generated from the code only:** rules written in prose, such as which changes stay compatible, have no home.
- **Planned behaviour in the reference, marked as such:** readers and agents take it for what exists.
- **A folder per change and a separate spec for each interface change:** each rule is written twice, and the copies drift.
- **Change folders in `docs/`:** finished specs that no longer match the code would sit beside the current documents.
- **A hidden folder for agents' material only:** people doing the same work by hand would not see it as theirs.
- **Folders by kind of note:** spreads one change over several places.
- **Specs that name their tests:** tests change while the rule stays, so the spec falls behind.
- **A gate that checks the citations:** costs more than it saves while folders are few.
- **Finished specs deleted:** the intent behind a changed test is lost.
- **Finished specs kept current:** needs repeated checks against the code; the reference holds what must stay current.
- **One merged system specification:** merging loses rules, and parallel changes clash.
