#!/usr/bin/env bats
# shellcheck shell=bats
# shellcheck disable=SC2154 # bats sets BATS_*, status and output; helpers.bash sets SRC
# Tests of scripts/check-adr, the gate on ADR numbering, index, length
# and links (ADR 1 items 4, 6 and 7). As CONTRIBUTING.md asks of gate tests, each
# case guards a way the gate could pass when it should fail, where
# review would likely miss it, and says which. The other ways were
# checked by hand when the gate was added. The pre-commit hook's run
# on the staged tree has its case in tasks.bats.
#
# Requires: bats (version in mise.toml), git >= 2.28 (init -b), and awk.

load helpers

setup_file() {
  setup_suite_env
  export TEMPLATE="${BATS_FILE_TMPDIR}/template"
  REPO=${TEMPLATE}
  mkdir -p "${REPO}/scripts" "${REPO}/docs/adr"
  cp -- "${SRC}/scripts/check-adr" "${REPO}/scripts/"
  cp -R -- "${SRC}/scripts/lib" "${REPO}/scripts/"
  printf '# 1. First\n\n' > "${REPO}/docs/adr/0001-first.md"
  words 10 >> "${REPO}/docs/adr/0001-first.md"
  printf '# ADRs\n\n1. [First](0001-first.md)\n' > "${REPO}/docs/adr/README.md"
  commit_template
}

setup() {
  use_template
}

# words <n>: print n words of prose, ten to a line.
words() {
  local i
  for ((i = 1; i <= $1; i++)); do
    printf 'w '
    if ((i % 10 == 0)); then printf '\n'; fi
  done
  printf '\n'
}

# plant_adr <lines...>: stage docs/adr/0002-planted.md with the lines.
plant_adr() {
  printf '%s\n' "$@" > "${REPO}/docs/adr/0002-planted.md"
  g add docs/adr/0002-planted.md
}

# add_adr <number> <name> <title>: stage docs/adr/<name> with the title
# line `# <number>. <title>` and a little prose.
add_adr() {
  printf '# %s. %s\n\nw w w\n' "$1" "$3" > "${REPO}/docs/adr/$2"
  g add -- "docs/adr/$2"
}

# set_index <entries...>: stage docs/adr/README.md listing the entries.
set_index() {
  printf '# ADRs\n\n' > "${REPO}/docs/adr/README.md"
  printf '%s\n' "$@" >> "${REPO}/docs/adr/README.md"
  g add docs/adr/README.md
}

# plant_linked <lines...>: stage ADRs 2 and 3, with an index of the
# three, so that ADR 2 holds the lines after its title and a clean tree
# passes; ADR 3 is the target of a link that points forward.
plant_linked() {
  printf '# 2. Second\n\n' > "${REPO}/docs/adr/0002-second.md"
  printf '%s\n' "$@" >> "${REPO}/docs/adr/0002-second.md"
  g add docs/adr/0002-second.md
  add_adr 3 0003-third.md Third
  set_index '1. [First](0001-first.md)' '2. [Second](0002-second.md)' '3. [Third](0003-third.md)'
}

# run_adr: run the gate in the case's repository.
run_adr() {
  run "${REPO}/scripts/check-adr"
}

# Guards an off-by-one in the limit, which reads as "under 800": 800
# words must fail. One line separates its words by tabs, which guards a
# word count that splits on spaces alone.
@test "800 words fail" {
  local prose
  prose=$(words 790)
  plant_adr "${prose}" "$(printf 'w\tw\tw\tw\tw\tw\tw\tw\tw\tw')"
  run_adr
  assert_status 1
  assert_output_has "0002-planted.md: 800 words of prose"
}

# Guards a fence that never closes hiding the rest of the file, as
# CommonMark renders it as code to the end.
@test "an unclosed fence is a finding" {
  local prose
  prose=$(words 900)
  plant_adr '# 2. Planted' '' '   ```toml' "${prose}"
  run_adr
  assert_status 1
  assert_output_has "0002-planted.md:3: this fence never closes"
}

