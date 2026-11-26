# 14. Releases and versions

- Status: accepted
- Date: 2026-10-28
- Deciders: Michał Bożek

## Context

CECH releases its plugins as one catalogue and ships layout rules with the CLI ([ADR 8](0008-a-marketplace-you-extend-not-fork.md) item 6).
Projects pin releases by tag, and the catalogue name carries the version ([ADR 12](0012-categories-and-names.md) item 5).
The build produces identical files across clones independently of their tags.

Checked on 2026-10-28 with Claude Code 2.1.312: `claude plugin validate --strict` fails on a `plugin.json` with no `version`, and passes with `0.0.0-dev` and with `0.1.0-rc.1`.

The [Claude Code plugin loading docs](https://code.claude.com/docs/en/plugins/loading), read the same day, say Claude Code uses a manifest's `version` to name a plugin's cache folder and to decide whether an update changes anything.
Only a plugin with no `version` in a git marketplace takes it from the commit, and a local directory marketplace always loads current files.

Claude Code 2.1.309 [preferred branches to matching tags](../reference/harness-data.md) on 2026-11-26.

## Decision

1. **Releases are cut from `main`.**
   A catalogue release gets its own commit, on top of a commit of `main` that passes the gates and holds the release's changelog entries.
   It changes only what a release build writes (item 3).
   Only the tag points to the release commit, so `main`'s catalogue keeps the namespace's name.
2. **Two kinds of release tag.**
   - Catalogue releases use `vX.Y.Z` or `vX.Y.Z-rc.N` (item 5) on their release commits.
   - CLI releases use `cli/vX.Y.Z` or `cli/vX.Y.Z-rc.N` on `main` with independent versions.

   The host blocks moving or deleting release tags.
   Only the release workflow can create catalogue tags (item 6).
   Every source repository, including extensions, reserves catalogue release tag names for tags throughout its lifetime, even before tags exist.
   CECH's host blocks creating `v[0-9]*` branches.
3. **A release build** names the catalogue after the namespace and the version, such as `cech-0-2-0-rc-1`, and writes the version into every `plugin.json`.
   Outside a release build, the catalogue keeps the namespace's name and every plugin has the same development version.
4. **One version for every plugin.**
   A plugin's `version` is generated, never written by hand, and there are no per-plugin versions or tags.
   Each plugin has its own changelog, made from the commits that change it, which says what changed in that plugin.
   A release's notes list the plugins that changed and link their changelogs; the version alone says nothing about what changed.
5. **Pre-releases.**
   `rc.N` is the only pre-release form; a final release is one without it.
   A command that picks a release by default skips pre-releases.
   A final extension release builds on a final CECH release.
6. **A release workflow creates catalogue tags.**
   It releases only a commit of `main`, at a version above every earlier catalogue release, makes the release commit with a release build, runs every gate and the private term tier ([ADR 4](0004-vendor-neutrality.md) item 4) on it, and pushes the tag only when all pass.
7. **Extensions** follow items 1 to 6 with their own namespace, tags, default branch and private term list, without CLI tags.
   On a host that cannot enforce them, a maintainer keeps to them by hand.

## Consequences

- An unchanged plugin still gets a new version with each release, and pinned projects fetch it again.
- A git marketplace that follows a branch shows Claude Code no new version, since every commit carries `0.0.0-dev`.
  Contributors try plugins from a local directory, and users try a release at its `-rc.N` tag.
- Each release is above the last, so an older line gets no patch release.

## Options considered

- **Fully qualified tags:** Claude Code 2.1.309 could not fetch `refs/tags/vX.Y.Z` on 2026-11-26.
- **One changelog for the whole catalogue:** it grows with every plugin, a project must search it for the few it enables, and a copy of one skill carries no history.
- **The build reads the version from git tags:** a shallow clone and a full clone would build different files.
- **The version in `data/marketplace.toml`:** a hand-written key that must stay off `main`, and can disagree with the tag.
- **A `cech release` command that commits and tags:** the CLI would write git history.
- **The release commit on `main`:** `main` would carry a release's name.
- **A development branch:** pinned projects see only tags, so it just adds merges.
- **Per-plugin versions and `<name>--vX.Y.Z` tags:** version bumps that no tool reads.
- **No `version` outside a release build:** strict validation fails on every pull request.
- **Tags pushed by hand and checked afterwards:** a tag that fails cannot be moved or deleted, and a project could pin it.
- **No pre-releases:** a release cannot be tried under its versioned name first.
- **One tag for the CLI and the catalogue:** a CLI fix would need a catalogue release, and Go needs `cli/` tags for the module in `cli/`.
