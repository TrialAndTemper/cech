// Package claudecode handles Claude Code project settings.
package claudecode

import (
	"encoding/json/v2"
	"fmt"
	"slices"
	"strings"

	"github.com/TrialAndTemper/cech/cli/internal/jsonedit"
	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
	"github.com/TrialAndTemper/cech/cli/internal/projectconfig"
)

// SettingsPath is the path to settings in a Claude Code project.
const SettingsPath = ".claude/settings.json"

const (
	marketplacesKey = "extraKnownMarketplaces"
	pluginsKey      = "enabledPlugins"
)

type gitSource struct {
	Type string `json:"source"`
	URL  string `json:"url"`
	Ref  string `json:"ref"`
}

type declaration struct {
	Source gitSource `json:"source"`
}

// InitSettings adds a Git marketplace and disabled plugins to src. It
// returns existing keys for the namespace instead when there is a conflict.
func InitSettings(src []byte, namespace, catalogue string, pin projectconfig.Pin, plugins []string) ([]byte, []string, error) {
	if src == nil {
		src = []byte("{\n}\n")
	}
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
	// claude-code-project-marketplace-tag in the harness data file.
	entry := declaration{Source: gitSource{Type: "git", URL: pin.Source, Ref: pin.Ref}}
	out, err := jsonedit.InsertMembers(src, marketplacesKey, map[string]any{catalogue: entry})
	if err != nil {
		return nil, nil, err
	}
	disabled := make(map[string]any, 2*len(plugins))
	// claude-code-project-plugin-disable in the harness data file.
	for _, plugin := range plugins {
		disabled[plugin+"@"+catalogue] = false
		disabled[plugin+"@"+namespace] = false
	}
	out, err = jsonedit.InsertMembers(out, pluginsKey, disabled)
	if err != nil {
		return nil, nil, err
	}
	return out, nil, checkSettings(out, catalogue, entry, disabled)
}

func readSettings(src []byte) (map[string]map[string]any, error) {
	var raw any
	if err := json.Unmarshal(src, &raw); err != nil {
		return nil, err
	}
	object, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("not a JSON object")
	}
	settings := make(map[string]map[string]any)
	for _, key := range []string{marketplacesKey, pluginsKey} {
		if value, ok := object[key]; ok {
			settings[key], ok = value.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("%s must be an object", key)
			}
		}
	}
	return settings, nil
}

func checkSettings(src []byte, catalogue string, entry declaration, disabled map[string]any) error {
	settings, err := readSettings(src)
	if err != nil {
		return err
	}
	raw, _ := settings[marketplacesKey][catalogue].(map[string]any)
	source, _ := raw["source"].(map[string]any)
	if source["source"] != entry.Source.Type || source["url"] != entry.Source.URL || source["ref"] != entry.Source.Ref {
		return fmt.Errorf("%s.%q did not read back", marketplacesKey, catalogue)
	}
	for key := range disabled {
		if settings[pluginsKey][key] != false {
			return fmt.Errorf("%s.%q did not read back", pluginsKey, key)
		}
	}
	return nil
}
