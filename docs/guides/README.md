# Guides

Each guide walks a user through one job with CECH: the user's problem, what to prepare, what to run, what the result means and what to do after a later change ([ADR 2](../adr/0002-where-each-kind-of-text-lives.md) item 6).
A guide covers only what exists, and links to the [reference](../reference/README.md) for every detail.
The reason behind each choice is in the [ADRs](../adr/README.md).

A change to behaviour that a guide describes updates the guide in the same commit.

## Pages

- [Write a plugin's evals](plugin-evals.md): the fixture project, routing rows, cases and recordings that show a skill works on both harnesses, and the check that runs on them.

## Writing a guide

Start from these sections, and add or drop one where the job needs it:

```markdown
# <The job, as an imperative: "Write a plugin's evals">

**Problem:** <what the user needs, in one sentence.>

**Solution:** <what they do, and what CECH then does for them, in two to four sentences.>

## What to prepare
## <What to run>
## Read the result
## After a change
## Details
```

- Link to the reference for every rule; do not copy it.
- Use invented examples, such as `acme`, and check each example against the code.
- Add the guide to the list above.
