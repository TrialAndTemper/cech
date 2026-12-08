# Hand-written code owners file

Implemented 2026-12-08; not maintained: the code and its tests are current.

`cech build` no longer generates `.github/CODEOWNERS`, and no longer reads `author` or `metadata.maintainers` in a plugin's manifest.
The file is written by hand and names the maintainers team for every path, as [ADR 13](../../../docs/adr/0013-attribution.md) item 4 now says.
See [issue 86](https://github.com/TrialAndTemper/cech/issues/86).

The change also updates ADRs 17, 18 and 25, the [data file keys](../../../docs/reference/marketplace.md#the-data-file), the [generated files](../../../docs/reference/generated-files.md), `CONTRIBUTING.md` and `AGENTS.md`.

## Acceptance criteria

1. `cech build` neither reads nor writes `.github/CODEOWNERS`.
   Test: by hand, 2026-12-08: `git grep -n -i -e CODEOWNERS -e 'code owner' -- cli ':!*.golden'` finds nothing.
2. `cech build` reads neither `author` nor `metadata` in a manifest, and `team` in `data/marketplace.toml` is an unknown key like any other.
   Test: by hand, 2026-12-08: `git grep -n -i -e maintainers -e author -e '\bteam\b' -- cli/internal ':!*_test.go' ':!*/testdata/*'` finds the words only in the harness data file and the category list.

## Out of scope

- A workflow that requests the people a changed plugin's manifest names; ADR 13 says when it is worth its cost.
- Who joins the maintainers team, and the review ruleset's exemption for it.
