# Messages cite no ADR

Implemented 2026-12-07; not maintained: the code and its tests are current.

A message of `cech`, a gate, a task or an issue form no longer cites an ADR, since its reader may have no copy of the ADRs.
Each citation moved to a comment next to its message.

## Acceptance criteria

1. No message for a user or contributor cites an ADR, unless an ADR is its subject; see [CONTRIBUTING.md](../../../CONTRIBUTING.md#writing).
   Test: `cli/internal/app/build_test.go` `TestBuildErrors` and `TestBuildReleaseOnPreRelease` for the errors of `cech build`; by hand, a search of `scripts/`, `mise.toml` and `.github/` for an ADR number outside a comment finds only messages about an ADR.
2. The wording of a message or finding is not part of the CLI's surface; see [the CLI's compatibility rules](../../../docs/reference/cli.md#compatibility).
   Test: by hand, the section says that the wording of a message or finding may change in any release.
3. IF two plugins in different categories have the same name, THEN `cech build` exits 1 and names both folders; see [the name rules](../../../docs/reference/marketplace.md#names).
   Test: `cli/internal/app/build_test.go` `TestBuildErrors` "two plugins with one name"

## Out of scope

- A check that fails on an ADR citation in a new message; review holds the rule.
- The ADR citations in comments, which no gate reads.
- ADR 15 and ADR 24, which stay as they are.
