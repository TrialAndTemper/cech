# Guides

Each guide walks you through one job with CECH's files and commands, such as writing a plugin's evals, from the problem to the result ([ADR 2](../adr/0002-where-each-kind-of-text-lives.md) item 6).
A guide gives the steps, the [reference](../reference/README.md) gives every rule they rely on, and the [ADRs](../adr/README.md) give the reasons.
How to contribute to CECH itself, such as its gates and commit rules, is in [CONTRIBUTING.md](../../CONTRIBUTING.md).

A change to behaviour that a guide describes updates the guide in the same commit.

## Pages

### Get cech

- [Install cech](install-cech.md): download a release of the CLI for your system, check it against its checksum, and put it on your `PATH`.

### Start your own marketplace

- [Start an extension marketplace](start-an-extension-marketplace.md): the data file, the first plugin, the checks and the releases of a marketplace that builds on CECH.

### Add skills to a marketplace

These work the same in CECH and in an extension.

- [Add a plugin](add-a-plugin.md): the skill and manifest you write, the files `cech build` generates from them, and the checks a new plugin passes.
- [Write a plugin's evals](plugin-evals.md): the fixture project, routing rows, cases and recordings that show a skill works on both harnesses, and the check that runs on them.
- [Run the release check](release-check.md): the runs with a real model that show each new or changed skill works on both harnesses before a release, and the report they give.

### Maintain CECH

- [Release the CLI](release-the-cli.md): the host settings, the version, and the workflow that tags and publishes a release of `cech`.

## Writing a guide

Write a guide when a job takes several steps across more than one file or command.
A rule about one file or command goes on its reference page instead.

Start from this skeleton, which [Write a plugin's evals](plugin-evals.md) follows:

```markdown
# <The job, as an imperative, such as "Write a plugin's evals">

**Problem:** <what the user needs, in one sentence.>

**Solution:** <what they do, and what CECH then does for them, in two to four sentences.>

## What to prepare

<The files and set-up the job needs, with a small example of each.>

## <A step, as an imperative, such as "Run the check"; one section per step>

<What to do, with the commands in a fenced block.>

## Read the result

<Each outcome the user can see, such as an exit status or a message, and what to do next.>

## After a change

<Each later change that means repeating a step, and which step.>

## Details

<Links to the reference pages and ADRs the job relies on, one line each.>
```

Keep every section, and leave one out only when the job has nothing for it.

- Describe only what exists: a command or file that is not built yet stays out.
- Link to the reference for every rule; do not copy it, and do not link into `changes/`, since its folders move.
- Use invented examples, such as `acme`, and run each command and example before you commit.
- Name the file in lower-case words joined by `-`, such as `plugin-evals.md`.
- Add the guide to its group in the list above, in the order of the work, and link to it from the reference page it relies on most.
