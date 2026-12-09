# ADR link form

Implemented 2026-12-14; not maintained: the code and its tests are current.

`scripts/check-adr`, run as `mise run lint:adr` and by the pre-commit hook, also holds ADRs to the form of ADR 1 item 6, `[ADR N](NNNN-title.md)`, for each reference to an ADR file; see [issue 106](https://github.com/TrialAndTemper/cech/issues/106).

## Acceptance criteria

1. Links `[ADR N](NNNN-title.md)`, with or without a `#` anchor, are checked as before for direction and number, then set aside before the form check.
   N starts with 1-9.
   The target holds no space, tab, slash or `)`, and the anchor no space, tab or `)`.
   So `[ADR 3](0003-3rd-party.md)` to a later ADR is a finding.
   A link that only looks like the form, such as `[ADR 1](0001-x.md#a b)` or `[ADR 01](0001-x.md)`, is not set aside, and the ADR file it names is read.
   Test: `test/adr.bats` "a link to a later ADR is a finding", "a link whose text names another ADR than its file is a finding", "a link that only looks like the form, also in its anchor, is not set aside", "a link target with a space, a tab, a # or a ) is not taken for the link form", "a link to a later ADR for any name the numbering check takes is a finding", "a link whose target is a path is not taken for the link form"
2. An ADR file in prose is four digits, a hyphen, a letter, then letters, digits, `.`, `_` or `-`, and `.md`.
   No letter, digit, `_` or `-` follows the `.md`, nor a dot and a letter or digit.
   It is read at the start of a line, after a character that is not part of a path, after a folder `adr/`, or after a bare `./`.
   So `./0003-x.md` names one, and `x./0003-x.md`, `../0003-x.md`, `notadr/0003-x.md` and `docs/_0003-x.md` do not.
   Test: `test/adr.bats` "text that is not an ADR file is not reported", "an ADR file name with an _ or a hyphen is read whole", "an ADR file at the start of a line is a finding"
3. WHEN a name is inside a URL, that is, the text before it back to a space, a tab or the start of the line holds `://`, as in a link or a reference definition to `https://github.com/example/other/blob/main/docs/adr/0042-use-x.md`, THEN the gate does not report it, whichever project's ADR it names.
   A bad reference after a space or a tab that follows the URL is still reported.
   Test: `test/adr.bats` "a URL to another project's ADR file is not reported", "a bad reference after a URL is a finding", "a colon that starts no URL does not hide an ADR file"
4. IF a line outside a fenced code block names an ADR file other than in the form, such as `./0003-x.md`, a reference definition, `../adr/0003-x.md` or a name in backticks, THEN the gate exits 1 and reports `file:line`, the file name and the form, as `"NNNN-title.md": write a link to an ADR file as [ADR N](NNNN-title.md), with the text ADR N, no path and no quoted title, also for a name in backticks`.
   It reports each such reference on the line, also one after a link in the form or joined to it.
   Test: `test/adr.bats` "an ADR file named outside the link form is a finding", "a good link does not hide a bad reference", "two bad references on one line are both reported"
5. IF a link to an ADR file has text other than `ADR N`, such as `[the gates ADR](0003-x.md)`, THEN the gate exits 1 and reports it as a reference outside the form.
   Test: `test/adr.bats` "a link whose text is not ADR N is a finding"
6. WHEN a line names `../0003-x.md`, `notadr/0003-x.md`, `0001-x.md.bak` or `2026-12-09-notes.md`, THEN the gate does not report it.
   Test: `test/adr.bats` "text that is not an ADR file is not reported", "a link in a code block or to another file is not read"
7. IF the status line, line 3, names an ADR file other than in the form, THEN the gate exits 1 and reports it: its exception covers direction only.
   Test: `test/adr.bats` "a status line naming an ADR file outside the form is a finding"
8. The awk uses no interval expressions and gives the same results under gawk, `gawk --posix`, mawk, BusyBox awk and BSD (macOS) awk.
   Test: CI's `macos-15` job of `check:os` runs `test/adr.bats` under BSD awk, the system awk there, and the other awks by hand: run `bats test/adr.bats` with each awk first on `PATH`.
   Checked by hand on 2026-12-14, all cases passing: under gawk 5.3.2 and `gawk --posix`, under original-awk 20250116 with dash in a debian container, and, in an alpine container, under BusyBox awk 1.37 and mawk 1.3.4.
9. The header and usage text of `scripts/check-adr` and the `lint:adr` line of `CONTRIBUTING.md` say that the form is checked; ADR 1 is unchanged.
   Test: by hand: read them.
   Checked by hand on 2026-12-14: the header and the usage text of `scripts/check-adr` and the `lint:adr` bullet of `CONTRIBUTING.md` name the form `[ADR N](NNNN-title.md)`.

## Out of scope

- ADR 1 and the other ADRs, links to ADRs from outside `docs/adr/`, and `docs/adr/README.md`.
- ADR file names whose name after `NNNN-` starts with a digit or a non-ASCII letter: the form check does not read them, as it would read a date such as `2026-12-09-notes.md`, though a link in the form to one is checked for direction.
- A dated name that starts with a letter after the year, such as `2026-Q4-plan.md`, which is read as an ADR file and reported; name its folder, as in `docs/2026-Q4-plan.md`.
- A URL to one of CECH's own ADRs, which is checked neither for form nor for direction.
- A path to another project's ADR outside a URL, such as `doc/adr/0001-x.md`, which is reported; cite it by its URL.
- A name joined to a URL by anything but a space or a tab, as in `[a](https://example.com/x)./0003-x.md` or a table cell with no space, is read as part of the URL and not reported.
- Markdown emphasis with `_`, as in `_0003-x.md_`: the `_` is read as part of a path or name, so the name is not reported.
- A redundant `/` or `./` in front of the name, as in `.//0003-x.md`, `././0003-x.md` and `docs/adr/./0003-x.md`: it is not read, so the name is not reported.
- A `!` or `\` in front of a link in the form, as in `![ADR 1](0001-x.md)` and `\[ADR 1](0001-x.md)`: the link is set aside like any other, so the name it holds is not reported.
- A percent-encoded name, such as `./%30003-x.md`, which spells an ADR file but is not read as one.
