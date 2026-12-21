# How others show what changed since a review

Read on 2026-12-21.
Nothing here is copied into CECH; it informed the design.

## Comments on a pull request

- [svenvanheugten/gh-post-range-diff](https://github.com/svenvanheugten/gh-post-range-diff) (MIT) posts a range-diff after each push: one collapsed block per changed commit, and an option, added after a report that the comments on large pull requests were too long, that counts the unchanged commits instead of naming them.
  It does not keep the comment under GitHub's limit.
- [fungi-protocol/post-range-diff-comment](https://github.com/fungi-protocol/post-range-diff-comment) (MIT) lists every commit pair with its lines added and removed and its files, then one collapsed block per changed commit, with the command that reproduces it.
  Over 65,000 bytes it halves the largest commit's patch until the comment fits, marks it as truncated, and writes the whole range-diff to the job summary.
  It runs on `pull_request_target`, which [ADR 5](../../../docs/adr/0005-gates-and-tool-pins.md) rules out for CECH.
- A [scylladb](https://github.com/scylladb/scylladb/pull/32065) workflow cuts the range-diff at about 60,000 characters.
- [Rust's triagebot](https://forge.rust-lang.org/triagebot/range-diff.html) posts only a link, when the base moved, to a range-diff page its own service builds from the two pairs of SHAs.
- All of these compare one push with the next; CECH compares the approved head with the current head.

## Review tools

- [Gerrit](https://gerrit-review.googlesource.com/Documentation/user-review-ui.html) compares any two patch sets file by file, with each file's changed lines, and leaves out files changed only by the rebase.
- [Reviewable](https://docs.reviewable.io/files.html) keeps each revision, matches rebased commits by their messages, and stops showing diffs past a size.
- GitHub's own force push "Compare" link diffs the two heads, so a rebase shows the base's changes too; its [stacked pull requests](https://docs.github.com/en/pull-requests/reference/stacked-pull-requests) keep approvals through a rebase that changes no diff, with no range-diff.

## Mailing lists

- git's [MyFirstContribution](https://git-scm.com/docs/MyFirstContribution) and the kernel's [submitting-patches](https://docs.kernel.org/process/submitting-patches.html) ask the author for a short note on what changed since the last version; `format-patch --range-diff` adds the range-diff to the cover letter as a supplement.
- The [git-range-diff manual](https://git-scm.com/docs/git-range-diff) calls a plain diff of diffs "a bit hard to read".

## Size

- [Google's guide](https://google.github.io/eng-practices/review/developer/small-cls.html) calls about 100 lines a reasonable change and 1,000 usually too large.
- GitHub's [repository limits](https://docs.github.com/en/repositories/creating-and-managing-repositories/repository-limits) load 400 lines of a file's diff before asking.
- GitHub refuses a comment over its limit, "Body is too long (maximum is 65536 characters)", rather than shortening it; the limit is not documented, and reports differ on whether it counts characters or bytes.