# Guards a change to the awk program that closes a fence on a line that
# CommonMark keeps inside it: another fence character, as the one-liner
# `awk '/^```/{c=!c}'` would, a shorter run, a run with text after it,
# or one indented four or more columns into the fence's container, by
# spaces or by a tab, even when the opener is indented too. The real
# closer would then open a fence that hides the prose after it up to
# the next fence line.
@test "only a matching fence line closes a fence" {
  local inner prose tab
  prose=$(words 800)
  tab=$(printf '\t')
  for inner in '`````' '~~~' '~~~~ x' '    ~~~~' "${tab}~~~~"; do
    plant_adr '~~~~' "${inner}" '~~~~' "${prose}" '~~~~'
    run_adr
    # Name the line that closed the fence.
    assert_status 1 || {
      echo "inner line: ${inner}"
      return 1
    }
    assert_output_has "0002-planted.md: 800 words of prose" || {
      echo "inner line: ${inner}"
      return 1
    }
  done
  # A closer counts its indent from the container, not from the opener.
  plant_adr '  ```' '     ```' '  ```' "${prose}" '```'
  run_adr
  assert_output_has "0002-planted.md: 800 words of prose"
}

# Guards a change that opens a fence on a backtick line whose info
# string holds a backtick, which CommonMark reads as inline code, or on
# a fence line after `>`, which the gate reads as prose: either way the
# prose after it would be hidden up to the next fence line.
@test "a backtick run with a backtick after it, or one after >, opens no fence" {
  local prose
  prose=$(words 800)
  # shellcheck disable=SC2016 # the backticks are the fixture
  plant_adr '```x`' "${prose}" '```' 'code' '```'
  run_adr
  assert_status 1
  assert_output_has "0002-planted.md: 801 words of prose"
  # shellcheck disable=SC2016 # the backticks are the fixture
  plant_adr '> ```' "${prose}" '```' 'code' '```'
  run_adr
  assert_output_has "0002-planted.md: 802 words of prose"
}

# Guards a change that opens a fence on a line indented four or more
# columns outside a list item, by spaces or by a tab: CommonMark reads
# it as part of a paragraph or as indented code, so the prose after it
# would be hidden up to the next fence line. Each way of misreading
# where a list item starts or ends has a fixture: an item that has
# ended, a gap of five columns or of tabs after the marker, a marker in
# indented code, a thematic break, and a number other than 1 after a
# paragraph line. The trailing
# fence line also leaves a fence unclosed, which the case need not
# check.
@test "an indented fence line outside a list item opens no fence" {
  local prose indented
  prose=$(words 800)
  # shellcheck disable=SC2016 # the backticks are the fixture
  for indented in '    ```' "$(printf '\t```')"; do
    plant_adr 'Para' "${indented}" "${prose}" '```'
    run_adr
    # Name the indent that opened the fence.
    assert_output_has "0002-planted.md: 802 words of prose" || {
      echo "after a paragraph: [${indented}]"
      return 1
    }
    plant_adr 'Intro' '' "${indented}" "${prose}" '```'
    run_adr
    assert_output_has "0002-planted.md: 802 words of prose" || {
      echo "after a blank line: [${indented}]"
      return 1
    }
  done
  # A list item ends at the first line indented less than its text.
  plant_adr '- item' '' 'Para' '' '    ```' "${prose}" '```'
  run_adr
  assert_output_has "0002-planted.md: 804 words of prose"
  # Text five or more columns after a marker is code, so the item's
  # text starts one column after the marker, not at that text.
  plant_adr '-     code' '' '      ```' "${prose}" '```'
  run_adr
  assert_output_has "0002-planted.md: 803 words of prose"
  # Two tabs after the marker are a gap of more than four columns.
  plant_adr "$(printf -- '-\t\tcode')" '' '      ```' "${prose}" '```'
  run_adr
  assert_output_has "0002-planted.md: 803 words of prose"
  # The gap after the marker counts from the marker's column.
  plant_adr "$(printf -- '-\tcode')" '' '        ```' "${prose}" '```'
  run_adr
  assert_output_has "0002-planted.md: 803 words of prose"
  # A marker in indented code starts no list item.
  plant_adr 'Intro' '' '    - x' '' '       ```' "${prose}" '```'
  run_adr
  assert_output_has "0002-planted.md: 804 words of prose"
  # A thematic break is no list item.
  plant_adr '* * *' '' '    ```' "${prose}" '```'
  run_adr
  assert_output_has "0002-planted.md: 804 words of prose"
  # Only 1 starts an ordered list after a paragraph line.
  plant_adr 'Some text' '2026. year' '      ```' "${prose}" '```'
  run_adr
  assert_output_has "0002-planted.md: 805 words of prose"
}

