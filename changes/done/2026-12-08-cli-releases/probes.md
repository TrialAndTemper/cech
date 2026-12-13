# The probes

The probes ran in throwaway public repositories of the organisation, since deleted.
Each had this change's workflow and release program on its `main` as they stood on the day, a release app of its own, and the host settings that [CLI releases](../../../docs/reference/cli-releases.md#host-settings) lists, except that the first three probes' tag creation ruleset targeted `refs/tags/cli/v*`.

| Probe | Days | What it ran |
| --- | --- | --- |
| First | 2026-12-09 | An earlier draft of the workflow, before review added the vulnerability check, the tag recheck, the draft made before the tag and the checks of the release's files |
| Second | 2026-12-11 and 2026-12-12 | A workflow that pushed the tag and then published the draft; its `main` also held a commit that moved Go to 1.27.5, since the vulnerability check refused 1.27.4 for a flaw in `encoding/json`, and its repository had the first one's name, so the first probe's release tags stayed reserved there |
| Third | 2026-12-13 | A workflow that publishes the draft and so makes the tag; its release program still let **plan** take an older commit of `main` |
| Fourth | 2026-12-13 | A workflow with the ruleset on `refs/tags/cli/**/*`, before review added the step `check the tagged release`, the vulnerability check on a run for a tag that exists, the check that a new release runs the commit's own workflow, **plan**'s tag list without the version's own tag, and publish's retry and the condition of the check after it |
| Fifth | 2026-12-14 | In the fourth probe's repository, with its workflow: an organisation owner made `cli/v0.6.0` with only a draft on it while the creation ruleset was off, and deleted the tag with the ruleset `release tags` off |

In the fifth, the run for `0.6.0` that followed deleted the draft and published the immutable `cech 0.6.0`, which made the tag again.
It ran on the next commit of `main`, which only removed a probe-only workflow.
So the host lets a deleted tag's name be used again; the rule that the version is released again only on the tag's commit was not probed.
Only [the stand-in checks](stand-in.md) ran the plan step, the draft job's steps `check the tagged release` and `draft`, and the publish job's run steps, most of them as the steps stood on 2026-12-13; they say which rows ran again with the steps as this change's last commit holds them.
