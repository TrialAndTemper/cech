# ADR link gate

Implemented 2026-11-26; not maintained: the code and its tests are current.

`scripts/check-adr`, run as `mise run lint:adr` and by the pre-commit hook, also holds ADRs to the links rule of ADR 1 item 6.

## Acceptance criteria

1. WHEN an ADR links `[ADR N](NNNN-name.md)` to an earlier ADR or to itself, THEN the gate passes.
   A link with a `#` anchor is read by its file name.
   Test: `test/adr.bats` "a link to a later ADR is a finding"
2. IF a link in an ADR targets a higher number than the ADR itself, THEN the gate exits 1 and reports the file, the line and both numbers.
   Test: `test/adr.bats` "a link to a later ADR is a finding"
3. WHEN a link is in the ADR's own status line, line 3, THEN it may point forward, whatever else the line says, so `superseded by ADR N` passes.
   Test: `test/adr.bats` "a link in the status line may point to a later ADR"
4. IF a forward link is anywhere else, THEN it is a finding, even in a `- Status:` item or a `Superseded by` sentence below line 3.
   Test: `test/adr.bats` "a link in the status line may point to a later ADR"
5. IF a link's text names a different ADR from the file it links to, such as `[ADR 14](0026-the-release-check.md)`, THEN the gate exits 1 and reports it, in the status line too.
   Test: `test/adr.bats` "a link whose text names another ADR than its file is a finding", "a status line link whose text names another ADR than its file is a finding"
6. A link inside a fenced code block is not read, with the fences the word count reads, and neither is a link to a file that is not `NNNN-*.md`.
   Test: `test/adr.bats` "a link in a code block or to another file is not read"
7. WHEN a line has more than one link, THEN the gate reports each one that breaks the rule.
   Test: `test/adr.bats` "each link on a line is checked"
8. ADR 1 item 4 says a gate checks the links, and ADR 5 item 3 no longer links to ADR 6.
   ADR 1 item 5 loses the words "whatever the change,", which keeps ADR 1 under the 800-word limit and its meaning: an accepted ADR is edited in place until the first plugin merges.
   Test: `mise run lint:adr` on the tree
9. CONTRIBUTING.md names the links in what `lint` checks and in the ADR rule.
   Test: by hand: read both lines.

## Out of scope

- Links in `docs/adr/README.md`, which lists every ADR and is not an ADR.
- Links to ADRs from outside `docs/adr/`.
- Reference-style links, and links written with a `./` or `../adr/` prefix, which the ADRs do not use: ADR 1 item 6 sets the form `[ADR N](NNNN-title.md)`.
