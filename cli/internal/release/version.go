package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// tagPrefix starts every CLI release tag (ADR 14 item 2).
const tagPrefix = "cli/v"

// finalForm is X.Y.Z in decimal with no leading zeros, and rcForm the
// -rc.N that makes it a pre-release, N from 1 (ADR 14 items 2 and 5).
const (
	finalForm = `(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)`
	rcForm    = `-rc\.([1-9][0-9]*)`
)

// versionPattern is a version: X.Y.Z or X.Y.Z-rc.N.
var versionPattern = regexp.MustCompile(`^` + finalForm + `(?:` + rcForm + `)?$`)

// version is a CLI release version. rc is 0 for a final release.
type version struct {
	major, minor, patch, rc int
}

// parseVersion reads s, such as "1.2.0" or "1.2.0-rc.1", without a
// leading "v".
func parseVersion(s string) (version, error) {
	m := versionPattern.FindStringSubmatch(s)
	if m == nil {
		return version{}, fmt.Errorf("version %q is not X.Y.Z or X.Y.Z-rc.N in decimal with no leading zeros", s)
	}
	var parts [4]int
	for i, p := range m[1:] {
		if p == "" {
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			return version{}, fmt.Errorf("version %q: %w", s, err)
		}
		parts[i] = n
	}
	return version{major: parts[0], minor: parts[1], patch: parts[2], rc: parts[3]}, nil
}

// parseTag reads a CLI release tag such as "cli/v1.2.0"; ok is false
// for any other name.
func parseTag(name string) (v version, ok bool) {
	rest, found := strings.CutPrefix(name, tagPrefix)
	if !found {
		return version{}, false
	}
	v, err := parseVersion(rest)
	return v, err == nil
}

// String returns v without a leading "v".
func (v version) String() string {
	s := fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch)
	if v.rc > 0 {
		s += fmt.Sprintf("-rc.%d", v.rc)
	}
	return s
}

// tag returns v's release tag.
func (v version) tag() string { return tagPrefix + v.String() }

// final reports whether v is a final release rather than a pre-release.
func (v version) final() bool { return v.rc == 0 }

// less reports whether v comes before w in SemVer order, where a
// pre-release comes before the final release of the same X.Y.Z.
func (v version) less(w version) bool {
	if v.major != w.major {
		return v.major < w.major
	}
	if v.minor != w.minor {
		return v.minor < w.minor
	}
	if v.patch != w.patch {
		return v.patch < w.patch
	}
	switch {
	case v.rc == w.rc:
		return false
	case v.rc == 0:
		return false
	case w.rc == 0:
		return true
	default:
		return v.rc < w.rc
	}
}
