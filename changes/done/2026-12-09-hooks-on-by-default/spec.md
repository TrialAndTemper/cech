# The git hooks on by default

Implemented 2026-12-09; not maintained: the code and its tests are current.

`mise install` turns CECH's git hooks on in a clone where git has no hooks path in any config, so that a contributor gets the private term tier before each push without a step to remember ([ADR 5](../../../docs/adr/0005-gates-and-tool-pins.md) item 4).
A contributor can still skip the hooks once with `--no-verify`, or turn them off for good by setting `core.hooksPath` to another value, as [CONTRIBUTING.md](../../../CONTRIBUTING.md#git-hooks) says.

## Acceptance criteria

1. WHEN `mise install` runs in a clone where git has no `core.hooksPath` in any config, THEN it sets `core.hooksPath` to `scripts/hooks` and says so.
   Test: `test/tasks.bats` "mise install turns the git hooks on"
2. WHEN `mise install` runs in a clone where git already has a `core.hooksPath` in any config, to any value, THEN it leaves that value as it is.
   Test: `test/tasks.bats` "mise install keeps a hooks path the clone sets"; a path in the global or system config takes the same branch, since `git config --get` reads every config.
3. The `[hooks]` command in `mise.toml` runs with `sh -c` on every platform, so on Windows it runs under Git Bash, not cmd.
   Test: by hand on 2026-12-09: in this change's CI, the `windows-2025` check job's `mise install --locked` printed the command's `git hooks on: core.hooksPath set to scripts/hooks` line, with no warning.

## Out of scope

- CI's workflows, which stay as they are: their `mise install` sets the path in a checkout where nothing commits or pushes.
- A CECH setting to skip one hook while keeping the others.
- `cech setup`, which serves projects that use a marketplace, not CECH's contributors.
