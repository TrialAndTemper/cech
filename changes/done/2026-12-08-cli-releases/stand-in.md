# The stand-in checks

On 2026-12-13 the run scripts of the **plan** job's step `plan`, the **draft** job's steps `check the tagged release` and `draft`, and the **publish** job's run steps were taken from `.github/workflows/release-cli.yml` as they stood that day and run as the workflow's `shell: bash` runs them, with `-e` and `-o pipefail`, with a stand-in `gh`, or for `plan` a stand-in `mise`, on `PATH`.
On 2026-12-14 some rows ran again with the steps as this change's last commit holds them: *No release*, *Published with other files*, *Published, the tag on another commit* and *Another release on the tag*, *Two releases on the tag after making the draft* and *The draft's files differ after six tries*, *A release tag made since **plan** ran* and *Reading the tags fails*, whose messages changed, *The version's tag, which **plan** saw, deleted since*, which is new, *The publishing request fails three times*, *A draft on the commit with the files built, as a failed publishing request leaves* and *No release* without the tag, which now print the draft's ID, and every row in which a draft step reads or deletes a draft.
By then both draft steps logged each draft before deleting it and warned of a draft made by, or with a file uploaded by, someone other than `github-actions[bot]`; the rows that quote *the same message* as a re-run row print it from the same line of the step, and ran with its earlier wording.
The stand-in `gh` logged each call and answered it from files that set up the state: the releases of the tag with their commits, the draft's tag, commit and draft flag, each release's files by digest, name and label, the release tags, and requests that fail, some with `HTTP 404` or `HTTP 502`.
A stand-in publishing request published the draft and made its tag.
The stand-in `mise` printed a plan with the tag's existence set.
Each row is one state; its result is the step's exit status and its message, or what it did.
The `if` conditions of the steps were read in review.

## plan

| State | Result |
| --- | --- |
| No tag, the commit is the run's | 0 |
| No tag, the commit is not the run's | 1; `this run has the workflow of … not of the commit; start a new run with main's newest commit` |
| The tag on the commit, which is not the run's | 0 |

## draft, with the tag

| State | Result |
| --- | --- |
| Published with the files built | 0; `already published with these files` |
| Published with the files built, and a writer's draft | 0; the same message |
| Published with other files | 1; `holds files this run did not build … record it, delete it at once and report it as the release guide says` |
| Published with a label on a file | 1; the same message |
| No release | 1; `has no published release and no draft on … with the files built … report any draft listed below and follow the release guide's Delete an unpublished tag` |
| A draft on the commit with the files built, as a failed publishing request leaves | 0; `has draft … on … with the files built; publish finishes it`, with the draft's ID for **publish** |
| Two drafts on the commit with the files built | 0; the same, and deletes the second, after the line of who made it, when, and who uploaded its files, and `draft … is not this workflow's, as no run makes a second draft on a tag; deleting it, so report it as the release guide's Report tampering says` |
| A writer's draft with the files built on another commit, listed first, and the draft on the commit | 0; the same, and deletes the writer's draft after the same warning and line |
| Only a draft with other files | 1; the message for no release, listing the draft, and deletes nothing |
| Only a draft with the files built on another commit | 1; the same |
| Listing the releases fails | 1; `could not list the releases` |
| Reading a release fails | 1; `could not read release` |
| Reading a draft before deleting it fails | 1; `could not read draft`, and deletes nothing |
| Deleting a draft fails | 1; `could not delete draft` |

## draft, without the tag

| State | Result |
| --- | --- |
| No release | 0; makes the draft and prints `made draft … of` with its ID |
| An earlier run's draft and a writer's | Deletes both, each after a line of who made it, when, and who uploaded its files, and warns `draft … was made by, or has a file uploaded by, someone other than github-actions[bot]` of the writer's alone; run up to making the draft |
| The workflow's draft, one of its drafts with a writer's file, and a writer's draft with a file of the workflow's | Deletes all three, each after its line, and warns of the second and third; run up to making the draft |
| Reading a draft before deleting it fails | 1; `could not read draft`, and deletes nothing |
| A tag made since **plan** ran | 1; `was made after plan ran … this run is stale` |
| A published release | 1; `was published after plan ran; this run is stale` |
| Listing the releases fails | 1; `could not list the releases` |
| Reading the tag fails | 1; `could not read the tag` |
| Deleting a draft fails | 1; `could not delete draft` |
| Making the draft fails | 1; `could not make the draft … start a new run, which replaces it` |
| Two releases on the tag after making the draft | 1; `should have only this run's draft, but has 2 releases … record them as the release guide says, then start a new run` |
| The draft's files differ after six tries | 1; `does not hold exactly the files built; nothing was tagged, so record the releases on the tag as the release guide says, then start a new run` |

## publish

| State | Result |
| --- | --- |
| The draft as **draft** left it | 0; publishes it in one request with `make_latest=false` and the tag, commit, title, notes and pre-release flag, then checks it |
| The publishing request fails once | 0; sends it again, publishes it, then checks it |
| The publishing request fails three times | 1; `may have happened anyway; fix any host setting the error names, then re-run this job at once` |
| The publishing request fails, but the release is published | 0; sends no second request, then checks it |
| The draft deleted | 1; `was deleted; nothing was published, so start a new run` |
| Reading the draft fails | 1; `could not read release` |
| A file of the draft replaced | 1; `changed after the draft job checked it; nothing was published` |
| A label set on a file of the draft | 1; the same message |
| The draft moved to another tag | 1; `not this run's draft … nothing was published` |
| The draft moved to another commit | 1; the same message |
| The tag made on another commit | 1; `was made after plan ran … this run is stale` |
| The tag made on the commit, the release still a draft | 0; publishes it, then checks it |
| The same, and a release tag made since **plan** ran | 0; publishes it, then checks it |
| A release tag made since **plan** ran | 1; `the CLI release tags changed since plan ran (now: …)` |
| Every release tag deleted since **plan** ran | 1; the same, with `now: none` |
| The version's tag, which **plan** saw, deleted since, the other tags unchanged | 1; `was deleted since plan saw it; nothing was published` |
| Tags that name no version: `cli/v1/x`, `cli/x`, `cli/vnext` | 0; publishes it |
| Reading the tags fails | 1; `could not read the CLI release tags` |
| Another release on the tag | 1; `has another release … nothing was published, so act as the release guide says` |
| Listing the releases fails | 1; `could not list the releases` |
| Published, with the files and the tag on the commit | 0; checks it |
| Published, the tag on another commit | 1; `not the one this run built; record it, delete it at once and report it as the release guide says` |
| Published, a file differs | 1; the same message |
| Published, the tag not readable yet (`HTTP 404`) | 1, after five tries; `does not show as published with its tag yet; re-run this job` |
| Published, reading the tag fails (`HTTP 502`) | 1; `could not read the tag` |
| Re-run by someone other than the person who started the run | 1; `re-ran a run that … started; start a new run instead` |
| Re-run by the person who started the run | 0 |
