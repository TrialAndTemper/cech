# Start an extension marketplace

**Problem:** your organisation wants agent skills of its own next to CECH's, and needs them in a marketplace it controls without forking CECH.

**Solution:** make an extension: a marketplace in your own repository with CECH's layout, whose data file names the CECH release it builds on ([ADR 20](../adr/0020-the-extension-model.md)).
`cech build` writes its catalogue and fills in each dependency on a CECH plugin, and `cech validate` and `cech eval --check` hold it to the same rules as CECH.
You then release it with tags of your own, each built on one CECH release.

## What to prepare

### A repository and `cech`

Make an empty git repository for the extension, public or private, and install the `cech` CLI as [Run the check](plugin-evals.md#run-the-check) describes.

### A namespace

The namespace names your catalogue and starts every plugin and role name in it, as `acme-` for the namespace `acme` that this guide uses.
It follows the [name rules](../reference/marketplace.md#names) and those for a namespace in [The data file](../reference/marketplace.md#the-data-file).
CECH keeps no registry of namespaces, so pick one that names your organisation ([ADR 12](../adr/0012-categories-and-names.md) item 4); renaming it later renames every plugin.

### The CECH release

Pick the one CECH release your extension builds on, such as `0.1.0` for the tag `v0.1.0`; the data file names it ([ADR 8](../adr/0008-a-marketplace-you-extend-not-fork.md) item 6).
Pick a final release, without `-rc.N`, unless you are trying a pre-release: an extension's final release must build on a final CECH release ([Release builds](../reference/marketplace.md#release-builds)).
Nothing checks that the release exists, so make sure CECH has the tag.

CECH has no release and no plugins yet, so you can build and check an extension today but not yet build it on a CECH release.
Until CECH has one, the release `0.1.0`, the plugin `cech-prose` and the release's `docs/catalogue.md` in this guide show the shape to aim for.

### The layout

```text
<extension root>/
  data/marketplace.toml             you write it
  plugins/<category>/<plugin>/      one folder per plugin
  evals/<category>/<plugin>/        one folder per plugin
  checks/terms/                     optional; the term lists the data file names
  LICENSE                           optional
  .claude-plugin/marketplace.json   generated
  docs/catalogue.md                 generated
```

Your catalogue lists only your own plugins: you use a CECH plugin by depending on it, never by listing or copying it ([ADR 20](../adr/0020-the-extension-model.md) item 1).
`cech build` copies a root `LICENSE` into each skill folder, and without one writes no licence copies ([Licence copies](../reference/generated-files.md#licence-copies)).

## Write the data file

`data/marketplace.toml` holds the namespace, the CECH release in the `cech` key, the catalogue's description and its owner:

```toml
namespace = "acme"
description = "Acme's agent skills, built on CECH"
cech = "0.1.0"

[owner]
name = "Acme skill maintainers"
email = "skills@acme.example"
```

The `cech` key is what marks the file as an extension's.
[The data file](../reference/marketplace.md#the-data-file) lists every key and the rules for each.

### Add categories of your own

Each plugin sits in a category folder: one of [CECH's categories](../reference/marketplace.md#categories), or one you add:

```toml
[[categories]]
name = "brand"
holds = "Brand voice and visual identity"
```

### Roles and term lists

To define a role, add a `[[roles]]` table with its `name` and `means`.
Start the role name with your namespace and a hyphen.
`means` describes the job a skill does when it fills that role.

```toml
[[roles]]
name = "acme-tracker"
means = "Formats references to Acme issues"
```

Skills can [declare roles](add-a-plugin.md#declare-roles) from this vocabulary and from the CECH release your extension pins.
`cech validate` checks your extension's role names against its data file, offline.

The data file can also name term lists of your own:

```toml
[terms]
rules = ["checks/terms/rules.toml"]
names = ["checks/terms/names.txt"]
```

If you list these files, `cech build` requires them to exist.
Empty files are enough until the CLI supports scanning with these lists.

The lists are committed, so anyone who can read the repository can read them: keep your organisation's private names out of them.

## Build the empty marketplace

In the extension's root:

```sh
cech build
```

```text
created .claude-plugin/marketplace.json
created docs/catalogue.md
```

The catalogue is named after your namespace, and `docs/catalogue.md` lists CECH's categories and then yours.
`cech validate` and `cech eval --check` pass with no plugins; `cech eval --check` says it checked nothing.
Commit the data file and the generated files.

## Add your first plugin

Follow [Add a plugin](add-a-plugin.md): its examples are from the `acme` extension.

To build on a CECH plugin, depend on it by name in your plugin's `plugin.json`, and set `cech-managed-only` to `"true"`, as [Add what the skill needs](add-a-plugin.md#add-what-the-skill-needs) describes:

```json
"dependencies": [{ "name": "cech-prose" }]
```

The build adds the marketplace of the CECH release in the `cech` key, here `"marketplace": "cech-0-1-0"`.
No command checks that the CECH release has a plugin of that name, so check it in that release's `docs/catalogue.md`.

To replace a CECH skill, make a whole plugin of your own and have projects enable it instead ([ADR 20](../adr/0020-the-extension-model.md) item 2).
If it starts from the CECH skill's text, it is a fork with CECH as its upstream, and follows [ADR 23](../adr/0023-forking-upstream-skills.md).

Every plugin needs its evals: follow [Write a plugin's evals](plugin-evals.md).

## Run the checks

Run these after every change on a branch, in your CI as on your machine:

```sh
cech build --check
cech validate
cech eval --check
```

Each exits 0 when everything passes; [Exit status](../reference/cli.md#exit-status) lists the others.
Run them on branches, not tags: on a release commit, plain `cech build --check` fails, since the release build changed the catalogue and every `plugin.json`.

The version of `cech` you run, not the CECH release your extension builds on, decides the rules and CECH's categories the checks use ([ADR 20](../adr/0020-the-extension-model.md) item 5).
So in CI, install a fixed version, such as `@<commit>` in place of `@latest`, and move it on purpose.

## Release the extension

A release is a tag of your own on a release commit, under the rules [ADR 14](../adr/0014-releases-and-versions.md) sets for an extension (item 7) and with the names [Release builds](../reference/marketplace.md#release-builds) reserves.
ADR 14 expects a release workflow to make the tags (item 6), and `cech` makes none: until you have such a workflow, the steps below stand in for it, and you follow by hand each rule your host cannot enforce.

Start from a clean working tree, make the release commit on top of the remote's `main`, check it, and push only the tag:

```sh
test -z "$(git status --porcelain)" &&
git fetch origin &&
git switch --detach origin/main &&
cech build --release 0.1.0 &&
cech validate &&
cech eval --check &&
git commit -a -m "release 0.1.0" &&
git tag -a v0.1.0 -m "acme 0.1.0" &&
git push origin v0.1.0
```

Each step runs only when the one before it passed, so a failed check tags and pushes nothing.
Then return with `git switch main`, after `git reset --hard` if a step failed and left the release build's changes behind.

The release build names the catalogue `acme-0-1-0` and gives every plugin the version `0.1.0`.
`main` keeps the catalogue named `acme` and the version `0.0.0-dev`, so never merge the release commit into it.
Release `0.1.0-rc.1` first to try a release before its final tag.

## Keep a private extension private

- Host it on authenticated git: Claude Code, Codex and `cech` reach it with the machine's git credentials, and no committed file holds a token ([ADR 20](../adr/0020-the-extension-model.md) item 6).
- Run your own secret scanning: `cech` checks only the sources it manages.
- Follow [A private extension](../reference/marketplace.md#a-private-extension) for copies made with a skill installer such as `npx skills`.

## Read the result

- **`cech build` prints `cech: data/marketplace.toml: <message>` and exits 1:** it rejected the data file; fix the key it names, for example:

  ```text
  cech: data/marketplace.toml: categories[0].name "writing" is one of CECH's categories
  cech: data/marketplace.toml: terms.rules: "checks/terms/rules.toml" is not found
  ```

- **`cech build --release` refuses a final release:** the `cech` key names a pre-release, for example:

  ```text
  cech: data/marketplace.toml: cech is "0.1.0-rc.1", a pre-release, but final release 1.0.0 must build on a final CECH release
  ```

  Move to a final CECH release, or release a pre-release such as `1.0.0-rc.1`.
- **Any command says `data/marketplace.toml: not found`:** run it in the extension's root, or pass `-C` with that root.
- **Anything about a plugin or its evals:** [Read the result](add-a-plugin.md#read-the-result) in Add a plugin, and [Read the result](plugin-evals.md#read-the-result) in the evals guide.

## After a change

Run the checks after every change; some changes need more:

| What you changed | What else to do |
| --- | --- |
| The CECH release | Change the `cech` key, run `cech build`, and check that each CECH plugin you depend on is in the new release; release the extension, since each extension release builds on one CECH release ([ADR 20](../adr/0020-the-extension-model.md) item 4) |
| The `cech` version | Fix what the checks report: a newer CLI may hold your marketplace to newer rules, or add a CECH category with the name of one of yours, which you then rename in the data file, moving its plugin and eval folders |
| A plugin | Follow [After a change](add-a-plugin.md#after-a-change) in Add a plugin |

## Details

- [A marketplace](../reference/marketplace.md): the layout, the data file, the name rules, the categories, release builds and private extensions.
- [Generated files](../reference/generated-files.md): what `cech build` writes, and how it fills in a dependency on a CECH plugin.
- [The `cech` CLI](../reference/cli.md): the flags and exit statuses of `cech build`, `cech validate` and `cech eval`.
- [Add a plugin](add-a-plugin.md) and [Write a plugin's evals](plugin-evals.md): the plugins and evals your extension holds.
- [ADR 8](../adr/0008-a-marketplace-you-extend-not-fork.md) and [ADR 20](../adr/0020-the-extension-model.md): why you extend CECH rather than fork it, and how an extension builds on it.
- [ADR 14](../adr/0014-releases-and-versions.md): the release rules an extension follows.
