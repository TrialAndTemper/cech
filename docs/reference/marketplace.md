# A marketplace

What `cech build` reads in a marketplace, CECH or an extension, and the rules it holds the marketplace to ([ADR 12](../adr/0012-categories-and-names.md)).
[Add a plugin](../guides/add-a-plugin.md) walks through adding a plugin, and [Start an extension marketplace](../guides/start-an-extension-marketplace.md) through starting an extension.

## Layout

Each plugin lives in `plugins/<category>/<name>/`, with its skill in `skills/<name>/SKILL.md` and its manifest in `.claude-plugin/plugin.json`.
The plugin folder, the skill folder, the manifest's `name` and the skill's `name` are the same.
`cech build` rejects, and names, a manifest or skill `name` that differs from its folder, and a plugin whose name another plugin already has, in any category.

## The data file

`data/marketplace.toml` describes the marketplace ([ADR 17](../adr/0017-repository-data-and-state.md) item 7).

| Key | Required | Holds |
| --- | --- | --- |
| `namespace` | yes | The catalogue's name outside a release, and the prefix of every plugin name in an extension; a name that does not end in a version such as `-1-4-0` or `-1-4-0-rc-1` |
| `description` | yes | The catalogue's description |
| `owner.name`, `owner.email` | `name` only | The catalogue's owner |
| `cech` | in an extension only | The CECH release the extension builds on, as `X.Y.Z` or `X.Y.Z-rc.N`; the build does not check that the release exists |
| `categories` | no; an extension only | The categories it adds: `[[categories]]` tables with `name` and `holds` |
| `roles` | no | The roles it defines: `[[roles]]` tables with `name`, `means` and an optional `many`, a bool |
| `terms.rules`, `terms.names` | no; an extension only | Paths from the repository root to its own term rule and name files; each must name a file that exists |

- A file without `cech` is CECH's own: its namespace is `cech`, and it has no `categories` or `terms`.
- An extension's namespace is not `cech` and does not start with `cech-`.
- Each role has a `name` following the name rules, not starting with `cech-`, and in an extension starting with `<namespace>-`; no role is defined twice, and each has a `means`.
- The build rejects, and names, an unknown, misplaced, missing or invalid key.

## Names

A plugin, skill, category, role or namespace name:

- uses only `a-z`, `0-9` and `-`;
- starts with a letter, does not end with `-`, and has no `--`;
- has at most 64 characters.

Such a name is valid in both harnesses and in Agent Skills.
`cech build` rejects, and names, a category or plugin folder whose name breaks these rules.
A plugin name is unique in the marketplace: `cech build` rejects two plugins with the same name, even in different categories.

## Categories

CECH's categories are built into the `cech` CLI, from `cli/internal/marketplace/categories.toml`:

| Category | Holds |
| --- | --- |
| `practice` | Tool-neutral engineering rules (testing, coding, config, logging, dependencies, containers, infrastructure as code) |
| `writing` | Prose, docs, decision records, changelogs, commit messages |
| `agent` | How agents work in a repository (instruction files, task records, estimates, change specs) |
| `workflow` | Multi-step flows that move a change through stages |
| `lang` | Programming and query languages and their runtimes, such as Go, SQL dialects or the JVM |
| `framework` | Libraries and frameworks |
| `tool` | One product each that a project installs or runs, such as a command-line tool, a database or a message broker |
| `platform` | Hosted services: forges, trackers, clouds, observability |
| `meta` | Authoring and testing CECH skills |

Adding a category is a reviewed change to that file.
Removing or merging one is a breaking change of the CLI, since an extension or a plugin may use it ([ADR 24](../adr/0024-what-a-version-change-means.md)).

An extension may add categories of its own in its data file; each has a `name` following the name rules, not one of CECH's, and a `holds`.

## Release builds

`cech build --release V` builds a catalogue release ([ADR 14](../adr/0014-releases-and-versions.md)).

