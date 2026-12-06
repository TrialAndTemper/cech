package validate

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
)

// checkManifest checks the plugin manifest and returns what the plugin
// declares that makes its skill managed-only: dependencies, hooks or MCP
// servers, in the manifest or in their own files (ADR 22). The
// cech-managed-only check names them in its message.
func (c *checker) checkManifest(data marketplace.Data, p marketplace.Plugin) []string {
	var managedBy []string
	// The loader keeps the fields of a manifest it rejects for another
	// member, such as its name, so they are still checked here.
	if deps, present := p.ManifestFields["dependencies"]; present {
		if c.checkDependencies(data, p.ManifestPath(), deps) {
			managedBy = append(managedBy, "dependencies")
		}
	}
	for _, field := range []string{"hooks", "mcpServers"} {
		if _, present := p.ManifestFields[field]; present {
			managedBy = append(managedBy, field+" in "+marketplace.ManifestFile)
		}
	}
	for _, name := range []string{"hooks/hooks.json", ".mcp.json"} {
		file := path.Join(p.Dir(), name)
		switch _, err := fs.Lstat(c.fsys, file); {
		case err == nil:
			managedBy = append(managedBy, name)
		case !errors.Is(err, fs.ErrNotExist):
			c.readError(file, err)
		}
	}
	return managedBy
}

// checkDependencies validates a present field and reports whether it
// contains at least one entry.
func (c *checker) checkDependencies(data marketplace.Data, file string, src jsontext.Value) bool {
	var deps []jsontext.Value
	switch {
	case json.Unmarshal(src, &deps) != nil || deps == nil:
		c.fail(file, "dependencies must be an array")
	case len(deps) == 0:
		c.fail(file, "omit dependencies when there are none")
	}
	for i, entry := range deps {
		key := fmt.Sprintf("dependencies[%d]", i)
		var name string
		var fields map[string]jsontext.Value
		// A string entry names its marketplace after @, as in
		// acme-prose@acme, and an object in its marketplace member.
		var hasMarket bool
		if entry.Kind() == '{' {
			if err := json.Unmarshal(entry, &fields); err == nil {
				_ = json.Unmarshal(fields["name"], &name)
			}
			_, hasMarket = fields["marketplace"]
		} else if entry.Kind() == '"' {
			_ = json.Unmarshal(entry, &name)
			name, _, hasMarket = strings.Cut(name, "@")
		}
		if strings.TrimSpace(name) == "" {
			c.fail(file, "%s must name a plugin as a string or an object with a name", key)
			continue
		}
		if data.CECH == "" {
			continue
		}
		market, hasMarketField := fields["marketplace"]
		switch {
		case strings.HasPrefix(name, "cech-"):
			if fields == nil {
				c.fail(file, "%s: declare the CECH dependency %q as an object with a name", key, name)
			}
			if _, hasVersion := fields["version"]; hasVersion {
				c.fail(file, "%s: omit version on the CECH dependency %q", key, name)
			}
			// ADR 18 commits the generated field in the same manifest.
			if hasMarketField {
				var value string
				if json.Unmarshal(market, &value) != nil || value != data.CECHCatalogue() {
					c.fail(file, "%s: omit marketplace or regenerate it as %q with cech build", key, data.CECHCatalogue())
				}
			}
		case strings.HasPrefix(name, data.Namespace+"-") && hasMarket:
			c.fail(file, "%s: omit marketplace for the local dependency %q", key, name)
		}
	}
	return len(deps) > 0
}
