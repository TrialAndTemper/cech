# 26. Eval runs in containers

- Status: accepted
- Date: 2026-11-26
- Deciders: Michał Bożek

## Context

[ADR 25](0025-evals.md) item 6 has `cech eval` drive both harnesses, with each arm out of the other's reach.
A release needs hundreds of model runs, so where they run and on whose account decides what they cost.

Measured on 2026-11-26 with Claude Code 2.1.332 and Codex CLI 0.171.0, on a test plugin:

- a run took about 10 s on Claude Code and 13 to 20 s on Codex, and one login ran 6 Claude Code or 4 Codex runs at once without error;
- in 6 of 10 Codex runs without the plugin, Codex searched the disk, found the plugin's skill on the host and followed its instructions.

A run holds a live credential, and a skill under test can tell the model to run any command.

Read on 2026-11-26, with those versions installed:

- `claude setup-token` makes a one-year token for scripts and CI that draws on the user's subscription.
- Codex's docs allow a ChatGPT login in CI only on trusted private runners, never for public or open-source repositories; an API key is billed per token.

OpenAI's Terms of Use for individuals, read on 2026-12-14, forbid "automatically or programmatically extracting data or Output".

CECH cannot pay for API keys.

Checked on 2026-11-27 on Fedora 44, with Podman and SELinux enforcing: a container on an internal network resolved no outside name, and its gateway refused a connection on port 22.
Docker, macOS and Windows were not checked.

## Decision

1. **One container per run.**
   `cech eval` starts every run in a fresh container from one image, pinned by digest.
   The image pins each harness's version, as [ADR 5](0005-gates-and-tool-pins.md) item 8 allows.
   The container sees only that run's workspace and home folder, and reaches only the hosts its harness needs.
   A harness whose licence forbids passing it on, such as Claude Code, stays out of the image: `cech eval` installs the version the image pins on the maintainer's machine and lends it to each run.
2. **Arms run alike.**
   A case's arms run in one batch: on one commit, with the same image, harness, model and `cech` version, whether one `cech eval` command makes the runs or several do.
3. **No credential in the results.**
   `cech eval` hands each run only its harness's credential and writes none into the results, which are attached to a release.
   On Claude Code it is an API key or a maintainer's own `claude setup-token` token; on Codex it is an API key, since Codex's docs and those terms rule out a ChatGPT login.
4. **The same command everywhere.**
   The same `cech eval` command and image can run on a maintainer's machine or in CI.
   Until CECH has API keys, model runs happen on a maintainer's machine, on that maintainer's own credentials.

## Consequences

- A machine that runs evals needs Docker or Podman, and CECH builds and pins the image.
- Isolation does not depend on a harness's own sandbox.
- Runs on a subscription count against that maintainer's plan limits, and Codex runs spend that maintainer's API credit.
- Moving runs to CI needs API keys that CECH pays for.

## Options considered

- **Runs on the host, in separate folders:** Codex reads outside its workspace, as the runs above showed.
- **Runs on the host in an OS sandbox, Seatbelt on macOS or Bubblewrap on Linux:** each platform needs its own sandbox and settings, and Windows has neither, where Docker and Podman give one interface (item 4).
- **A virtual machine or microVM per run:** a kernel of its own would hold back a skill that exploits a kernel flaw, but CECH would need a different VM tool on each platform, where Docker and Podman give one interface (item 4).
- **Sandcat** (VirtusLab, at commit `405ed10`, read on 2026-11-26): built for one interactive session, with no release to pin, Docker only, unpinned tools and cache volumes shared across runs.
- **Anthropic's sandbox-runtime** (0.0.83, read on 2026-11-26): limits a process's files and network without a container, but runs the host's harness versions, with Windows support in alpha.
- **API keys in CI now:** no money for them.
- **Claude Code in the published image:** its licence reserves all rights, so CECH may not pass it on.
- **A maintainer's ChatGPT login for Codex:** Codex's docs and OpenAI's terms rule it out (item 3).
- **A maintainer's subscription logins in CI:** Codex's docs rule this out for a public repository, and a Claude Code token is tied to one person's plan.
