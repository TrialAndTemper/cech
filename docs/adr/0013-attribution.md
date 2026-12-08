# 13. Attribution

- Status: accepted
- Date: 2026-10-17
- Deciders: Michał Bożek

## Context

Each plugin needs a named person who answers for it, so that reviewers know whom to ask about it.
Credit for ideas follows [ADR 3](0003-licence-and-contributions.md).
If the same names are kept in several hand-written files, they drift.
CECH starts with one maintainer.

Checked on 2026-10-17 (Claude Code 2.1.302), and, where a line says so, on 2026-10-29 (Claude Code 2.1.312, Codex 0.165.0):

- `plugin.json` `author` is a single object with `name`, `email` and `url`; `claude plugin validate --strict` rejects an array or a string.
- An unknown top-level field such as `maintainer` or `maintainers` is a warning, so strict validation fails; still so on 2026-10-29.
- On 2026-10-29, strict validation passes a `plugin.json` whose `metadata` object holds an array of names, and both harnesses install and load that plugin.
  The [plugin manifest reference](https://code.claude.com/docs/en/plugins-reference), read on 2026-10-29, documents `metadata`, from Claude Code 2.1.222, as a free-form object that Claude Code does not read.
- A `metadata` map in `SKILL.md`, an [Agent Skills](https://agentskills.io/specification) field, passes too.

[GitHub docs](https://docs.github.com/en/repositories/managing-your-repositorys-settings-and-features/customizing-your-repository/about-code-owners), read on 2026-10-17: code owners must have write access to the repository, the last matching pattern wins, and GitHub reports invalid entries.
On 2026-11-26 the same page said that a user or team that does not exist or lacks write access is not assigned, so a path whose owners are all invalid has no code owner, and any user with write access can approve it.
On 2026-12-08 the [review request API](https://docs.github.com/en/rest/pulls/review-requests) refused a user who is not a collaborator, and the [workflow events page](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows) gave a workflow on a pull request from a fork a read-only token, unless it ran in the base repository's context with `pull_request_target`.

## Decision

1. **Owner.**
   `plugin.json` `author` names the plugin's owner: the person who answers for it now, not necessarily who wrote it first.
   They choose the name and whether to give an `email` ([ADR 3](0003-licence-and-contributions.md)).
   A plugin with no individual owner names the CECH maintainers, with the organisation's GitHub page as `url`.
2. **Further maintainers** go in `plugin.json` as `metadata.maintainers`: an array of GitHub user names.
   So the owner and the maintainers sit in one file, the plugin's manifest.
   There is no top-level `maintainer` or `maintainers` field, which strict validation rejects.
   The harness data file ([ADR 9](0009-native-harness-features-first.md) item 3) records that both harnesses load a plugin with the `metadata` object, and that strict validation passes it.
3. **Credit for ideas** and earlier authors, as [ADR 3](0003-licence-and-contributions.md) allows, goes in `CREDITS.md` in the skill folder, next to any source notes for third-party text.
   It counts as an asset of the skill under [ADR 11](0011-one-plugin-one-skill.md).
   Credits are for people, not agents, so `SKILL.md` does not link to the file.
4. **Code owners by hand.**
   The code owners file is written by hand and names the maintainers team for every path.
   `cech build` reads neither `author` nor `metadata.maintainers`; only people read them.
5. **Git history is separate.**
   Commit authors and `Co-authored-by:` trailers ([ADR 6](0006-change-record.md)) record who changed what.
   The fields above record who answers for a plugin now.

## Consequences

- Changing a plugin's owner or maintainers is a change to its manifest, reviewed like any other.
- Every review request goes to the team, and an owner outside the team hears of a change only when someone mentions them.
- Nothing checks the names in a manifest; review does.

## Options considered

- **A top-level `maintainers` field in `plugin.json`:** fails strict validation (checked above).
- **`metadata.maintainers` in `SKILL.md`:** it passes too, but splits who answers for a plugin over two files, and the Agent Skills `metadata` map holds only strings, so the names would need a separator.
- **A hand-written file of each plugin's maintainers:** drifts from the manifests.
- **Per-plugin code owner lines generated from the manifests:** a folder whose named people are all invalid has no code owner (checked above); adding the team to each line fixes that, but then any team member can approve, so the lines add only notifications.
- **A workflow that requests the people a changed plugin's manifest names:** it needs a write token on pull requests from forks, and its API calls can be tested only by hand; worth it once whole-team requests become noise.
- **Owners derived from git history:** commits show who changed a plugin, not who answers for it now, and some come from bots or tools.
- **Hosts other than GitHub, such as GitLab:** GitLab reads its code owners file from the root, `docs/` or `.gitlab/` ([GitLab docs](https://docs.gitlab.com/user/project/codeowners/), read on 2026-10-31), and each host names its users and groups in its own way, so each needs its own design.
  Supporting one is an addition, which nothing in this record rules out.
