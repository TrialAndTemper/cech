# The private term tier leaves CI

The private tier of the term check runs only on a contributor's own machine, from their own list: in the optional git hooks, now also before each push, and by hand, as a maintainer does before queueing a pull request; CI runs only the public tiers ([ADR 4](../../docs/adr/0004-vendor-neutrality.md) item 4).

## Acceptance criteria

1. IF `CECH_PRIVATE_TERMS` is set, even to an empty value, but names no file, THEN the check exits 2 and says so.
   Test: to be written
2. WHEN `CECH_PRIVATE_TERMS` is unset and `.private/denylist.txt` is absent, THEN the check skips the private tier, says so, and takes its exit status from the public tiers alone.
   Test: to be written
3. WHEN a maintainer runs the commands in [CONTRIBUTING.md](../../CONTRIBUTING.md#for-maintainers) before queueing a pull request, THEN the private tier scans that pull request's commits, and each hit in them names its commit.
   Test: to be written
4. WHEN a push runs the `pre-push` hook, THEN the check reads git's hook input and scans only what the push sends: each ref's commits, the name it gets on the remote, and the messages of the tags it sends; see [the term check](../../docs/reference/term-check.md#what-it-scans).
   Test: to be written
5. WHEN a push sends a ref the remote has, and this clone has the remote's tip of it, THEN the check scans the commits since that tip, each ref's range on its own, and a hit in any ref stops the whole push.
   Test: to be written
6. WHEN a push sends a ref the remote lacks, or one whose remote tip this clone lacks, THEN the check scans the commits missing from the remote's `main`, or every commit of the ref if the clone has no copy of that `main`.
   Test: to be written
7. WHEN a push deletes a ref, THEN the check scans nothing for it.
   Test: to be written
8. IF the hook input names an object the clone cannot read, THEN the check exits 2 and the push stops.
   Test: to be written

## Out of scope

- The private list, the `pre-commit` and `commit-msg` hooks, and the rule that a hit never shows the term, which stay as they were.
- Making the hooks required: git offers no way for a repository to turn them on.
- The repository settings, which a maintainer changes around the merge: the required check in the gate ruleset just before queueing, the `PRIVATE_TERMS` secret and the `private-terms` environment after, in the order the pull request gives.