- `V` is `X.Y.Z` or `X.Y.Z-rc.N`, such as `0.2.0` or `0.2.0-rc.1`: each part decimal with no leading zeros, and `N` from 1.
- The catalogue is named `<namespace>-V` with each `.` turned into `-`, such as `cech-0-2-0-rc-1`, and has no `version`.
- Every `plugin.json` gets `V` as its `version`.
- An extension's final release must build on a final CECH release: with a `V` that has no `-rc.N`, the build fails when the `cech` key names a pre-release.

Without `--release`, the catalogue is named after the namespace and every `plugin.json` has the `version` `0.0.0-dev`.

The source repository reserves `vX.Y.Z` and `vX.Y.Z-rc.N` names for catalogue release tags.
Keep branches out of both forms even before the tags exist.
A branch sharing a release tag's name can cause Claude Code to load the branch's catalogue.

## A private extension

A private extension stays on authenticated git ([ADR 22](../adr/0022-two-install-paths.md) item 8).
For copies made with a skill installer from a private source:

- do not share them through a skills.sh pack: its docs call a pack "unlisted, not access-controlled", so anyone with its link can install it;
- set `DISABLE_TELEMETRY=1` for every `npx skills` command, which otherwise can send source and skill names (checked in `skills` 1.7.4).

## Measuring CECH's skills

No CECH plugin, skill, hook or command sends telemetry ([ADR 28](../adr/0028-telemetry.md) item 1).
An organisation can measure CECH's skills, or an extension's, in its own harness telemetry, sent to an endpoint it chooses.
What follows was checked on 2026-11-18 against the [Claude Code monitoring docs](https://code.claude.com/docs/en/monitoring-usage), for Claude Code 2.1.324, and on 2026-11-26 against the [Codex advanced config docs](https://learn.chatgpt.com/docs/config-file/config-advanced), with Codex CLI 0.171.0 installed.
What each harness sends its vendor was checked on 2026-12-14 against the [Claude Code data usage docs](https://code.claude.com/docs/en/data-usage) and Codex CLI 0.171.0's source.

### Claude Code

- Telemetry is on with `CLAUDE_CODE_ENABLE_TELEMETRY=1` and an exporter, such as `OTEL_LOGS_EXPORTER=otlp` and `OTEL_METRICS_EXPORTER=otlp` with the `OTEL_EXPORTER_OTLP_*` endpoint settings.
- `OTEL_LOG_TOOL_DETAILS=1` names every skill, tool and plugin, CECH's included, and adds `skill.name` and `plugin.name` to the token and cost metrics, so use can be grouped by CECH skill.
- Without it, a third-party skill is logged as `custom_skill` on `claude_code.skill_activated` and as `third-party` on the token and cost metrics, and a third-party plugin as `third-party`.
- The `claude_code.skill_activated` event names the skill in `skill.name`, and `claude_code.plugin_loaded` names the plugin, its marketplace and, with `OTEL_LOG_TOOL_DETAILS=1`, its version.
- A CECH plugin's version is its catalogue release ([Release builds](#release-builds)), so `plugin.version` ties a change in a metric to a release.
- Apart from this export, Claude Code sends Anthropic usage metrics and, on a subscription, error reports by default; `DISABLE_TELEMETRY=1` turns off the metrics and its feature-flag fetching, and `DISABLE_ERROR_REPORTING=1` the error reports.
  `CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1` turns off both, and also auto-updates and `/feedback`; with it, the export still works.

### Codex

- Telemetry is on with an `[otel]` table in `config.toml` that names an exporter, `otlp-http` or `otlp-grpc`.
- The `skill.injected` metric counts the skills Codex adds to a run, by skill and status; Codex logs no event per skill load and no skill version.
- Apart from this export, Codex sends OpenAI metrics and analytics events by default, the events naming the skills and plugins a session uses, CECH's included; `[analytics] enabled = false` in `config.toml` turns them off and keeps the export, and no environment variable does.
