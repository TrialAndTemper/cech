package codex

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
	"github.com/TrialAndTemper/cech/cli/internal/projectconfig"
	"github.com/TrialAndTemper/cech/cli/internal/tomledit"
)

// SettingsPath is the path to configuration in a Codex project.
const SettingsPath = ".codex/config.toml"

const (
	marketplacesKey = "marketplaces"
	pluginsKey      = "plugins"
)

// InitSettings adds a Git marketplace and disabled plugins to src. It
// returns existing keys for the namespace instead when there is a conflict.
func InitSettings(src []byte, namespace, catalogue string, pin projectconfig.Pin, plugins []string) ([]byte, []string, error) {
	settings, err := readSettings(src)
	if err != nil {
		return nil, nil, err
	}
	var conflicts []string
	for key := range settings[marketplacesKey] {
		if marketplace.OwnsCatalogueName(namespace, key) {
			conflicts = append(conflicts, fmt.Sprintf("%s.%q", marketplacesKey, key))
		}
	}
	for key := range settings[pluginsKey] {
		_, name, ok := strings.Cut(key, "@")
		if ok && marketplace.OwnsCatalogueName(namespace, name) {
			conflicts = append(conflicts, fmt.Sprintf("%s.%q", pluginsKey, key))
		}
	}
	if len(conflicts) > 0 {
		slices.Sort(conflicts)
		return nil, conflicts, nil
	}
	// codex-project-marketplace-tag in the harness data file.
	entry := map[string]string{
		"source_type": `"git"`,
		"source":      strconv.Quote(pin.Source),
		"ref":         strconv.Quote(pin.Ref),
	}
	out, err := tomledit.InsertTables(src, marketplacesKey, map[string]map[string]string{catalogue: entry})
	if err != nil {
		return nil, nil, err
	}
	disabled := make(map[string]map[string]string, 2*len(plugins))
	// codex-project-plugin-disable in the harness data file.
	for _, plugin := range plugins {
		disabled[plugin+"@"+catalogue] = map[string]string{"enabled": "false"}
		disabled[plugin+"@"+namespace] = map[string]string{"enabled": "false"}
	}
	out, err = tomledit.InsertTables(out, pluginsKey, disabled)
	if err != nil {
		return nil, nil, err
	}
	return out, nil, checkSettings(out, catalogue, pin, disabled)
}

func readSettings(src []byte) (map[string]map[string]any, error) {
	var raw map[string]any
	if _, err := toml.Decode(string(src), &raw); err != nil {
		return nil, err
	}
	settings := make(map[string]map[string]any)
	for _, key := range []string{marketplacesKey, pluginsKey} {
		if value, ok := raw[key]; ok {
			settings[key], ok = value.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s must be a table", key)
			}
		}
	}
	return settings, nil
}

func checkSettings(src []byte, catalogue string, pin projectconfig.Pin, disabled map[string]map[string]string) error {
	settings, err := readSettings(src)
	if err != nil {
		return err
	}
	entry, _ := settings[marketplacesKey][catalogue].(map[string]any)
	if entry["source_type"] != "git" || entry["source"] != pin.Source || entry["ref"] != pin.Ref {
		return fmt.Errorf("%s.%q did not read back", marketplacesKey, catalogue)
	}
	for key := range disabled {
		plugin, _ := settings[pluginsKey][key].(map[string]any)
		if plugin["enabled"] != false {
			return fmt.Errorf("%s.%q.enabled did not read back", pluginsKey, key)
		}
	}
	return nil
}