# Guards a file list mangled between git ls-files and the read loop,
# such as git quoting a non-ASCII name or the shell splitting one at a
# space: the skip for a file deleted but not staged would then pass
# over the ADR unseen.
@test "an ADR with a space and a non-ASCII letter in its name is checked" {
  local prose
  prose=$(words 800)
  printf '%s\n' "${prose}" > "${REPO}/docs/adr/0002-é b.md"
  g add -- "docs/adr/0002-é b.md"
  run_adr
  assert_status 1
  assert_output_has "0002-é b.md: 800 words of prose"
}

# Guards a moved docs/adr/ or a changed pattern, after which the gate
# would find nothing and pass.
@test "no ADR stops the check" {
  # The template's one short ADR passes.
  run_adr
  assert_status 0
  g rm -q docs/adr/0001-first.md
  run_adr
  assert_status 2
  assert_output_has "no ADR found"
}

# Guards the numbering rule of ADR 1 item 4 losing a case: a gap, a
# number two branches both took, or a log that does not start at 1.
@test "ADR numbers run from 1 with no gap and no number used twice" {
  add_adr 3 0003-third.md Third
  set_index '1. [First](0001-first.md)' '2. [Third](0003-third.md)'
  run_adr
  assert_status 1
  assert_output_has "0003-third.md: no ADR 2 before ADR 3"
  g rm -qf docs/adr/0003-third.md
  add_adr 1 0001-other.md Other
  run_adr
  assert_status 1
  assert_output_has "0001-other.md: ADR 1 has more than one file"
  g rm -qf docs/adr/0001-first.md docs/adr/0001-other.md
  add_adr 2 0002-second.md Second
  set_index '1. [Second](0002-second.md)'
  run_adr
  assert_status 1
  assert_output_has "the first ADR is 2, not 1"
  # MADR names a template 0000-template.md; it must not pass as ADR 0.
  add_adr 0 0000-template.md Template
  set_index '1. [Template](0000-template.md)' '2. [Second](0002-second.md)'
  run_adr
  assert_status 1
  assert_output_has "the first ADR is 0, not 1"
}

# Guards a title whose number does not match its file, which would
# then read as another ADR in the log and in links.
@test "a title must carry the number of its file" {
  add_adr 3 0002-second.md Second
  set_index '1. [First](0001-first.md)' '2. [Second](0002-second.md)'
  run_adr
  assert_status 1
  assert_output_has '0002-second.md:1: the title line must be "# 2. Title"'
  # A blank title would also make the index entry match nothing.
  printf '# 2.  \n\nw w w\n' > "${REPO}/docs/adr/0002-second.md"
  g add docs/adr/0002-second.md
  set_index '1. [First](0001-first.md)' '2. [ ](0002-second.md)'
  run_adr
  assert_status 1
  assert_output_has '0002-second.md:1: the title line must be "# 2. Title"'
  # A tab inside a title is part of it.
  printf '# 2. Sec\tond\n\nw w w\n' > "${REPO}/docs/adr/0002-second.md"
  g add docs/adr/0002-second.md
  set_index '1. [First](0001-first.md)' '2. [Sec](0002-second.md)'
  run_adr
  assert_status 1
  assert_output_has "should read: 2. [Sec"
}

# Guards the index rule of ADR 1 item 7 losing a case: an ADR left out,
# a stale title, entries out of order, an entry for a missing file, or
# no index at all.
@test "the index lists every ADR once, in order, with its title and file" {
  add_adr 2 0002-second.md Second
  set_index '1. [First](0001-first.md)'
  run_adr
  assert_status 1
  assert_output_has "does not list ADR 2, 0002-second.md"
  set_index '1. [First](0001-first.md)' '2. [Old title](0002-second.md)'
  run_adr
  assert_status 1
  assert_output_has "README.md:4: should read: 2. [Second](0002-second.md)"
  set_index '2. [Second](0002-second.md)' '1. [First](0001-first.md)'
  run_adr
  assert_status 1
  assert_output_has "README.md:3: should read: 1. [First](0001-first.md)"
  set_index '1. [First](0001-first.md)' '2. [Second](0002-second.md)' '3. [Gone](0003-gone.md)'
  run_adr
  assert_status 1
  assert_output_has "lists an ADR that does not exist: 3. [Gone](0003-gone.md)"
  set_index '1. [First](0001-first.md)' '2. [Second](0002-second.md)' '   3. [Gone](0003-gone.md)'
  run_adr
  assert_status 1
  assert_output_has "lists an ADR that does not exist:    3. [Gone](0003-gone.md)"
  # An empty numbered item is a list item too.
  set_index '1. [First](0001-first.md)' '2. [Second](0002-second.md)' '3.'
  run_adr
  assert_status 1
  assert_output_has "lists an ADR that does not exist: 3."
  g rm -qf docs/adr/README.md
  run_adr
  assert_status 1
  assert_output_has "no index of the ADRs"
}

