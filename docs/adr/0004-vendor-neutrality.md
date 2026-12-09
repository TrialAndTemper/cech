# 4. Vendor neutrality

- Status: accepted
- Date: 2026-10-16
- Deciders: Michał Bożek

## Context

Organisations extend CECH with marketplaces of their own.
If the core holds one private organisation's names, hosts or products, it is no longer neutral and may leak private details.
A leak in public git history is hard to undo.

## Decision

1. **No content specific to a private organisation** in tracked files or in git metadata (commit messages, branch and tag names, release notes).
   This means its internal names, hosts, emails, products, ids, private tracker keys, and quotes from private sources.
   - Allowed: author, `Signed-off-by:` and co-author identities, credits allowed by [ADR 3](0003-licence-and-contributions.md), and CECH's own `#N` issue references.
2. **Examples use invented data:** `example.com`, `*.example`, `*.test`, the company `acme`.
   A skill about a public product may name it.
3. **Organisation needs become generic ideas.**
   A private tracker becomes the `issue-tracker` role with a public adapter.
   A brand becomes a brand contract with an invented demo.
   The organisation's own version lives in its extension.
4. **A term check enforces this** in CI, and the git hooks, on by default, run it before each commit, on each commit message and before each push.
   Its public tiers live in git: generic rules for shapes that suggest copied private content, and a list of vendor names CECH does not cover.
   Its private tier lives outside git, in each contributor's own list, and a hit never reveals the term.
   The private tier runs only on contributors' own machines, never in CI, so no ruleset can require it.
   A contributor with a list keeps the hooks on, and a maintainer runs the private tier over a pull request's commits before queueing it.
   A false positive on a public tier is allowed in git with its reason; an exception to a private term stays in the private list.

## Consequences

- A private term that its author's list misses reaches the pull request's public branch; the maintainer's check keeps out of `main` only the terms on that maintainer's list.

## Options considered

- **Review only:** people miss things, above all in commit messages.
- **Hashed private terms in git:** short terms are easy to guess; extra machinery for little secrecy.
- **All terms private:** CI would check nothing, and a contributor without a list would get no check at all.
- **The private tier in CI, from a secret:** a hit is already public once CI runs, and each run waits for a maintainer's approval.
- **Required hooks:** git lets a contributor skip or turn off any hook.
- **GitHub push protection with custom patterns:** on 2026-12-08 it needed a paid plan, and it keeps one shared list on GitHub.
