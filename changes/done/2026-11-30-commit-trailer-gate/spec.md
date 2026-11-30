# Commit trailer gate

Implemented 2026-11-30; not maintained: the code and its tests are current.

`scripts/check-commits`, run as `mise run commits`, also checks that the `Refs:` and `Co-authored-by:` lines CONTRIBUTING.md asks for are trailers git reads ([#109](https://github.com/TrialAndTemper/cech/issues/109)).

## Acceptance criteria

1. IF a line after the header, in the trailer block or not, is `Refs #N` with no colon, THEN the gate exits 1 and reports that a `Refs` line lacks its colon.
   Test: `test/commits.bats` "Refs without a colon"
2. IF a `Refs: #N` line is not in the trailer block that `git interpret-trailers --parse --no-divider` reads, THEN the gate exits 1 and reports that a `Refs:` line is outside the trailer block.
   Each line uses up one parsed trailer of the same key and value, so a good trailer does not cover a misplaced copy of it.
   Test: `test/commits.bats` "the same Refs: line in the body and in the trailer block"
3. IF a `Co-authored-by:` line is not in that trailer block, THEN the gate exits 1 and reports that a `Co-authored-by:` line is outside the trailer block.
   Test: `test/commits.bats` "a blank line inside the trailer block"
4. A blank line inside the trailer block leaves the lines above it outside the block, so each is a finding by criteria 2 and 3.
   Test: `test/commits.bats` "a blank line inside the trailer block"
5. WHEN the body has a `---` line, THEN the gate reads the trailers below it, the sign-off included, as `git commit -s` and `git log` do.
   Test: `test/commits.bats` "a --- line in the body leaves the trailers to git"
6. WHEN a `Co-authored-by:` trailer's value goes on in an indented line, THEN the gate joins the lines, as git does, and the trailer passes.
   It joins an indented line onto no other line, so one under a misplaced `Refs: #N` line does not hide it.
   Test: by hand: a folded `Co-authored-by:` trailer passes, and a `Refs: #10` body line with an indented line under it is reported.
7. The keys match in any case, as git reads them, and a `Refs` line matches only when the whole line is the key, an optional colon and `#N`, so prose that starts with "Refs" is not read.
   Test: `test/commits.bats` "a blank line inside the trailer block" for the case; by hand: the gate passes on a body line `Refs #1 says why`.
8. Findings name the commit and the rule, never the message text (ADR 4).
   Test: by hand: read the three new findings.
9. ADR 6 item 4, CONTRIBUTING.md and the gate's usage say that it checks these trailers.
   Test: by hand: read all three; `mise run lint:adr` on the tree.

## Out of scope

- Other forms of a `Refs` value, such as `Refs: 10` or `Refs: owner/repo#10`, and several issues on one line.
- Whether a `Co-authored-by:` value is a name and an email.
- A trailer key or separator that a person's git config adds, such as `trailer.separators`; CI runs with none.
- An indented `Co-authored-by:` line, which the gate does not read; in the trailer block, git reads it as part of the line above.
- A `Refs: #N` trailer whose value goes on in an indented line, which the gate reports.
