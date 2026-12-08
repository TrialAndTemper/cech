# The private term tier leaves CI

Implemented 2026-12-08; not maintained: the code and its tests are current.

The private tier of the term check runs only on a contributor's own machine, from their own list: in the optional git hooks, now also before each push, and by hand, as a maintainer does before queueing a pull request; CI runs only the public tiers ([ADR 4](../../../docs/adr/0004-vendor-neutrality.md) item 4).

## Acceptance criteria

1. IF `CECH_PRIVATE_TERMS` is set, even to an empty value, but is not a readable file, THEN the check exits 2 and says so, without the path.
   Test: `test/terms.bats` "a missing named list stops the check" and "an unreadable named list stops the check without its path"
2. WHEN `CECH_PRIVATE_TERMS` is unset and `.private/denylist.txt` is absent, THEN the check reads `cech/private-terms.txt` under `XDG_CONFIG_HOME`, by default `~/.config`, so that the hooks of every clone and worktree find one list per user without any setting.
   Test: `test/terms.bats` "a list in the user's config folder is read"; by hand on 2026-12-09: see [research](research.md).
3. WHEN `CECH_PRIVATE_TERMS` is unset and neither default file exists, THEN the check skips the private tier, says so, and takes its exit status from the public tiers alone.
   Test: `test/terms.bats` "no list skips only the private tier"
4. WHEN a maintainer runs the commands in [CONTRIBUTING.md](../../../CONTRIBUTING.md#for-maintainers) before queueing a pull request, THEN the private tier scans that pull request's commits, and each hit in them names its commit.
   Test: `test/terms.bats` "private term added then removed, in a range"; by hand on 2026-12-08: the commands, run on an open pull request with a test list, reported hits by rule and commit, never the term, and with a list path that named no file stopped with exit 2.
5. WHEN a push runs the `pre-push` hook, THEN the check reads git's hook input and scans only what the push sends: each ref's commits, the name it gets on the remote, and the messages of the tags it sends; see [the term check](../../../docs/reference/term-check.md#what-it-scans).
   Test: `test/terms.bats` "push mode scans only what the push sends", "push mode checks the name a ref gets on the remote" and "push mode checks the message of a tag it sends"
6. WHEN a push sends a ref the remote has, and this clone has the remote's tip of it, THEN the check scans the commits since that tip, each ref's range on its own, and a hit in any ref stops the whole push.
   Test: `test/tasks.bats` "pre-push hook blocks a private term in an updated branch" and "pre-push hook checks every ref of a push"; `test/terms.bats` "push mode scans each ref's range on its own"
7. WHEN a push sends a ref the remote lacks, or one whose remote tip this clone lacks, THEN the check scans the commits missing from the remote's `main`, or every commit of the ref if the clone has no copy of that `main`.
   Test: `test/tasks.bats` "pre-push hook blocks a private term in a new branch"; `test/terms.bats` "push mode falls back to the remote's main for an unknown tip"; by hand on 2026-12-08: a push of this branch to a new bare repository by path, with a test list matching a phrase in the branch's commit message, checked the whole history in under two seconds and stopped the push.
8. WHEN a push deletes a ref, THEN the check scans nothing for it.
   Test: `test/terms.bats` "push mode skips a deleted ref"
9. IF the hook input names an object the clone cannot read, THEN the check exits 2 and the push stops.
   Test: `test/terms.bats` "push mode stops on an object it cannot read"

## Out of scope

- The private list's format, the `pre-commit` and `commit-msg` hooks, and the rule that a hit never shows the term, which stay as they were.
- Making the hooks required: git offers no way for a repository to turn them on.
- The repository settings, which a maintainer changes around the merge: the required check in the gate ruleset just before queueing, the `PRIVATE_TERMS` secret and the `private-terms` environment after, in the order the pull request gives.
