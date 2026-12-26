#!/usr/bin/env bats
# shellcheck shell=bats
# shellcheck disable=SC2154 # bats sets BATS_*, status and output; helpers.bash sets SRC
# Tests of scripts/build-release, which builds the files of a CLI
# release. As CONTRIBUTING.md asks of the scripts' tests, each case
# guards a way a release could ship wrong files that review would
# likely miss, and says which. setup_file builds a release once, with
# the real go and go-licenses, and the cases that only read its files
# share it.
#
# Requires: bats (version in mise.toml), unzip, and the tools that
# build-release requires.

load helpers

setup_file() {
  setup_suite_env
  # build-release ignores saved go settings (GOENV=off), so the download
  # must too, or a moved module cache leaves the offline build without
  # the modules.
  GOENV=off download_go_modules
  export TEMPLATE="${BATS_FILE_TMPDIR}/template"
  local f
  mkdir -p "${TEMPLATE}/scripts"
  cp -- "${SRC}/scripts/build-release" "${TEMPLATE}/scripts/"
  cp -R -- "${SRC}/scripts/lib" "${TEMPLATE}/scripts/"
  cp -- "${SRC}/LICENSE" "${SRC}/NOTICE" "${TEMPLATE}/"
  git -C "${SRC}" ls-files -- cli .github/go-notices > "${BATS_FILE_TMPDIR}/tracked"
  while IFS= read -r f; do
    if [[ -f ${SRC}/${f} ]]; then
      mkdir -p -- "$(dirname -- "${TEMPLATE}/${f}")"
      cp -p -- "${SRC}/${f}" "${TEMPLATE}/${f}"
    fi
  done < "${BATS_FILE_TMPDIR}/tracked"
  export DIST="${BATS_FILE_TMPDIR}/dist"
  GOPROXY=off "${TEMPLATE}/scripts/build-release" 0.2.0-rc.1 "${DIST}" || {
    printf 'build-release failed in setup_file\n' >&2
    return 1
  }
}

setup() {
  use_template
  # Keep go off the network: a case that needs a module fails at once.
  export GOPROXY=off
}

# sha256 <file...>: checksums as the release's SHA256SUMS lists them.
sha256() {
  if command -v sha256sum > /dev/null 2>&1; then
    sha256sum -- "$@"
  else
    shasum -a 256 -- "$@"
  fi
}

# Guards a target the loop skips, and a SHA256SUMS that lists itself or
# misses an archive, which users' checksum check would then reject.
@test "build-release builds every release target and lists each in SHA256SUMS" {
  local want target sums
  want=''
  # shellcheck source=../scripts/lib/release-targets.sh
  . "${SRC}/scripts/lib/release-targets.sh"
  for target in ${RELEASE_TARGETS}; do
    case "${target}" in
      windows/*) want="${want}cech_0.2.0-rc.1_${target%/*}_${target#*/}.zip"$'\n' ;;
      *) want="${want}cech_0.2.0-rc.1_${target%/*}_${target#*/}.tar.gz"$'\n' ;;
    esac
  done
  want=$(printf '%sSHA256SUMS' "${want}" | LC_ALL=C sort)
  LC_ALL=C run ls -- "${DIST}"
  assert_status 0
  assert_output_is "${want}"
  cd -- "${DIST}"
  sums=$(cat SHA256SUMS)
  run sha256 cech_*
  assert_status 0
  assert_output_is "${sums}"
}

# Guards an archive with entries of the builder's own, such as BSD tar's
# ._ files, modes or owners that leak the builder's umask or user, Go's
# licence and notices left out, or a binary built with cgo or without
# -trimpath.
@test "an archive holds cech, its licences and Go's, with fixed modes and owner 0" {
  local listing
  listing=$(tar --numeric-owner -tvzf "${DIST}/cech_0.2.0-rc.1_linux_amd64.tar.gz")
  run awk '{ sub(/\/.*/, "", $NF); if (!seen[$NF]++) print $NF }' <<< "${listing}"
  assert_output_is "$(printf 'LICENSE\nNOTICE\ncech\nlicences')"
  run awk '{ print $NF }' <<< "${listing}"
  assert_output_has "licences/go/LICENSE"
  assert_output_has "licences/go/PATENTS"
  assert_output_has "licences/go/NOTICE"
  assert_output_has "licences/github.com/spf13/cobra/LICENSE"
  # GNU tar lists the owner as 0/0, BSD tar as two columns.
  run awk '$2 != "0/0" && !($3 == "0" && $4 == "0") { print }' <<< "${listing}"
  assert_output_is ""
  run awk '$NF == "cech" && $1 != "-rwxr-xr-x" { print }
    $NF ~ /\/$/ && $1 != "drwxr-xr-x" { print }
    $NF != "cech" && $NF !~ /\/$/ && $1 != "-rw-r--r--" { print }' <<< "${listing}"
  assert_output_is ""
  tar -xzf "${DIST}/cech_0.2.0-rc.1_linux_amd64.tar.gz" -C "${BATS_TEST_TMPDIR}" cech
  run go version -m "${BATS_TEST_TMPDIR}/cech"
  assert_status 0
  assert_output_has "CGO_ENABLED=0"
  assert_output_has "-trimpath=true"
}

# Guards licences collected for the host's target only: mousetrap is
# built in only on Windows, so a host-only run leaves its licence out.
@test "a Windows archive holds the licence of a module built only for Windows" {
  run unzip -l "${DIST}/cech_0.2.0-rc.1_windows_arm64.zip"
  assert_status 0
  assert_output_has "cech.exe"
  assert_output_has "licences/go/NOTICE"
  assert_output_has "licences/github.com/inconshreveable/mousetrap/LICENSE"
}

# Guards a version stamp that names no variable, which the linker
# ignores, so every binary would print the wrong version.
@test "build-release fails when the built cech does not print the version" {
  local goos goarch host
  goos=$(GOTOOLCHAIN=local go env GOHOSTOS)
  goarch=$(GOTOOLCHAIN=local go env GOHOSTARCH)
  host="${goos}/${goarch}"
  # shellcheck source=../scripts/lib/release-targets.sh
  . "${SRC}/scripts/lib/release-targets.sh"
  case " ${RELEASE_TARGETS} " in
    *" ${host} "*) ;;
    *) skip "the host, ${host}, is not a release target, so no built cech can run here" ;;
  esac
  printf "RELEASE_TARGETS='%s'\n" "${host}" > "${REPO}/scripts/lib/release-targets.sh"
  sed 's/version\.stamped=/version.nosuch=/' "${SRC}/scripts/build-release" > "${REPO}/scripts/build-release"
  run "${REPO}/scripts/build-release" 0.2.0 "${BATS_TEST_TMPDIR}/dist"
  assert_status 2
  assert_output_has "does not print cech 0.2.0"
}

# Guards archives of an earlier run left in the folder, which SHA256SUMS
# would then list as part of this release.
@test "build-release refuses a folder that exists" {
  mkdir -p "${BATS_TEST_TMPDIR}/dist"
  : > "${BATS_TEST_TMPDIR}/dist/cech_0.1.0_linux_amd64.tar.gz"
  run "${REPO}/scripts/build-release" 0.2.0 "${BATS_TEST_TMPDIR}/dist"
  assert_status 2
  assert_output_has "exists"
  refute_output_has "build-release: linux/amd64"
}
