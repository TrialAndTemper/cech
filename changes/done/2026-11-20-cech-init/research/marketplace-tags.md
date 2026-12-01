# Marketplace tag probes

Checked on 2026-11-26 on macOS with Claude Code 2.1.309 and Codex CLI 0.171.0.

A local Git fixture held a catalogue named `acme-1-0-0` on both revisions.
The `v1.0.0` tag listed a single tagged plugin.
The later commit at the tip of `main` listed a different plugin.
Both harnesses ran with fresh homes and trusted project fixtures.
An example.com HTTPS Git URL mapped to the fixture with Git's `url.insteadOf` setting.

- Claude Code reconciled the entry from `.claude/settings.json` when the trusted project's interactive session started.
  With `ref = v1.0.0` in the source object, the cached catalogue and `claude plugin list --available --json` showed only the tagged plugin.
  A fresh home and the same project declaration without `ref` selected the plugin from `main`.
  No prompt was sent.
  As a control for the settings shape, `claude plugin marketplace add --scope project <URL>#v1.0.0` wrote the Git source with that tag to the project settings.
- Codex loaded the Git source from `.codex/config.toml` when `codex plugin marketplace upgrade acme-1-0-0` ran in the project.
  `codex plugin list` showed only the tagged plugin with `ref`, and only the other plugin in the fresh home without `ref`.
  On 0.171.0 the first upgrade cached the explicitly disabled plugin and listed it as `installed, disabled`.

The unattended Codex probe is `mise run probes -- codex-project-marketplace-tag`.
The harness data file records the steps for Claude Code and the documented keys for each harness.

## When a branch has the tag's name

The initial check proved that both harnesses can select a tag whose name is unique.
A second check on the same versions tested whether the documented settings guarantee exact selection when a branch has the same name.

1. Add a branch named `v1.0.0` at the tip of `main` with `git branch v1.0.0 main`.
   Keep the tag at its original commit.
2. Repeat each harness's project probe in a clean home with the generated settings and `ref` set to `v1.0.0`.
3. Repeat in another clean home with `ref` set to `refs/tags/v1.0.0`.

| Harness | `v1.0.0` | `refs/tags/v1.0.0` |
| --- | --- | --- |
| Claude Code 2.1.309 | Loaded the branch's catalogue | Git reported `Remote branch refs/tags/v1.0.0 not found in upstream origin` and the marketplace was unavailable |
| Codex CLI 0.171.0 | Loaded the tag's catalogue | Loaded the tag's catalogue |

The source repository reserves catalogue release tag names for tags throughout the lifetime of the repository.
Both harnesses select the tagged catalogue when that rule holds.
`cech init` rejects a selected tag if the source already advertises a branch with the same name.
The collision result is why the names stay reserved for tags after projects pin a release.
