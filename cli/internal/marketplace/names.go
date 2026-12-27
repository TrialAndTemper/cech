package marketplace

import (
	"fmt"
	"regexp"
	"strings"
)

// IsNamespace reports whether name can be the unversioned name of a catalogue.
func IsNamespace(name string) bool {
	return isName(name) && !versionEnd.MatchString(name) &&
		(name == "cech" || !strings.HasPrefix(name, "cech-"))
}

// IsPluginName reports whether name is a plugin name in namespace.
func IsPluginName(namespace, name string) bool {
	return isName(name) && strings.HasPrefix(name, namespace+"-")
}

// CheckRoleName checks the role name rules shared by definitions and references.
func CheckRoleName(name string) error {
	switch {
	case !isName(name):
		return fmt.Errorf("%q is not a valid name: %s", name, nameRule)
	case strings.HasPrefix(name, "cech-"):
		return fmt.Errorf("%q starts with cech-, which no role name does", name)
	}
	return nil
}

var catalogueVersion = regexp.MustCompile(`^(0|[1-9][0-9]*)-(0|[1-9][0-9]*)-(0|[1-9][0-9]*)(-rc-[1-9][0-9]*)?$`)

// OwnsCatalogueName reports whether name is namespace or one of its release names.
func OwnsCatalogueName(namespace, name string) bool {
	version, ok := strings.CutPrefix(name, namespace+"-")
	return name == namespace || (ok && catalogueVersion.MatchString(version))
}
