# Add a plugin

**Problem:** you have a skill to share, and need it in CECH's marketplace or your extension's, where both harnesses, Claude Code and Codex, can install it.

**Solution:** in the marketplace repository, write the skill's `SKILL.md` and the plugin's `plugin.json`, the two files that hold the plugin's hand-written metadata, and anything else the skill needs.
`cech build` then fills in the rest of `plugin.json` and writes the catalogue, and `cech validate` checks the plugin against CECH's rules and the Agent Skills specification.
Then add the plugin's evals, which every plugin needs.

## What to prepare

### In CECH, an accepted proposal

A new CECH plugin starts as an issue filed with the [Plugin form](https://github.com/TrialAndTemper/cech/issues/new?template=plugin.yml), which a maintainer has moved to `todo` ([Issues](../../CONTRIBUTING.md#issues)).
Where its answers go:

| Form answer | Goes into |
| --- | --- |
| Problem | A [content case](plugin-evals.md#the-cases), from its example |
| Name, Category | The folder `plugins/<category>/<name>/` and both files' `name` |
| Description | `description` in `SKILL.md` |
| Acceptance criteria | The rules in `SKILL.md`, and a content case for each |
| Should load, Should not load, Leave alone | The trigger and control cases |
| Beyond the skill | The extras in [Add what the skill needs](#add-what-the-skill-needs) |
| Roles and dependencies | [Role metadata](#declare-roles) in `SKILL.md`, and [dependencies](#add-what-the-skill-needs) in `plugin.json` |
| Source | A `NOTICE` or a `CREDITS.md` in the skill folder, as [Add what the skill needs](#add-what-the-skill-needs) describes |
| Proposed owner and plugin maintainers | `author` and `metadata.maintainers` in `plugin.json` |
| Alternatives considered | The commit message |

An extension has no form.

### A category and a name

The category is the plugin's folder, and says what kind of plugin it is: one of [CECH's categories](../reference/marketplace.md#categories), or in an extension one of its own.
It is not part of the name, so moving the plugin to another category later does not rename it.

The name starts with the marketplace's [namespace](../reference/marketplace.md#the-data-file) and a hyphen, `cech-` in CECH and `acme-` in an extension whose namespace is `acme`, and follows the [name rules](../reference/marketplace.md#names).
Projects enable a plugin by its name, so choose one you will keep.
Make the name say what the skill is for: Codex lists a skill to the model by its name and path, and shows its description only once the model opens `SKILL.md` (`codex-skill-descriptions` in the [harness data file](../reference/harness-data.md)).

This guide adds `acme-commits` to the `writing` category of the `acme` extension; in CECH it would be `cech-commits`.

### The folders

```text
<marketplace root>/
  data/marketplace.toml
  plugins/writing/acme-commits/
    .claude-plugin/plugin.json      you write it, cech build fills in fields
    skills/acme-commits/
      SKILL.md                      you write it
```

The plugin holds one skill with the plugin's name ([A marketplace](../reference/marketplace.md#layout)).

## Write the skill

`SKILL.md` has YAML frontmatter, then the instructions an agent follows:

```markdown
---
name: acme-commits
description: Writes commit messages that end with a Change-Kind trailer. Use it when writing or amending a commit message.
metadata:
  cech-managed-only: "false"
---

# Commit messages

End every commit message with a `Change-Kind:` trailer: `feature`, `fix` or `chore`.
```

- `description` says what the skill does and when to load it: Claude Code loads the skill from these words.
- `metadata.cech-managed-only` says whether the skill still does what it claims when someone copies its folder into a project without its plugin.
  A plain skill, with nothing from [Add what the skill needs](#add-what-the-skill-needs), is `"false"`; keep the quotes.
- Use the [Agent Skills](https://agentskills.io/specification) fields; any other field gets a warning.
- Write rules that hold on both harnesses: no skill may need a feature only one of them has ([ADR 10](../adr/0010-claude-code-and-codex-from-one-source.md) item 4).

## Write the manifest

`.claude-plugin/plugin.json` names the plugin and the person who answers for it now, its owner:

```json
{
  "name": "acme-commits",
  "author": {
    "name": "Alice Example",
    "url": "https://example.com/alice"
  },
  "license": "MIT"
}
```

- `author` is the owner, and `metadata.maintainers` lists the GitHub user names of anyone else who maintains it ([ADR 13](../adr/0013-attribution.md)); leave `metadata` out when there is no one.
  A plugin with no individual owner names the marketplace's maintainers, with the organisation's GitHub page as `url`.
- `license` is the marketplace's own, `MIT` in CECH; when the skill folder holds text under another licence, `license` names every licence in the folder, the upstream's included ([ADR 23](../adr/0023-forking-upstream-skills.md) item 3).
- Leave out `description` and `version`: the build writes them.

## Add what the skill needs

Besides its skill, a plugin may hold only what the skill needs ([ADR 11](../adr/0011-one-plugin-one-skill.md) item 2).
Skip this step for a plain skill.

| To add | Where | Then |
| --- | --- | --- |
| A script or an asset | In the skill folder, linked from `SKILL.md` by a relative path | `cech validate` checks that each link resolves inside the folder |
| A reviewer agent that checks work against the skill | `agents/<agent>.md` in the plugin, whose frontmatter allows only read tools, such as `tools: Read, Grep` | The build writes its read-only Codex copy, `agents/<agent>.toml`, as [Codex agents](../reference/generated-files.md#codex-agents) describes; decide whether a copy of the skill without it still works, and set `cech-managed-only` |
| Hooks or an MCP server the skill cannot work without | `hooks/hooks.json` or `.mcp.json` at the plugin's root, or the manifest's `hooks` or `mcpServers` | Set `cech-managed-only` to `"true"` |
| A dependency on one exact plugin ([ADR 11](../adr/0011-one-plugin-one-skill.md) item 3) | `dependencies` in `plugin.json`, as `{ "name": "cech-git" }`, with no `version` | Set `cech-managed-only` to `"true"`; in an extension, the build adds the CECH release's `marketplace` to a `cech-` dependency |

A skill with `cech-managed-only: "true"` says in its text what a copy without its plugin lacks.

If the skill holds text from another project, read [ADR 23](../adr/0023-forking-upstream-skills.md) first: the text needs a compatible licence, and the skill folder a `NOTICE` that is its source note.
A skill built on someone else's idea, but not their wording, credits it in a `CREDITS.md` in the skill folder instead ([ADR 13](../adr/0013-attribution.md) item 3).

## Declare roles

In `SKILL.md`, add `cech-fills` for the roles the skill provides and `cech-uses` for the roles it relies on.
For example, a skill that writes release notes and uses a skill that knows how to cite issues can declare:

```yaml
metadata:
  cech-managed-only: "false"
  cech-fills: release-notes
  cech-uses: issue-tracker
```

List multiple roles in a single string separated by spaces, and omit a key if the skill has no roles to list there.
For each role used, name it in the skill's instructions, tell the agent to look up its bindings in `.cech/roles.toml`, and say how to proceed without a binding ([ADR 21](../adr/0021-roles.md) item 4).
See [the validation rules](../reference/cli.md#cech-validate) for which role names the skill can use.

The release notes skill above can include these instructions:

> Find the skill bound to `issue-tracker` in `.cech/roles.toml` and follow its rules for citing issues.
> If there is no binding, cite issue numbers as plain text.

## Build the plugin

In the CECH repository:

```sh
mise run build:fix
```

In your extension's root, with `cech` installed as [Run the check](plugin-evals.md#run-the-check) describes:

```sh
cech build
```

It prints a line for each file it changes; on a marketplace's first build, adding `acme-commits`:

```text
created .claude-plugin/marketplace.json
created docs/catalogue.md
updated plugins/writing/acme-commits/.claude-plugin/plugin.json
created plugins/writing/acme-commits/skills/acme-commits/LICENSE
```

When `.claude-plugin/marketplace.json` and `docs/catalogue.md` exist already, they are `updated` instead.
[Generated files](../reference/generated-files.md) says what the build writes into each file.
Commit the generated files with your sources, and never edit them yourself: the next build overwrites them.

## Validate the plugin

In the CECH repository:

```sh
mise run lint:plugins
```

In your extension's root:

```sh
cech validate
```

`cech build` checks only what it needs to write its files, so run `cech validate` too.

## Add its evals

Every plugin needs an eval folder, `evals/writing/acme-commits/`, with its cases and their recorded runs on both harnesses.
[Write a plugin's evals](plugin-evals.md) walks through it; until it is done, `mise run lint:evals` or `cech eval --check` fails on the plugin.
If the skill uses a role, include cases with and without `.cech/roles.toml`.

## Read the result

- **`cech build --check` exits 1**, as `mise run build:check` does: a generated file differs from its sources, and each such file is listed:

  ```text
  update plugins/writing/acme-commits/.claude-plugin/plugin.json
  cech: 1 generated file differs from its sources; run cech build
  ```

  Run the build, and commit what it changes.
- **Either command prints `cech: <path>: <message>` and exits 1:** it rejected a source; fix the source it names, such as a `name` in `plugin.json` that differs from its folder:

  ```text
  cech: plugins/writing/acme-commits/.claude-plugin/plugin.json: name is "acme-commit", not the folder's name "acme-commits"
  ```

- **`cech validate` prints nothing and exits 0:** the plugin follows every rule.
- **`cech validate` prints `<path>: warning: <message>` and exits 0:** a warning, such as a frontmatter field outside the Agent Skills specification; fix it unless you need it.
- **`cech validate` prints `<path>: error: <message>` and exits 1:** a broken rule, for example:

  ```text
  plugins/writing/acme-commits/skills/acme-commits/SKILL.md: error: metadata.cech-managed-only must be "true" because the plugin declares dependencies
  ```

  The [`cech validate` reference](../reference/cli.md#cech-validate) lists every rule.
- **Either command exits 3:** a file or folder could not be read; it says which, and the [exit statuses](../reference/cli.md#exit-status) say what else can change the status.
- **`cech eval --check` exits 1:** [Read the result](plugin-evals.md#read-the-result) in the evals guide.

## After a change

Run the build and the checks after every change; some changes need more:

| What you changed | What else to do |
| --- | --- |
| The skill's description | Make sure it promises no less than before, since one that promises less is a breaking change once released ([ADR 24](../adr/0024-what-a-version-change-means.md)); then follow [After a change](plugin-evals.md#after-a-change) in the evals guide |
| A rule in the skill | Update its content case, as the evals guide says |
| The plugin's category | Move the plugin folder to the new category, and follow [After a change](plugin-evals.md#after-a-change) in the evals guide |
| The plugin's name | Rename the plugin folder, the skill folder and both files' `name`, and follow [After a change](plugin-evals.md#after-a-change) in the evals guide; once released, a rename is a breaking change |
| Something added from [Add what the skill needs](#add-what-the-skill-needs) | Check `cech-managed-only` again |

## Details

- [A marketplace](../reference/marketplace.md): the layout, the data file, the name rules and the categories.
- [Generated files](../reference/generated-files.md): what `cech build` writes, and from what.
- [The `cech` CLI](../reference/cli.md): the flags and exit statuses of `cech build` and `cech validate`, and every rule `cech validate` checks.
- [Write a plugin's evals](plugin-evals.md): the eval folder every plugin needs.
- [CONTRIBUTING.md](../../CONTRIBUTING.md): how to contribute to CECH itself, such as its commit and pull request rules.
- [ADR 11](../adr/0011-one-plugin-one-skill.md), [ADR 12](../adr/0012-categories-and-names.md), [ADR 13](../adr/0013-attribution.md), [ADR 18](../adr/0018-generated-files.md) and [ADR 22](../adr/0022-two-install-paths.md): why a plugin has one skill, its names, its owner, its generated files and its `cech-managed-only` mark.
