# The approval diff comment

When GitHub dismisses an approval, the approval diff comment on the pull request shows what changed between the approved commits and the current head ([ADR 6](../adr/0006-change-record.md) item 5).
GitHub decides whether an approval holds; the diff comment never blocks a merge.
How to work with it is in [CONTRIBUTING.md](../../CONTRIBUTING.md#pull-requests).

## When an approval holds

The review ruleset dismisses stale approvals.
GitHub keeps an approval through a squash of fixups and a rebase onto `main` with no conflict, and dismisses it for a changed line, a fixup that changes code, or a resolved conflict.
It keeps it, too, for a reworded message or the same diff split into other commits.
GitHub does not publish these rules; they were probed on 2026-11-18.

## The diff comment

A dismissed approval is one whose reviewer has not approved or requested changes since; a later approval or request for changes ends it even if that review was dismissed too, and an ordinary review comment does not end it.
The approved head is the commit GitHub gives for it.

After each workflow run that leaves a pull request with dismissed approvals, the workflow posts a new diff comment for its head, unless it already has one.
It has a section for each, newest first; the newest is open, and the rest are collapsed.
Each section mentions the reviewer, so GitHub notifies them, and names the approved head and the current head.
It compares, with `git range-diff`, the approved head's own commits, replayed with `git rebase --autosquash` onto the current head's merge base with `main`, and the current head's commits with their fixups folded in the same way.
So a fixup's change shows in the commit it fixes, as it will merge; if the head's fixups do not fold cleanly, the section uses the head as pushed, and says so.
When the replay has a conflict, the section compares the approved commits on their own base, with their fixups folded in if they fold cleanly, or as they are if not, and says so.
When GitHub no longer serves the approved head, the section says so and gives its SHA.

A section names every commit that changed, was added or was dropped since the approval:

- A line counts the commits by kind, such as "14 changed, 4 unchanged".
- A list in a code block gives each such commit: its mark from `git range-diff` (`!` changed, `>` added, `<` dropped), its number in the current head (`-` for a dropped one), the lines its patch gained and lost (`+19 -0`), or `added` or `dropped`, and its subject.
  The unchanged commits follow as their numbers only.
- It ends with the commands that show the whole range-diff locally, compared as the section compares it, so they count the same commits and hold every patch the comment leaves out.
  They fetch `main` as the script read it, the approved head and the current head, by SHA, from the repository the script fetched them from, whatever the reviewer's `origin` is.
  In a temporary worktree they make the same replays as the script: the current head's commits with their fixups folded in, unless the section uses the head as pushed, and the approved commits as the section says, replayed onto the current base or onto their own base with their fixups folded in, or as approved.
  Then `git range-diff --creation-factor=100`, as in the comment, compares the two.
  When there is nothing to replay, they are only `git fetch` and `git range-diff`.
- The replays run in a subshell with git set up as the script sets it up, so that the commits of the pull request run nothing on the reviewer's machine: no hooks, also where the clone's `core.hooksPath` is relative, as in a CECH clone, and would name the pull request's own hooks in the worktree; no attributes from the commits; no global or system configuration; no editor, also for a `squash!`; no signing; and no branch of the reviewer's moves.
  The subshell stops at the first failure, and removes the worktree whether it fails or not.
  They need Git 2.40 or later.

The newest section also holds, for each changed commit in order, a collapsed block that names it in its summary, with its subject as code and each control character in it made a space, so GitHub renders it on one line, with no markup or mention.
The block holds the commit's patch from `git range-diff`, whole: its patch lines moved left, so GitHub colours them, red from the approved commits and green from the current head, under the commit's header, which is purple.
A commit whose patch is longer than 400 lines, or does not fit in what the comment has left, says in its summary that it is too long to show here, and its block lists the files it changes, up to 50, each with the lines it gained and lost.
A patch is never cut part-way, and a commit too long to show does not hide the next.
When not even a changed commit's list of files fits, it gets no block, and after the blocks the comment says how many changed commits have none; the commands show them.
The older sections list their commits without patches.

GitHub takes a comment of at most 65,536 characters; the comment is kept under 65,000 bytes.
When the lists alone are longer, the oldest sections are left out, and the comment says so; when the newest list alone is longer, it keeps the lines that fit, in a closed code block, leaves out the numbers of the unchanged commits, and says so.

Each diff comment is a snapshot for one head and is never edited.
A newer diff comment hides the older ones as outdated, and anyone can expand them.
A run with no dismissed approval posts nothing and hides the earlier diff comments as outdated; they stay as history.
A run for a head it already commented on posts nothing.

## How it runs

- `.github/workflows/approval-relay.yml` runs when a pull request is pushed to or reopened, and when a review is submitted or dismissed, and saves only the pull request's number.
  Opening a pull request, or editing its title, its description or a review, changes no approval, so it does not run then; a pull request retargeted onto `main` gets its diff comment at its next push or review.
- `.github/workflows/approval.yml` runs after it, from `main`, and calls `scripts/approval-comment` with the workflow's own token.
- `scripts/approval-comment` reads that pull request, and stops if its head has moved or comes from another repository than the relay's, or if it is closed or does not target `main`.
  It reads the reviews, and which dismissed reviews were approvals, from GitHub's API.
  It runs `scripts/approval-diff` in the official `alpine` image, pinned by digest, with git from Alpine's signed packages.
  Only git reads the pull request's commits, in a new repository with no hooks, filters or attributes.
  It posts and hides diff comments, and posts no status.
  It exits 0 when it is done or has nothing to do, and 2 when it cannot run.

`scripts/approval-diff` exits 0 when it has written the diff comment, or found no dismissed approval, and 2 when it cannot run.
It prints the Git version, the base, head and merge base, and each dismissed approval's head and reviewer.
`mise run test` runs its tests in `test/approval.bats`, and CI also runs them in the same `alpine` image, under BusyBox.
The suite checks only the options of `scripts/approval-comment`, since the rest of the script calls GitHub's API.
GitHub runs `approval.yml` only from `main`, so a change to it or to either script is checked by hand: copy them onto the `main` of a scratch repository that has the same rulesets.
There, push a change that dismisses an approval, add a fixup, approve again, push from a fork, and push twice a few seconds apart, and check the diff comment each time.
