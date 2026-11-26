# Validate a marketplace offline

Check each plugin against CECH's layout, dependency, portability and Agent Skills rules before it merges ([issue 9](https://github.com/TrialAndTemper/cech/issues/9)).
The rules are on the [CLI reference page](../../docs/reference/cli.md), edited with the code; the criteria below name their tests.
Unit tests are in `cli/internal/app/validate_test.go` unless a line names another file.

## Acceptance criteria

1. Plugin name prefixes, category folders, the single skill, its file name and the ban on a root manifest follow the page.
   Test: to be written
2. Dependency declarations and the quoted managed-only mark follow the page.
   Test: to be written
3. Frontmatter is checked against the revisioned Agent Skills field list, and links in the skill's Markdown resolve within the skill folder.
   Test: to be written
4. WHEN a plugin has only warnings, THEN the command exits 0, and `--json` lists the warnings.
   Test: to be written
5. IF a plugin breaks a rule, THEN the command exits 1 with a finding that names the path, severity `error` and a message free of OS-specific text.
   Test: to be written
6. IF the loader rejects a plugin's folder name or manifest, THEN the command reports the source error, still checks the plugin's other rules, and exits 1.
   Test: to be written
7. IF a source cannot be read and no rule is broken, THEN the command exits 3 and reports each unreadable path once.
   Test: to be written
8. IF `-C` is empty or an argument is given, THEN the command exits 2.
   Test: to be written
9. WHEN `mise run check` runs, THEN `lint:plugins` runs the command with the `cech` built from the checkout.
   Test: to be written
10. The sources for the rules, the evaluation of `skills-ref` and the Codex probe are recorded.
    Test: to be written
11. Findings come in path order, then by message, in plain and `--json` output.
    Test: to be written

## Out of scope

- Harness validators, catalogue checks over the network, role metadata, and notices for forked skills.
- Judgement of writing style and measurement of description token cost.
