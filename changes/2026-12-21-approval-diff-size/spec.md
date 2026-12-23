# Approval diff comment size

The approval diff comment names every commit and shows whole patches within a budget, instead of one diff block cut at GitHub's limit; see [issue 113](https://github.com/TrialAndTemper/cech/issues/113).
The rules are in [`docs/reference/approval-diff.md`](../../docs/reference/approval-diff.md#the-diff-comment), edited with the code.
This change replaces criterion 5 of [the approval diff change](../done/2026-11-16-approval-diff/spec.md), "WHEN the diff comment is longer than GitHub allows, THEN it is cut and says so"; its other criteria stand.

On #83 the last diff comment was cut at 65 KB part-way through commit 9 of 18, and never named commits 10 to 18; the whole range-diff was 4,766 lines and 246 KB ([measurements](research/pr83.md)).
Other tools that post a range-diff were read first ([prior art](research/prior-art.md)).

## Acceptance criteria

1. WHEN a section compares commits, THEN it counts them by kind, lists each changed, added or dropped commit in a code block with its mark, its number, the lines its patch gained and lost, or `added` or `dropped`, and its subject, gives the unchanged ones by number, and ends with commands that show the whole range-diff as the section compares it.
   The commands fetch the heads from the repository the script fetched them from, and make the script's replays in a temporary worktree: the current head with its fixups folded in, unless they do not fold, and the approved commits as the section says, folded onto the current base or their own, or as approved; then `git range-diff --creation-factor=100`.
   So they count the same commits as the section, also when the fixups do not fold cleanly, and show every patch the comment leaves out.
   The steps after the fetch run with git set up as the script sets it up, also when there is nothing to replay: no hook, attribute, editor or file system monitor from the pull request or the reviewer's configuration runs, nothing is signed, no branch of the reviewer's moves, and the commands stop at the first step that fails and remove the worktree.
   WHEN the current head's fixups do not fold cleanly, THEN the section says it compares the head as pushed.
   Test: `test/approval.bats` "changed line", "a fixup after the dismissal shows its change", "resolved conflict", "approved fixups that do not fold", "added and dropped commits are listed and counted", "a head whose fixups do not fold says so", "a commit with no message is counted", each running the commands in a clone and comparing their counts with the section's; "the commands run nothing from the pull request and move nothing of the reviewer's", "the commands remove their worktree when they fail"
2. WHEN the newest section has changed commits, THEN each has its own collapsed block holding its whole patch, under its header as a hunk header, also when range-diff pads the numbers from ten commits on.
   Commits that did not change get no block.
   Test: `test/approval.bats` "changed line", "ten commits or more keep their headers coloured"
3. WHEN a commit's patch is longer than 400 lines, not counting its header, or does not fit in what the comment has left, THEN its block lists the files it changes, up to 50, with the lines each gained and lost, and the next commit still gets its block; no patch is cut part-way.
   The list leaves out the files the patches show only as context, since they did not change.
   WHEN not even its list of files fits, THEN the commit gets no block, and the comment says how many changed commits have none.
   Only the comment's own parts count towards its size, so no patch is left out while it would fit.
   Test: `test/approval.bats` "backticks in the diff do not close the block, and a long commit shows its files", "a commit too long to show does not hide the next", "a long commit lists at most 50 files, and only those it changes", "a patch of 400 lines shows", "a patch that no longer fits shows its files", "a block that fits is shown when little room is left", "small patches all fit when there is room", "the last bytes go to a patch when no commit needs the note", "changed commits with no room are counted, and a cut list closes its block"
4. A commit's subject in a block's summary is HTML-escaped inside `<code>`, with each control character made a space, so GitHub renders it on one line, renders no markup and links no mention or issue in it.
   Test: `test/approval.bats` "a subject in a summary is shown as text"
5. The older sections list their commits without patches.
   WHEN the lists are longer than the comment allows, THEN the oldest sections are left out, and then the newest list is cut, each saying so; the comment stays under 65,000 bytes.
   A cut list keeps every line that fits, in a closed code block, and leaves out the numbers of the unchanged commits.
   Test: `test/approval.bats` "older sections list their commits only, and long lists fit", "changed commits with no room are counted, and a cut list closes its block", "a cut list keeps every line that fits"
6. The script runs under dash and macOS sh with the same comment, and under BusyBox in the alpine image.
   Test: CI's `approval suite (alpine)` job runs `test/approval.bats` under BusyBox; by hand: run the script on #83's commits under `sh` and `dash` and compare.
   Checked by hand on 2026-12-23: on #83's approved head f4ab25c and head a7ea587, both wrote the same 56,327-byte comment apart from the replayed commits' SHAs.
7. GitHub renders the comment as the reference page describes: the commit list as code, each block collapsed with its summary as code, the patches coloured.
   Test: by hand: in a scratch repository with the same rulesets, copy the script and workflows onto `main`, push a change that dismisses an approval, and read the comment.
   Checked by hand on 2026-12-23, on the rendering alone, since this change leaves the workflows and `scripts/approval-comment` as they were: the script's 56,328-byte comment for #83's dismissed approval of f4ab25c, with head a7ea587 and `main` at d832328, posted on a pull request in a throwaway private repository.
   GitHub's HTML showed the commit list as code, 15 collapsed blocks with the newest open, each commit's summary as code, the 9 patches coloured red and green with 9 purple headers, and the commands as shell.
   The comment from "a subject in a summary is shown as text", rendered by GitHub's Markdown API, showed its subject on one line as text, with no bold and no mention.

## Out of scope

- Writing the whole range-diff to the run's job summary or an artifact and linking to it: a link from the comment would expire with the run's logs, and published text links only to lasting pages; see the open question.
- A page of its own for the range-diff, served from SHAs as Rust's triagebot does: a service CECH would have to run.
- Comparing each commit as an interdiff instead of `git range-diff`: on #83 it conflicted in 5 of the 14 changed commits.
- Leaving out what changed only because of the rebase, as Gerrit does.

## Open questions

- Should the comment also link to the whole range-diff in the run's job summary, kept for the logs' retention, up to 90 days?
  It would show every patch in the browser; the local commands show them too, but only to a reviewer with a clone.
  The comment is needed only until the reviewer approves again, but the link would not last.
