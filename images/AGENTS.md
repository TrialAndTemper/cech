# Agent operating contract: images

## Where am I?

`images/` holds the container images that CECH builds and publishes.
So far there is one, `eval/`, the image `cech eval` starts every model run in ([ADR 26](../docs/adr/0026-eval-runs-in-containers.md) item 1).
This layer adds to the root [AGENTS.md](../AGENTS.md), which still holds for these paths.

## What belongs to this layer?

Everything under `images/`: each image's `Containerfile`, the files it pins and the scripts it runs.

## Local boundaries

- Pin every input with its checksum: base images by digest, Debian packages from a snapshot, and each harness at an exact version in a `package.json` and its `package-lock.json` ([ADR 5](../docs/adr/0005-gates-and-tool-pins.md) item 8).
- Take the newest release that is at least a week old ([ADR 5](../docs/adr/0005-gates-and-tool-pins.md) item 10).
- Never put Claude Code in an image: its licence keeps CECH from passing it on, so `eval/` holds only its pins, in `claude-code/`, and `cech-install-claude-code` installs that version on the maintainer's machine at run time ([ADR 26](../docs/adr/0026-eval-runs-in-containers.md) item 1).
- Pass on every third-party program with its licence and notice files, in `/usr/share/doc/<name>/` beside the copyright files Debian keeps for its packages: when a package leaves them out, as Codex's npm packages do for Codex and the bubblewrap and ripgrep it bundles, commit them under `eval/licenses/`, and give each a smoke row in the eval image workflow.

## Routing

| Change | Destination | Rule or reference |
| --- | --- | --- |
| The eval image's build: its base images, packages and how it runs | `eval/Containerfile` | [ADR 26](../docs/adr/0026-eval-runs-in-containers.md) item 1 |
| Codex's version, with its licence files | `eval/package.json`, `eval/package-lock.json` and `eval/licenses/codex/` | [ADR 5](../docs/adr/0005-gates-and-tool-pins.md) items 8 and 10 |
| Claude Code's version, and how it is installed | `eval/claude-code/`, `eval/cech-install-claude-code` | [ADR 26](../docs/adr/0026-eval-runs-in-containers.md) item 1 |
| How the image is published; a pull request then puts the new digest in the CLI | `.github/workflows/eval-image.yml`, which the root layer owns | [ADR 26](../docs/adr/0026-eval-runs-in-containers.md) item 1 |

## How to work

- **Build:** `podman build --tag cech-eval:local images/eval/`, or the same with `docker`.
- **Verification:** `mise run lint:shell` checks the image's executables, which are POSIX sh, executable, with `#!/bin/sh` as their first line; the eval image workflow builds the image for amd64 and arm64 and runs its smoke test.

## Self-update and layer growth

Keep this file on the same five questions as the root, and add a section to it, not a new layer, for each new image.
