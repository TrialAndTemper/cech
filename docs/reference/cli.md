# The `cech` CLI

The commands `cech` has now, and the output promises every command keeps ([ADR 15](../adr/0015-the-cech-cli.md)).
The golden files in `cli/internal/app/testdata/` hold the exact output of each command, and `commandline.golden` the help of every command.

## Commands

| Command | Does |
| --- | --- |
| `cech version` | Prints `cech <version>`; with `--json`, one object with `version`, `go`, `os` and `arch` |
| `cech build` | Writes the files generated from a marketplace's sources ([Generated files](generated-files.md)) |
| `cech eval --check` | Checks the eval cases in `evals/` without running an agent ([Evals](evals.md)) |
| `cech init` | Pins one managed marketplace in a project ([Project configuration](project-config.md)) |
| `cech completion <shell>` | Prints a completion script for the shell to source |
| `cech help [command]` | Prints the help of `cech` or of a command |

### `cech build`

| Flag | Effect |
| --- | --- |
| none | Writes the generated files, and prints `created <path>`, `updated <path>` or `removed <path>` for each file it changes, in path order |
| `--check` | Writes nothing, prints `create <path>`, `update <path>` or `remove <path>` for each file that differs from what it would write, and fails when any does, saying on stderr how many |
| `--dry-run` | Prints the same lines as `--check`, but does not fail |
| `--release V` | Builds a catalogue release ([A marketplace](marketplace.md#release-builds)) |
| `-C DIR` | Runs in `DIR`, the marketplace's root, instead of the current directory |
| `--json` | Prints one object with `mode`, `ok`, `files`, `skipped` and `errors`; each entry in `files` and `skipped` has a `path` and a `change` |

### `cech eval`

`cech eval` needs `--check`; without it, the command line is wrong.

| Flag | Effect |
| --- | --- |
| `--check` | Checks the eval folders, and prints each finding on stdout as `<path>: <problem>`, with the path from the marketplace root, in path order; with any finding, it fails and says on stderr how many |
| `-C DIR` | Runs in `DIR`, the marketplace's root, instead of the current directory; an empty `DIR` is a wrong command line |
| `--json` | Prints one object with `ok`, `cases` (the number of case folders found), `recordings` (the number of recordings read), `findings`, each with a `path` and a `message`, and `errors` |

It reads the marketplace as `cech build` does.
When `cech build` would reject a source, it reports that as an error and checks no eval folder, so a folder with no `data/marketplace.toml` fails.
A marketplace with no plugins and no `evals/` passes with nothing checked, and says so on stderr, or with `--json` reports no cases.
A denied read skips the rest of its case or folder.
It also skips the check of minimum cases for the plugin it affects, or for every plugin when the denied folder is above the case folders, such as `evals/` or a category.
An error says what was skipped.
The command then exits 3, unless a finding or another error makes it exit 1.

### `cech init`

`cech init` creates [`.cech/config.toml`](project-config.md) and declares the pinned marketplace in `.claude/settings.json` and `.codex/config.toml`.
It sets every plugin of the pinned catalogue to `false` under the versioned name and the bare namespace.
Other settings keep their bytes, and existing files keep their mode.
The command refuses symlinks at the settings paths or their parent directories.

| Flag | Effect |
| --- | --- |
| `--source URL` | Uses this Git repository in a [supported form](project-config.md), defaulting to `https://github.com/TrialAndTemper/cech.git` |
| `--ref TAG` | Pins this catalogue release tag, or the highest final release in SemVer order when omitted |
| `--dry-run` | Reports the same plan without writing files |
| `-C DIR` | Runs in this project root instead of the current directory |
| `--json` | Prints one object with `mode`, `ok`, `files` and `errors` |

Git fetches only the selected tag, and `init` checks the catalogue name against the marketplace namespace and tag.
The source must [reserve catalogue release tag names](marketplace.md#release-builds) for tags throughout the lifetime of the repository.
With no final release, pass `--ref` to choose a release candidate.
If a branch has the same name as the selected tag, `init` exits 1 before it writes any files.
An existing `.cech/config.toml` or marketplace or plugin entries under the namespace or any of its release names cause an error.
Malformed settings and duplicate keys also cause an error.
The command stages all three files, replaces each atomically, and reads each back before reporting success.
If publishing, reading back or reporting the result fails, it attempts to roll back each file it published.
It preserves edits it detects before restoring or removing a file and reports paths it could not roll back.
A save by another process between the check and the restore or removal can be lost.

By default, stdout lists `created <path>` or `updated <path>` for each changed file in path order.
A dry run uses `create <path>` or `update <path>`.
JSON uses `mode` values `init` and `dry-run`, and `files` holds entries with `path` and `change` (`create` or `update`).
On failure, `ok` is false, `files` is empty, and `errors` lists the findings.

## Output

- Results go to stdout, and messages and errors to stderr.
- Every command except `help` and `completion` takes `--json`, and then prints one JSON object on stdout, even when it fails once its arguments and flag values are accepted.
  After an internal error, such as a panic, stdout holds no valid JSON, and the command exits 1.
- A command never reports success for a check it could not run, and after a partial success it says what it skipped.
- A command that writes files takes `--dry-run`, which reports the changes and writes nothing.

### Exit status

| Status | Means |
| --- | --- |
| 0 | Done |
| 1 | The command ran and met a failure, including a partial success |
| 2 | The command line is wrong, such as an unknown command or flag, a wrong number of arguments, flags that conflict, or a bad flag value |
| 3 | Something the command needs could not be reached, such as a file it is not allowed to read, so a retry may succeed |

When both 1 and 3 apply, the command exits 1, since a retry cannot fix the failure, and its output names both problems.
No other status is used.

### Compatibility

A minor release of the CLI may add fields to a JSON object.
Removing a field, renaming it or changing its meaning, and changing what an exit status means, is a breaking change ([ADR 24](../adr/0024-what-a-version-change-means.md)).