# Guards the links rule of ADR 1 item 6 losing its direction: a link to
# a later ADR must fail, and one to an earlier ADR or to the ADR itself,
# or one with an anchor, must not make it fail.
@test "a link to a later ADR is a finding" {
  plant_linked 'See [ADR 3](0003-third.md).'
  run_adr
  assert_status 1
  assert_output_has "0002-second.md:3: links to ADR 3, a later ADR"
  plant_linked 'See [ADR 1](0001-first.md#decision), [ADR 2](0002-second.md).'
  run_adr
  assert_status 0
  plant_linked 'See [ADR 3](0003-third.md#decision).'
  run_adr
  assert_status 1
  assert_output_has "0002-second.md:3: links to ADR 3, a later ADR"
}

# Guards the status exception of ADR 1 item 6 being lost, or widening
# past the ADR's own status line, line 3: a link there may point forward,
# whatever else the line says, and a link anywhere else may not.
@test "a link in the status line may point to a later ADR" {
  plant_linked '- Status: superseded by [ADR 3](0003-third.md)'
  run_adr
  assert_status 0
  plant_linked '- Status: accepted, see [ADR 3](0003-third.md) for more'
  run_adr
  assert_status 0
  plant_linked '- Status: accepted' 'Superseded by [ADR 3](0003-third.md).'
  run_adr
  assert_status 1
  assert_output_has "0002-second.md:4: links to ADR 3, a later ADR"
  plant_linked '- Status: accepted' '' '## Decision' '' '- Status: see [ADR 3](0003-third.md)'
  run_adr
  assert_status 1
  assert_output_has "0002-second.md:7: links to ADR 3, a later ADR"
}

# Guards a gate that skips the status line altogether: the number in a
# link's text is still checked there.
@test "a status line link whose text names another ADR than its file is a finding" {
  plant_linked '- Status: superseded by [ADR 4](0003-third.md)'
  run_adr
  assert_status 1
  assert_output_has 'the text "ADR 4" names another ADR than the file it links to, ADR 3'
}

# Guards the number in a link's text going unchecked, so that a link
# reads as one ADR and opens another.
@test "a link whose text names another ADR than its file is a finding" {
  plant_linked 'See [ADR 3](0001-first.md).'
  run_adr
  assert_status 1
  assert_output_has 'the text "ADR 3" names another ADR than the file it links to, ADR 1'
  # A link that is both wrong in text and forward gives both findings.
  plant_linked 'See [ADR 1](0003-third.md).'
  run_adr
  assert_status 1
  assert_output_has "0002-second.md:3: the text \"ADR 1\" names another ADR"
  assert_output_has "0002-second.md:3: links to ADR 3, a later ADR"
}

# Guards a gate that reads links where it should not: inside a fenced
# code block, where an ADR shows a link as an example, or in a link to
# a file that is no ADR, which has no number to compare.
@test "a link in a code block or to another file is not read" {
  plant_linked '```md' '[ADR 3](0003-third.md)' '```' 'See [the guide](../reference/0009-guide.md) and [other](notes.md).'
  run_adr
  assert_status 0
  # The link after the closed fence is read again.
  plant_linked '```md' 'code' '```' 'See [ADR 3](0003-third.md).'
  run_adr
  assert_status 1
  assert_output_has "0002-second.md:6: links to ADR 3, a later ADR"
}

# Guards a gate that stops at the first link on a line, so that a good
# link in front hides a bad one behind it.
@test "each link on a line is checked" {
  plant_linked 'See [ADR 1](0001-first.md) and [ADR 3](0003-third.md) and [ADR 2](0001-first.md).'
  run_adr
  assert_status 1
  assert_output_has "0002-second.md:3: links to ADR 3, a later ADR"
  assert_output_has 'the text "ADR 2" names another ADR'
}

