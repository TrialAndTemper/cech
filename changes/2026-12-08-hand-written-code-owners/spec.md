# Hand-written code owners file

`cech build` no longer generates `.github/CODEOWNERS`, and no longer reads `author` or `metadata.maintainers` in a plugin's manifest.
The file is written by hand and names the maintainers team for every path, as [ADR 13](../../docs/adr/0013-attribution.md) item 4 now says.
See [issue 86](https://github.com/TrialAndTemper/cech/issues/86).

The change also updates ADRs 17, 18 and 25, the [data file keys](../../docs/reference/marketplace.md#the-data-file), the [generated files](../../docs/reference/generated-files.md), `CONTRIBUTING.md` and `AGENTS.md`.

## Acceptance criteria

1. IF `data/marketplace.toml` has a `team` key, THEN `cech build` exits 1 and reports it as an unknown key.
   Test: to be written
2. `cech build` never creates, changes or removes `.github/CODEOWNERS`, whether written by hand or by an earlier `cech build`.
   Test: to be written
3. `cech build` accepts any value of `author` and `metadata` in a manifest.
   Test: to be written

## Out of scope

- A workflow that requests the people a changed plugin's manifest names; ADR 13 says when it is worth its cost.
- Who joins the maintainers team, and the review ruleset's exemption for it.
