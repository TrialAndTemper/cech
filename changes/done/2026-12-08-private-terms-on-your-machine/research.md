# Where a contributor keeps the private list

An editor or another git client may start the git hooks without the user's shell profile, so a `CECH_PRIVATE_TERMS` set there does not reach them, and the private tier is skipped.
This note records how other places for the list behave from such a client; the decision and its reason are in the commit that made this change.

## Method

Checked on 2026-12-09 with mise 2026.12.3 and git 2.56.1 on Linux.
Each run went through `env -i`, with `HOME` set to an empty folder, `PATH` holding only mise and the system tools, and mise's data folder pointed at the installed tools, as a client without the shell profile would start a hook.
The list held one term that matches nothing.
Each setup ran `mise run terms -- --staged`; the mise setups and the per-user file also ran a real push through `scripts/hooks/pre-push` to a scratch bare repository.
The override row ran the task with `CECH_PRIVATE_TERMS` naming a readable list, and mise's global config naming a missing one.

## Results

| Setup | Result |
| --- | --- |
| No setting | `terms: private tier skipped (no list)` |
| `mise set --global CECH_PRIVATE_TERMS="$HOME/list.txt"` | `terms: ok` from the task and from the push: the hook read the list |
| `CECH_PRIVATE_TERMS = "{{env.HOME}}/list.txt"` under `[env]` in mise's global config | `terms: ok` |
| `CECH_PRIVATE_TERMS = "~/list.txt"` under `[env]` in mise's global config | exit 2: mise does not expand `~`, so the check found no file |
| `git -c cech.privateTerms=~/list.txt config --type=path --get cech.privateTerms` | the full path: a git config key would reach the hooks too |
| `CECH_PRIVATE_TERMS` on the command line, and another value in mise's global config | exit 2: mise's value overrides the command line's |
| The list saved as `~/.config/cech/private-terms.txt`, which the check reads when `CECH_PRIVATE_TERMS` is unset | `terms: ok` from the task and from the push: the hook read the list |

## Findings

- mise's global config reaches the hooks from any client, because every hook runs the check through `mise run`, but its value overrides one given on the command line, so a run with another list, as a maintainer's, would silently use the global one.
- A git config key would also reach them, but it would not let the check run without mise, which installs Betterleaks.
- A file at a fixed path under the user's config folder reaches the hooks with no setting at all, since `HOME` is set however a hook starts, and leaves `CECH_PRIVATE_TERMS` free for a single run, so `CONTRIBUTING.md` tells contributors to keep their list there.