# Guards a form of link that hides a later ADR from the direction check:
# each form below names ADR 3 from ADR 2 and must be a finding that gives
# the reference and asks for the form of ADR 1 item 6.
@test "a reference to an ADR file in another form is a finding" {
  local form ref count
  for form in \
    'See [ADR 3](./0003-third.md).|./0003-third.md' \
    'See [ADR 3](0003-third.md "Title").|0003-third.md' \
    'See [ADR 3](<0003-third.md>).|0003-third.md' \
    'See [ADR 3]( 0003-third.md ).|0003-third.md' \
    'See [ADR 3](../adr/0003-third.md).|../adr/0003-third.md' \
    'See [ADR 3](docs/adr/0003-third.md).|docs/adr/0003-third.md' \
    'See [ADR 3](https://example.com/docs/adr/0003-third.md).|https://example.com/docs/adr/0003-third.md' \
    'See <a href="0003-third.md">ADR 3</a>.|0003-third.md' \
    '[r]: 0003-third.md|0003-third.md'; do
    ref=${form##*|}
    plant_linked "${form%|*}"
    run_adr
    # Name the form that passed.
    assert_status 1 || {
      echo "form: ${form}"
      return 1
    }
    assert_output_has "0002-second.md:3: \"${ref}\": write a link to an ADR file as [ADR N](NNNN-title.md)" || {
      echo "form: ${form}"
      return 1
    }
  done
  # An earlier file is a finding too, and so is the status line.
  plant_linked 'See [ADR 1](./0001-first.md).'
  run_adr
  assert_status 1
  assert_output_has '0002-second.md:3: "./0001-first.md": write a link to an ADR file as'
  plant_linked '- Status: superseded by [ADR 3](./0003-third.md)'
  run_adr
  assert_status 1
  assert_output_has '0002-second.md:3: "./0003-third.md": write a link to an ADR file as'
  # Leading marks are not part of the reference.
  plant_linked 'See **./0003-third.md**.'
  run_adr
  assert_status 1
  assert_output_has '0002-second.md:3: "./0003-third.md": write a link'
  # Two references joined by a comma are each reported once.
  plant_linked 'See 0001-first.md,0003-third.md.'
  run_adr
  assert_status 1
  assert_output_has '"0001-first.md": write a link'
  assert_output_has '"0003-third.md": write a link'
  count=$(printf '%s\n' "${output}" | grep -c 'write a link' || true)
  [ "${count}" = 2 ] || {
    printf 'want two findings, got:\n%s\n' "${output}"
    return 1
  }
  # A reference definition with no blank gives the path alone.
  plant_linked '[r]:0003-third.md'
  run_adr
  assert_status 1
  assert_output_has '0002-second.md:3: "0003-third.md": write a link'
  # Every bad reference on a line is reported.
  plant_linked 'See [ADR 1](./0001-first.md) and <a href="0002-second.md">.'
  run_adr
  assert_status 1
  assert_output_has '"./0001-first.md": write a link'
  assert_output_has '"0002-second.md": write a link'
}

# Guards the text of a link going unchecked: ADR 1 item 6 sets
# `[ADR N](…)`, so another text is a finding even for the right file.
@test "a link whose text is not ADR N is a finding" {
  plant_linked 'See [the first ADR](0001-first.md).'
  run_adr
  assert_status 1
  assert_output_has '0002-second.md:3: "0001-first.md": write a link to an ADR file as'
}

# Guards code spans being skipped, which would let a later ADR's file
# name through: a reference in backticks is read like any other.
@test "a reference in a code span is read" {
  # shellcheck disable=SC2016 # the backticks are literal Markdown, not substitutions
  plant_linked 'See `[ADR 3](0003-third.md)`.' 'See `docs/adr/0001-first.md`.'
  run_adr
  assert_status 1
  assert_output_has "0002-second.md:3: links to ADR 3, a later ADR"
  assert_output_has '0002-second.md:4: "docs/adr/0001-first.md": write a link'
}

# Guards the file test of the new rule being too loose: a file that is
# no ADR, a longer digit run or a name that merely ends alike is no
# reference, and a link with an anchor stays allowed.
@test "a file that is no ADR, and a link with an anchor, are not findings" {
  plant_linked 'See [the guide](../reference/0009-guide.md) and [spec](../../changes/2026-12-09-title/spec.md) and changes/2026-12-09-title/spec.md.' \
    'See 20260-x.md and a0009-x.md and [n](../0009-x.md) and [x](../madr/0003-third.md) and [ADR 1](0001-first.md#decision).' \
    'See 0001-first.mdx and 0001-first.md.bak and [x](0001-first.mdx) and 2026-12-09-adr.md.'
  run_adr
  assert_status 0
}
