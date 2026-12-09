# ADR link form

`scripts/check-adr`, run as `mise run lint:adr` and by the pre-commit hook, also holds ADRs to the form of ADR 1 item 6, `[ADR N](NNNN-title.md)`, for each reference to an ADR file; see [issue 106](https://github.com/TrialAndTemper/cech/issues/106).

## Acceptance criteria

1. Links `[ADR N](NNNN-title.md)`, with or without a `#` anchor, are checked as before for direction and number, then set aside before the form check.
   N starts with 1-9, the anchor holds no space, tab or `)`, the target is `NNNN-` and any name the numbering check also takes, but with no space, tab, slash, `)` or `#`, which would end or split a link target, then `.md`.
   So `[ADR 3](0003-3rd-party.md)` to a later ADR is a finding.
   A link that only looks like the form, such as `[ADR 1](0001-x.md#a b)`, `[ADR 01](0001-x.md)`, or one whose target holds a space or a slash, is not set aside, and the ADR file it names is read.
   Test: to be written
2. An ADR file in prose is four digits, a hyphen, a name that starts with a letter and holds only letters, digits, `.`, `_` and `-`, then `.md` not followed by a letter, digit or `-`, nor by a dot and a letter or digit, nor by `_` and a name, so `0003-x.md._y` and `0003-x.md.-y` name one.
   A run of `_` in front of the name or after the `.md` is Markdown emphasis, so `_0003-x.md_` names one.
   It comes at the start of a line or after a character that is no letter, digit, `.`, `_`, `-` or `/`, after a folder named `adr`, or after `./` that no path character precedes, so `./0003-x.md` names one and `x./0003-x.md`, `../0003-x.md`, `notadr/0003-x.md` and `docs/_0003-x.md` do not.
   A backslash is no path character, so it does not hide the name after it.
   Test: to be written
3. WHEN a name is inside a URL, that is, the part of its token before the name holds `://`, a scheme such as `https://` being the usual case, such as a link, a reference definition or a bare URL to `https://github.com/example/other/blob/main/docs/adr/0042-use-x.md`, THEN the gate does not report it, whichever project's ADR it names.
   A URL token ends only at a space, a tab, a backtick or one of `()<>[]"|{}`, which a URL in an ADR seldom holds, so a bad reference later on the same line, also one joined after the URL by one of these characters, is still reported.
   A URL that holds one of these characters, such as a parenthesis, is cut there and the name after it may be read; percent-encoding the character keeps the URL whole.
   Test: to be written
4. IF a line outside a fenced code block names an ADR file other than in the form, such as `./0003-x.md`, a reference definition or `../adr/0003-x.md`, THEN the gate exits 1 and reports `file:line` and the file name, as `"NNNN-title.md": write a link to an ADR file as [ADR N](NNNN-title.md)`, with no `./` or `adr/` before it.
   It reports each such reference on the line, also one after a link in the form or joined to it, and one reference outside the form once.
   Test: to be written
5. IF a link to an ADR file has text other than `ADR N`, such as `[the gates ADR](0003-x.md)`, THEN the gate exits 1 and reports it once, as a reference outside the form.
   Test: to be written
6. WHEN a line names `[the guide](../reference/0009-guide.md)`, `changes/2026-12-09-title/spec.md`, `0001-x.mdx`, `0001-x.md.bak` or `notadr/0003-x.md`, THEN the gate does not report it.
   Test: to be written
7. IF the status line, line 3, names an ADR file other than in the form, THEN the gate exits 1 and reports it: its exception covers direction only.
   Test: to be written
8. The awk uses no interval expressions and gives the same results under gawk, `gawk --posix`, mawk, BusyBox awk and BSD (macOS) awk.
   Test: CI's `macos-15` job of `check:os` runs `test/adr.bats` under BSD awk, the system awk there, and the other awks by hand: run `bats test/adr.bats` with each awk first on `PATH`.
9. The header and usage text of `scripts/check-adr` and the `lint:adr` line of `CONTRIBUTING.md` say that the form is checked; ADR 1 is unchanged.
   Test: by hand: read them.

## Out of scope

- ADR 1 and the other ADRs, links to ADRs from outside `docs/adr/`, and `docs/adr/README.md`.
- ADR file names whose name after `NNNN-` starts with a digit or a non-ASCII letter: the form check does not read them, as it would read a date such as `2026-12-09-notes.md`, though a link in the form to one is checked for direction.
- A dated name that starts with a letter after the year, such as `2026-Q4-plan.md`, which is read as an ADR file and reported; name its folder, as in `docs/2026-Q4-plan.md`.
- A URL to one of CECH's own ADRs, which is checked neither for form nor for direction.
- A name glued to a URL by any character not in the list of criterion 3, such as a comma, as in `https://example.com/a,0042-use-x.md`, is read as part of the URL and not reported.
- A URL that holds one of the characters that end a URL token, listed in criterion 3, as in `https://example.com/wiki/A_(b)/docs/adr/0042-use-x.md`: it is cut there, so the name after it may be read; write the parenthesis as `%28` and `%29` to keep it whole.
- A redundant `/` or `./` in front of the name, as in `.//0003-x.md`, `././0003-x.md` and `docs/adr/./0003-x.md`: it is not read, so the name is not reported.
- A `!` or `\` in front of a link in the form, as in `![ADR 1](0001-x.md)` and `\[ADR 1](0001-x.md)`: the link is set aside like any other, so the name it holds is not reported.
- A percent-encoded name, such as `./%30003-x.md`, which spells an ADR file but is not read as one.
