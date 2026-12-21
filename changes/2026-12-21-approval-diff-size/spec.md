# Approval diff comment size

The approval diff comment names every commit and shows whole patches within a budget, instead of one diff block cut at GitHub's limit; see [issue 113](https://github.com/TrialAndTemper/cech/issues/113).
The rules are in [`docs/reference/approval-diff.md`](../../docs/reference/approval-diff.md#the-diff-comment), edited with the code.
This change replaces criterion 5 of [the approval diff change](../done/2026-11-16-approval-diff/spec.md), "WHEN the diff comment is longer than GitHub allows, THEN it is cut and says so"; its other criteria stand.

On #83 the last diff comment was cut at 65 KB part-way through commit 9 of 18, and never named commits 10 to 18; the whole range-diff was 4,766 lines and 246 KB ([measurements](research/pr83.md)).
Other tools that post a range-diff were read first ([prior art](research/prior-art.md)).

## Acceptance criteria

1. WHEN a section compares commits, THEN it counts them by kind, lists each changed, added or dropped commit in a code block with its mark, its number, the lines its patch gained and lost, and its subject, gives the unchanged ones by number, and ends with the `git fetch` and `git range-diff` commands that show the whole range-diff.
   Test: `test/approval.bats` "changed line"
2. WHEN the newest section has changed commits, THEN each has its own collapsed block holding its whole patch, under its header as a hunk header, also when range-diff pads the numbers from ten commits on.
   Commits that did not change get no block.
   Test: `test/approval.bats` "changed line", "ten commits or more keep their headers coloured"
3. WHEN a commit's patch is longer than 400 lines, or does not fit in what the comment has left, THEN its block lists the files it changes, up to 50, with the lines each gained and lost, and the next commit still gets its block; no patch is cut part-way.
   Test: `test/approval.bats` "backticks in the diff do not close the block, and a long commit shows its files", "a commit too long to show does not hide the next"
4. A commit's subject in a block's summary is HTML-escaped inside `<code>`, so GitHub renders no markup and links no mention or issue in it.
   Test: `test/approval.bats` "a subject in a summary is shown as text"
5. The older sections list their commits without patches.
   WHEN the lists are longer than the comment allows, THEN the oldest sections are left out, and then the newest list is cut at a line, each saying so; the comment stays under 65,000 bytes.
   Test: `test/approval.bats` "older sections list their commits only, and long lists fit"
6. The script runs under dash and macOS sh with the same comment, and under BusyBox in the alpine image.
   Test: CI's `approval suite (alpine)` job runs `test/approval.bats` under BusyBox; by hand: run the script on #83's commits under `sh` and `dash` and compare.
   Checked by hand on 2026-12-21: on #83's approved head f4ab25c and head a7ea587, both wrote the same 55,133-byte comment apart from the replayed commits' SHAs.
7. GitHub renders the comment as the reference page describes: the commit list as code, each block collapsed with its summary as code, the patches coloured.
   Test: by hand: in a scratch repository with the same rulesets, copy the script and workflows onto `main`, push a change that dismisses an approval, and read the comment.

## Out of scope

- Writing the whole range-diff to the run's job summary or an artifact and linking to it: a link from the comment would expire with the run's logs, and published text links only to lasting pages; see the open question.
- A page of its own for the range-diff, served from SHAs as Rust's triagebot does: a service CECH would have to run.
- Comparing each commit as an interdiff instead of `git range-diff`: on #83 it conflicted in 5 of the 14 changed commits.
- Leaving out what changed only because of the rebase, as Gerrit does.

## Open questions

- Should the comment also link to the whole range-diff in the run's job summary, kept for the logs' retention, up to 90 days?
  It would show every patch, with fixups folded in as in the comment, which the local commands do not.
  The comment is needed only until the reviewer approves again, but the link would not last.
