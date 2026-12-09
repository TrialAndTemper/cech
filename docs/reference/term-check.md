# The term check

The term check keeps content specific to a private organisation out of CECH ([ADR 4](../adr/0004-vendor-neutrality.md)).
It is the `terms` gate, run by `scripts/check-terms` through `mise run terms`, and it matches with the Betterleaks version pinned in `mise.toml`.
How to set up a private list, and what to do with a false positive, is in [CONTRIBUTING.md](../../CONTRIBUTING.md#keep-cech-vendor-neutral).

## Tiers

| Tier | Source | What it flags |
| --- | --- | --- |
| Generic rules | `checks/terms/rules.toml`, plus Betterleaks' default secret rules | Shapes that suggest content copied from a private environment: email addresses outside the allowlist, cloud account and resource ids, signed or shared-access URLs and single-sign-on user formats |
| Message rules | `checks/terms/messages.toml` | In commit and tag messages and ref names only: issue keys from other trackers, since CECH refers to its own issues as `#N` |
| Vendor names | `checks/terms/names.txt` | Product and brand names CECH does not cover, since such a name hints at whose private stack the content came from |
| Private terms | The file named by `CECH_PRIVATE_TERMS`; if it is unset, `.private/denylist.txt` in the clone, which git ignores, or else `cech/private-terms.txt` under `XDG_CONFIG_HOME`, by default `~/.config` | Terms a contributor or maintainer must never let reach CECH |

The vendor names list matches whole words, ignoring case, with spaces, `-` and `_` between words optional and interchangeable.
Only listed names are flagged; a skill about a public product drops the name from the list.

The private list holds one case-insensitive RE2 regular expression per line, with `#` starting a comment line; a line may not contain `'''`.

## What it scans

| Mode | Scans | Used by |
| --- | --- | --- |
| none | The staged tree, ref names and tag messages, and the commits in `CECH_RANGE` if it is set, else those missing from `origin/main`, or every commit reachable from `HEAD` when `origin/main` is absent | CI and `mise run check` |
| `--staged` | The staged tree | The `pre-commit` hook |
| `--message FILE` | One commit message | The `commit-msg` hook |
| `--range RANGE` | The staged tree, ref names, tag messages, and the diffs, paths and messages of the commits in the range | A contributor, or the maintainer who queues a pull request, by hand |
| `--all` | The same for every commit reachable from any ref | A contributor, by hand |
| `--push REMOTE` | Only what a push sends, from the lines git gives a `pre-push` hook on stdin: the diffs, paths and messages of the commits each ref sends, the name each ref gets on the remote, and the messages of the tags it sends | The `pre-push` hook |

In `--push` mode, the commits a ref sends are:

- for a ref the remote has, those since its tip there, if this clone has that commit;
- otherwise, those missing from the remote's `main`, or every commit of the ref if this clone has no copy of that `main`.

A deleted ref sends nothing, and a hit in any ref stops the whole push.
Fetch the remote's `main` first, so that the scan leaves out commits the remote already has.

Betterleaks scans Git history in isolation with on-demand fetching of Git objects disabled.
A partial clone such as `git clone --filter=blob:none` can have a commit but lack a file version needed to scan its diff.
If a history scan fails because an object is missing, check out the branch in a regular clone with full history and rerun the same command there.
CI already uses full checkouts.

CI runs only the public tiers.
The private tier runs wherever a private list exists: in the git hooks, which `mise install` turns on, and when a contributor or maintainer runs the check by hand.
If `CECH_PRIVATE_TERMS` is set but is not a readable file, the check cannot run, and its error leaves out the path; without either default file, the private tier is skipped and the check says so.
The gate scans files and diffs without unpacking archives.

## Exceptions

- A false positive on a public tier gets an entry in the tier's allowlist in `checks/terms/`, or the marker `cech-terms: allow <reason>` on the same line.
- A `.betterleaksignore` file in the index or at the repository root stops the check.
  The legacy name `.gitleaksignore` also stops it.
- The gate reports findings even on lines marked `betterleaks:allow` or with the legacy `gitleaks:allow` marker.
- Allowlists and the marker do not apply to the private tier; a false positive there is fixed in the list itself.

## Output

- A private-tier hit names the file, the line and the term's line number in the list, never the term.
- If a file path holds a private term, later private-tier hits print only their rule and commit.
- While the private tier has hits, public hits print only their rule, since their text or path could hold a private term.
- Exit status: 0 clean, 1 hits found, 2 the check could not run.
- In `--push` mode, `ref-names:<N>` and `tag-messages:<N>` count the names and tag messages in the order the push sends them.
