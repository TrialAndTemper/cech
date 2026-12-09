# Check the form of links between ADRs

Implemented 2026-12-09; not maintained: the code and its tests are current.

`scripts/check-adr` reports a reference from an ADR to another ADR file that is not in the form `[ADR N](NNNN-title.md)` of [ADR 1](../../../docs/adr/0001-record-architecture-decisions.md) item 6 ([issue 106](https://github.com/TrialAndTemper/cech/issues/106)).
An `#anchor` after the file name stays allowed.

## Acceptance criteria

1. IF an ADR names another ADR file as `./NNNN-title.md`, with a title, in angle brackets, with blanks inside the parentheses, in a path such as `../adr/` or `docs/adr/`, in a full URL, in a reference definition or in an HTML attribute, THEN `mise run lint:adr` exits 1, gives each such reference and asks for `[ADR N](NNNN-title.md)`, in the status line too.
   Test: `test/adr.bats` "a reference to an ADR file in another form is a finding"
2. IF the text of a link to an ADR file is not `ADR N`, THEN `mise run lint:adr` exits 1 and gives the reference, as for any other form.
   Test: `test/adr.bats` "a link whose text is not ADR N is a finding"
3. IF a code span names an ADR file, THEN it is read like any other text, so a later ADR's file name in backticks is a finding.
   Test: `test/adr.bats` "a reference in a code span is read"
4. A file that is no ADR, such as `../reference/0009-guide.md`, a path in `changes/` or a path ending in `madr/`, and a link in the form with an anchor, are not findings, nor are names that only look like ADR files, such as `0001-x.mdx`, `0001-x.md.bak` or a date in a name.
   Test: `test/adr.bats` "a file that is no ADR, and a link with an anchor, are not findings"
5. The header of `scripts/check-adr` and the `lint:adr` line in `CONTRIBUTING.md` say that the form of the links is checked.
   Test: by hand: read both.

## Out of scope

- Links to ADRs from files outside `docs/adr/`.
