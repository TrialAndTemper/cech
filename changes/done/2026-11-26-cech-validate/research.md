# Sources for the offline validator

## Agent Skills

Checked the published specification and its source on 2026-11-26 at revision `83021e2be457a9b6679148719c1f6074f0ad975e`.
The site has no numbered specification release, so the built-in field list uses the source revision.
[Published specification](https://agentskills.io/specification) · [Pinned source](https://github.com/agentskills/agentskills/blob/83021e2be457a9b6679148719c1f6074f0ad975e/docs/specification.mdx)

The CECH loader already enforces a name form within the spec's permitted characters and matches the name to the folder.
The validator checks frontmatter types, description and compatibility character limits, Markdown instructions, portable links, and the recommendations about length and reference depth.
Recommendations about wording, a short licence name and script quality have no mechanical threshold in the pinned text.
CommonMark supplies the link syntax, including link definitions, escaping and code examples.
Link targets are checked within the copied skill because the standalone path ships that folder as a unit (ADR 22).
The advice to keep file references one level deep from `SKILL.md` concerns reference files an agent reads on demand, so the depth check follows only links between Markdown files.
An image or other asset linked from a reference file is not a deeper reference, and warning on it would flag ordinary diagrams in reference files.

## Reference validator

Checked the `skills-ref` directory at the same revision first.
The package declares version 0.1.0 and Apache-2.0, with Python 3.11 or later, Hatchling to build it, and Click and StrictYAML dependencies.
The commit is an exact source pin, and its Python toolchain and dependencies would need their own pins for reproducible installs.
The upstream README describes it as a demonstration.
[Source pin](https://github.com/agentskills/agentskills/tree/83021e2be457a9b6679148719c1f6074f0ad975e/skills-ref) · [Licence](https://github.com/agentskills/agentskills/blob/83021e2be457a9b6679148719c1f6074f0ad975e/skills-ref/LICENSE) · [Toolchain](https://github.com/agentskills/agentskills/blob/83021e2be457a9b6679148719c1f6074f0ad975e/skills-ref/pyproject.toml)

The reference validator treats extra fields as errors and checks a subset of frontmatter constraints.
It does not check links, reference depth, the line recommendation, or CECH's rules.
Using it would still require parsing and validating the files in Go, translating its findings, and shipping or installing a Python runtime for the CLI (ADR 15 items 1 and 7).
The CECH implementation uses the existing frontmatter parser and Goldmark 1.8.7, an MIT-licensed Go dependency for parsing CommonMark link destinations.
It incorporates no validator code from upstream.
[Reference validator source](https://github.com/agentskills/agentskills/blob/83021e2be457a9b6679148719c1f6074f0ad975e/skills-ref/src/skills_ref/validator.py) · [Goldmark licence](https://github.com/yuin/goldmark/blob/v1.8.7/LICENSE)

## Plugins and harness evidence

Read the Claude Code manifest and dependency references on 2026-11-26 against Claude Code 2.1.332, the latest release then, published on 2026-11-25.
They place the manifest at `.claude-plugin/plugin.json`, with hooks and MCP declarations in `hooks` and `mcpServers`, or in the default files `hooks/hooks.json` and `.mcp.json` under the plugin root.
The dependency reference describes string and object entries.
CECH's requirement for a name object on CECH dependencies and the generated catalogue name follow ADR 20 and ADR 18.
[Manifest reference](https://code.claude.com/docs/en/plugins/manifest-reference) · [Dependencies](https://code.claude.com/docs/en/plugins/dependencies) · [Release](https://github.com/anthropics/claude-code/releases/tag/v2.1.332)

Read the Codex plugin packaging docs on 2026-11-26 and ran the probe with Codex CLI 0.171.0 on the same day.
The docs distinguish the root Agent Plugins manifest from compatibility manifests.
With two locally installed Claude-shaped plugins, adding that root manifest to one kept both skills in the prompt but suppressed that plugin's hook from the app-server inventory.
The unattended probe `codex-root-plugin-manifest` in the harness data file repeats the comparison with isolated state, no model call and no hook execution.
It passed again with Codex CLI 0.172.0 on 2026-12-03.
[Codex packaging docs](https://developers.openai.com/plugins/build/plugins)
