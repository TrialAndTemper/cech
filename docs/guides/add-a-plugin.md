# Add a plugin

**Problem:** you have a skill to share, and need it in CECH's marketplace or your extension's, where both harnesses, Claude Code and Codex, can install it.

**Solution:** in the marketplace repository, write the skill's `SKILL.md` and the plugin's `plugin.json`, the only two files you write yourself; `cech build` generates the rest.
`cech build` then fills in the rest of `plugin.json` and writes the catalogue, and `cech validate` checks the plugin against CECH's rules and the Agent Skills specification.
Add the plugin's evals, and every gate passes.

## What to prepare

### In CECH, an accepted proposal

A new CECH plugin starts as an issue filed with the [Plugin form](https://github.com/TrialAndTemper/cech/issues/new?template=plugin.yml), which a maintainer has moved to `todo` ([Issues](../../CONTRIBUTING.md#issues)).
Most of its answers go into a file:

| Form answer | Goes into |
| --- | --- |
| Name, Category | The folder `plugins/<category>/<name>/` and both files' `name` |
| Description | `description` in `SKILL.md` |
| Acceptance criteria | The rules in `SKILL.md`, and a content case for each |
| Should load, Should not load, Leave alone | The trigger and control cases |
| Beyond the skill | The extras in [Add what the skill needs](#add-what-the-skill-needs) |
| Proposed owner and plugin maintainers | `author` and `metadata.maintainers` in `plugin.json` |
| Alternatives considered | The commit message |

An extension has no form; start from your own design.

### A category and a name

The category is the plugin's folder, and says what kind of plugin it is: one of [CECH's categories](../reference/marketplace.md#categories), or in an extension one of its own.
It is not part of the name, so moving the plugin to another category later does not rename it.

The name starts with the marketplace's namespace and a hyphen, `cech-` in CECH and `acme-` in an extension whose namespace is `acme`, and follows the [name rules](../reference/marketplace.md#names).
No other plugin in the marketplace has it, in any category.
Projects enable a plugin by its name, so choose one you will keep.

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
`plugin.json` goes in `.claude-plugin/`, never at the plugin's root.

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

- `description` says what the skill does and when to load it: an agent loads the skill from these words, and the build copies them into `plugin.json` and the catalogue.
  Write it here only.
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
    "url": "https://github.com/alice-example"
  },
  "license": "MIT",
  "metadata": {
    "maintainers": ["bob-example"]
  }
}
```

- `author` is the owner, and `metadata.maintainers` lists the GitHub user names of anyone else who maintains it ([ADR 13](../adr/0013-attribution.md)); leave `metadata` out when there is no one.
  A plugin with no individual owner names the marketplace's maintainers.
- `license` is the marketplace's own, `MIT` in CECH.
- Leave out `description` and `version`: the build writes them.

## Add what the skill needs

Besides its skill, a plugin may hold only what the skill needs ([ADR 11](../adr/0011-one-plugin-one-skill.md) item 2).
Skip this step for a plain skill.

| To add | Where | Then |
| --- | --- | --- |
| A script or an asset | In the skill folder, linked from `SKILL.md` by a relative path | `cech validate` checks that each link resolves inside the folder |
| A read-only reviewer agent that checks work against the skill | `agents/<agent>.md` in the plugin | The build writes its Codex copy, `agents/<agent>.toml`; decide whether a copy of the skill without it still works, and set `cech-managed-only` |
| Hooks or an MCP server the skill cannot work without | `hooks/hooks.json` or `.mcp.json` at the plugin's root, or the manifest's `hooks` or `mcpServers` | Say in `SKILL.md` why the skill needs them, and set `cech-managed-only` to `"true"` |
| A dependency on one exact plugin | `dependencies` in `plugin.json`, as `{ "name": "cech-git" }`, with no `version` | Set `cech-managed-only` to `"true"`; in an extension, the build adds the CECH release's `marketplace` to a `cech-` dependency |

A skill with `cech-managed-only: "true"` says in its text what a copy without its plugin lacks.
If the skill holds text from another project, read [ADR 23](../adr/0023-forking-upstream-skills.md) first: the text needs a compatible licence and a `NOTICE` in the skill folder.

## Build the plugin

In the CECH repository:

```sh
mise run build:fix
```

In your extension's root, with `cech` installed as [Run the check](plugin-evals.md#run-the-check) describes:

```sh
cech build
```

It prints a line for each file it changes:

```text
created .claude-plugin/marketplace.json
created docs/catalogue.md
updated plugins/writing/acme-commits/.claude-plugin/plugin.json
created plugins/writing/acme-commits/skills/acme-commits/LICENSE
```

`plugin.json` now has the `description` from `SKILL.md` and the `version` `0.0.0-dev`, the catalogue lists the plugin, and the skill folder has a copy of the root `LICENSE` ([Generated files](../reference/generated-files.md)).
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

`cech build` checks only what it needs to write its files; run `cech validate` too, since only it checks the name's prefix, the category and `cech-managed-only`.

## Add its evals

Every plugin needs an eval folder, `evals/writing/acme-commits/`, with at least eight cases and their recorded runs on both harnesses.
[Write a plugin's evals](plugin-evals.md) walks through it; until it is done, `mise run lint:evals` or `cech eval --check` fails on the plugin.

## Read the result

In CECH, `mise run check` runs every gate, these included.

- **`cech build --check` exits 1**, as `mise run build:check` does: a generated file differs from its sources, and each such file is listed:

  ```text
  update plugins/writing/acme-commits/.claude-plugin/plugin.json
  cech: 1 generated file differs from its sources; run cech build
  ```

  Run the build, and commit what it changes.
- **`cech build` exits 1 with an error:** it rejected a source, and names it, such as a `name` that differs from its folder:

  ```text
  cech: plugins/writing/commits/.claude-plugin/plugin.json: name is "acme-commits", not the folder's name "commits"
  ```

- **`cech validate` prints nothing and exits 0:** the plugin follows every rule.
- **`cech validate` prints `<path>: warning: <message>` and exits 0:** a warning, such as a frontmatter field outside the Agent Skills specification; fix it unless you need the field.
- **`cech validate` prints `<path>: error: <message>` and exits 1:** a broken rule, for example:

  ```text
  plugins/writing/acme-commits/skills/acme-commits/SKILL.md: error: metadata.cech-managed-only must be "true" because the plugin declares dependencies
  ```

  The [`cech validate` reference](../reference/cli.md#cech-validate) lists every rule.
- **Either command exits 3:** a file or folder could not be read; it says which.
- **`cech eval --check` exits 1:** [Read the result](plugin-evals.md#read-the-result) in the evals guide.

## After a change

Run the build and the checks after every change; some changes need more:

| What you changed | What else to do |
| --- | --- |
| The skill's description | Make sure it promises no less than before, since a description that does is a breaking change once released ([ADR 24](../adr/0024-what-a-version-change-means.md)); then follow [After a change](plugin-evals.md#after-a-change) in the evals guide |
| A rule in the skill | Update its content case, as the evals guide says |
| The plugin's category | Move the plugin folder and its eval folder to the new category; the name stays |
| The plugin's name | Rename the plugin folder, the skill folder, both files' `name` and the eval folder; once released, a rename is a breaking change, since projects enable the plugin by name |
| Something added from [Add what the skill needs](#add-what-the-skill-needs) | Check `cech-managed-only` again |
| The owner or maintainers | Edit `author` or `metadata.maintainers` in `plugin.json` |

## Details

- [A marketplace](../reference/marketplace.md): the layout, the data file, the name rules and the categories.
- [Generated files](../reference/generated-files.md): what `cech build` writes, and from what.
- [The `cech` CLI](../reference/cli.md): the flags and exit statuses of `cech build` and `cech validate`, and every rule `cech validate` checks.
- [Write a plugin's evals](plugin-evals.md): the eval folder every plugin needs.
- [CONTRIBUTING.md](../../CONTRIBUTING.md): how to contribute to CECH itself, such as its commit and pull request rules.
- [ADR 11](../adr/0011-one-plugin-one-skill.md), [ADR 12](../adr/0012-categories-and-names.md), [ADR 13](../adr/0013-attribution.md), [ADR 18](../adr/0018-generated-files.md) and [ADR 22](../adr/0022-two-install-paths.md): why a plugin has one skill, its names, its owner, its generated files and its `cech-managed-only` mark.
