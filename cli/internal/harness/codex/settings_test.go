package codex

import (
	"strings"
	"testing"

	"github.com/TrialAndTemper/cech/cli/internal/projectconfig"
)

func TestInsertIntoExistingTables(t *testing.T) {
	pin := projectconfig.Pin{Source: "https://example.com/acme.git", Ref: "v1.0.0"}
	for _, test := range []struct {
		name, input, kept string
	}{
		{
			"inline",
			"plugins = { \"other@core\"={enabled=true} } # keep\nmarketplaces = {}\n",
			" \"other@core\"={enabled=true} } # keep",
		},
		{
			"dotted",
			"plugins.'other@core'.enabled = true\nmarketplaces.core.source_type = 'local'\n",
			"plugins.'other@core'.enabled = true\nmarketplaces.core.source_type = 'local'\n",
		},
		{
			"explicit parent", "[plugins] # keep\n'other@core' = { enabled = true }",
			"[plugins] # keep\n'other@core' = { enabled = true }",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			out, conflicts, err := InitSettings([]byte(test.input), "acme", "acme-1-0-0", pin, []string{"acme-probe"})
			if err != nil || len(conflicts) != 0 || !strings.Contains(string(out), test.kept) {
				t.Fatalf("out = %q, conflicts = %v, error = %v", out, conflicts, err)
			}
			settings, err := readSettings(out)
			if err != nil {
				t.Fatal(err)
			}
			other, _ := settings[pluginsKey]["other@core"].(map[string]any)
			if other["enabled"] != true {
				t.Errorf("other plugin changed: %+v", other)
			}
		})
	}
}
