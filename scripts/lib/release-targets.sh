# shellcheck shell=sh
# The systems a CLI release builds for (ADR 29 item 3), as GOOS/GOARCH:
# scripts/build-release builds each, and scripts/check-go checks the
# licences and vulnerabilities of each.
# POSIX sh (ADR 5): it must run under dash, macOS sh and Git Bash.

# shellcheck disable=SC2034 # the scripts that source this file read it
RELEASE_TARGETS='linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64'
