package app

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/TrialAndTemper/cech/cli/internal/validate"
)

const (
	validateData     = "data/marketplace.toml"
	validateCategory = "plugins/brand"
	validatePlugin   = validateCategory + "/acme-guide"
	validateManifest = validatePlugin + "/.claude-plugin/plugin.json"
	validateSkillDir = validatePlugin + "/skills/acme-guide/"
	validateSkill    = validateSkillDir + "SKILL.md"
)

const baseMarketplace = "namespace = \"cech\"\ndescription = \"Skills\"\n[owner]\nname = \"CECH maintainers\"\n"

func validateFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	copyTree(t, filepath.Join("testdata", "validate", "extension"), dir, nil)
	return dir
}

func TestValidatePasses(t *testing.T) {
	dir := validateFixture(t)
	// The shortest reference to the image is direct, even though the
	// guide links to it too. Percent escapes, titles, references and code
	// examples must not produce spurious link findings.
	// An image only a reference links to is an asset, not a deeper
	// reference.
	writeTo(validateSkillDir+"references/guide.md", "[Diagram](../assets/line%20art.png) ![Only](../assets/only.png)\n")(t, dir)
	writeTo(validateSkillDir+"assets/line art.png", "art")(t, dir)
	writeTo(validateSkillDir+"assets/only.png", "art")(t, dir)
	writeTo(validateSkillDir+"100%.md", "A percent sign that starts no escape stays literal.\n")(t, dir)
	// A skill.md outside a folder under skills/ is ordinary Markdown.
	writeTo(validateSkillDir+"references/skill.md", "Notes on writing skills.\n")(t, dir)
	replaceIn(validateSkill, "Check the material against the guide.", `Read [the guide][guide].
![A sample](<assets/line art.png> "Sample").
[External](https://example.com/guide), [same file](#instructions) and [percent](100%.md).
`+"`[example](intentionally-missing.md)`"+`

[guide]: references/guide.md#examples "Guide"
`)(t, dir)
	replaceIn(validateSkill, "metadata:", "allowed-tools: Read\ncompatibility: \"Requires Git\"\nlicense: MIT\nmetadata:")(t, dir)
	t.Chdir(dir)
	if code, out, errOut := runIn(t, "validate"); code != ExitOK || out != "" || errOut != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q; want a quiet pass", code, out, errOut)
	}

	// A source-only CECH dependency remains valid after cech build
	// commits its marketplace field in the same manifest.
	replaceIn(validateSkill, `"false"`, `'true'`)(t, dir)
	for _, dependency := range []string{
		`{"name":"cech-prose"}`,
		`{"name":"cech-prose","marketplace":"cech-0-1-0"}`,
	} {
		writeTo(validateManifest, `{"name":"acme-guide","dependencies":[`+dependency+`,{"name":"acme-local"}]}`)(t, dir)
		if code, out, errOut := runIn(t, "validate"); code != ExitOK || out != "" || errOut != "" {
			t.Errorf("%s: exit %d, stdout %q, stderr %q; want a quiet pass", dependency, code, out, errOut)
		}
	}
}

func TestValidateRules(t *testing.T) {
	manifest := func(fields string) func(*testing.T, string) {
		return writeTo(validateManifest, `{"name":"acme-guide",`+fields+`}`)
	}
	addField := func(field string) func(*testing.T, string) {
		return replaceIn(validateSkill, "metadata:", field+"\nmetadata:")
	}
	for _, tt := range []struct {
		name, path, message string
		change              func(*testing.T, string)
	}{
		{"CECH prefix", validatePlugin, `start with "cech-"`, writeTo(validateData, baseMarketplace)},
		{"extension prefix", validatePlugin, `start with "other-"`, replaceIn(validateData, `namespace = "acme"`, `namespace = "other"`)},
		{"undeclared category even when empty", "plugins/unknown", "not defined", func(t *testing.T, dir string) {
			if err := os.Mkdir(filepath.Join(dir, "plugins", "unknown"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"second skill", validatePlugin + "/skills/extra/SKILL.md", "the only skill", writeTo(validatePlugin+"/skills/extra/SKILL.md", "# Extra\n")},
		{"second skill outside the conventional directory", validatePlugin + "/extras/SKILL.md", "the only skill", writeTo(validatePlugin+"/extras/SKILL.md", "# Extra\n")},
		{"root manifest", validatePlugin + "/plugin.json", "remove the manifest at the plugin root", writeTo(validatePlugin+"/plugin.json", `{"name":"acme-guide"}`)},
		// A harness on a case-insensitive file system reads both.
		{"mis-cased root manifest", validatePlugin + "/Plugin.json", "remove the manifest at the plugin root", writeTo(validatePlugin+"/Plugin.json", `{"name":"acme-guide"}`)},
		{"mis-cased manifest", validatePlugin + "/.claude-plugin/Plugin.json", "in lower case", func(t *testing.T, dir string) {
			if err := os.Rename(filepath.Join(dir, validateManifest), filepath.Join(dir, validatePlugin, ".claude-plugin", "Plugin.json")); err != nil {
				t.Fatal(err)
			}
		}},
		{"empty dependencies", validateManifest, "omit dependencies", manifest(`"dependencies":[]`)},
		{"malformed dependencies", validateManifest, "dependencies must be an array", manifest(`"dependencies":null`)},
		{"nameless dependency", validateManifest, "must name a plugin", manifest(`"dependencies":[{}]`)},
		{"string CECH dependency", validateManifest, "as an object", manifest(`"dependencies":["cech-prose"]`)},
		{"version on CECH dependency", validateManifest, "omit version", manifest(`"dependencies":[{"name":"cech-prose","version":"^1"}]`)},
		{"explicit CECH marketplace differs from generated value", validateManifest, "regenerate it", manifest(`"dependencies":[{"name":"cech-prose","marketplace":"cech"}]`)},
		{"marketplace on own dependency", validateManifest, "omit marketplace", manifest(`"dependencies":[{"name":"acme-local","marketplace":"acme"}]`)},
		{"qualified string for own dependency", validateManifest, "omit marketplace", manifest(`"dependencies":["acme-local@acme"]`)},
		{"missing managed mark", validateSkill, "to quoted", replaceIn(validateSkill, "metadata:\n  cech-managed-only: \"false\"\n", "")},
		{"unquoted bool", validateSkill, "to quoted", replaceIn(validateSkill, `"false"`, "false")},
		{"plain tagged string", validateSkill, "to quoted", replaceIn(validateSkill, `"false"`, "!!str false")},
		{"unknown value", validateSkill, "to quoted", replaceIn(validateSkill, `"false"`, `"maybe"`)},
		{"dependencies require managed", validateSkill, "declares dependencies", manifest(`"dependencies":["acme-local"]`)},
		{"manifest hooks require managed", validateSkill, "declares hooks in", manifest(`"hooks":"./hooks/start.json"`)},
		{"hook file requires managed", validateSkill, "declares hooks/hooks.json", writeTo(validatePlugin+"/hooks/hooks.json", `{"hooks":{"SessionStart":[]}}`)},
		{"manifest MCP requires managed", validateSkill, "declares mcpServers in", manifest(`"mcpServers":{"guide":{"command":"node"}}`)},
		{"MCP file requires managed", validateSkill, "declares .mcp.json", writeTo(validatePlugin+"/.mcp.json", `{"mcpServers":{"guide":{"command":"node"}}}`)},
		{"unknown CECH metadata", validateSkill, "unknown reserved metadata key", replaceIn(validateSkill, "metadata:", "metadata:\n  cech-extra: \"x\"")},
		{"non-string frontmatter key", validateSkill, "frontmatter key", addField(`1: "one"`)},
		{"non-string metadata value", validateSkill, "metadata.version must be a string", replaceIn(validateSkill, "metadata:", "metadata:\n  version: 1")},
		{"non-string metadata key", validateSkill, "metadata key", replaceIn(validateSkill, "metadata:", "metadata:\n  1: \"one\"")},
		{"metadata must be a map", validateSkill, "metadata must be a mapping", replaceIn(validateSkill, "metadata:\n  cech-managed-only: \"false\"", "metadata: [false]")},
		{"duplicate managed mark", validateSkill, "duplicate key", replaceIn(validateSkill, "metadata:", "metadata:\n  cech-managed-only: \"true\"")},
		{"description blank", validateSkill, "description must be non-blank", replaceIn(validateSkill, "Apply the brand guide when editing public material.", `" "`)},
		{"description too long", validateSkill, "at most 1024 characters", replaceIn(validateSkill, "Apply the brand guide when editing public material.", strings.Repeat("ą", 1025))},
		{"empty compatibility", validateSkill, "compatibility must have", addField(`compatibility: ""`)},
		{"compatibility too long", validateSkill, "compatibility must have", addField("compatibility: " + strings.Repeat("ą", 501))},
		{"allowed-tools type", validateSkill, "allowed-tools is not a string", addField("allowed-tools: [Read]")},
		{"license type", validateSkill, "license is not a string", addField("license: [MIT]")},
		{"instructions missing", validateSkill, "add Markdown instructions", replaceIn(validateSkill, "# Brand guide\n\nCheck the material against the guide.", "")},
		{"unresolved link", validateSkill, "does not resolve", replaceIn(validateSkill, "Check the material against the guide.", "[Guide](guide.md)")},
		{"unresolved reference link in a companion file", validateSkillDir + "references/guide.md", "does not resolve", writeTo(validateSkillDir+"references/guide.md", "[Diagram][diagram]\n\n[diagram]: missing.png\n")},
		// The same finding where the file system ignores case.
		{"link case differs", validateSkill, "must match the case", func(t *testing.T, dir string) {
			writeTo(validateSkillDir+"references/guide.md", "Guide.\n")(t, dir)
			replaceIn(validateSkill, "Check the material against the guide.", "[Guide](References/guide.md)")(t, dir)
		}},
		{"companion link while SKILL.md is rejected", validateSkillDir + "companion.md", "does not resolve", func(t *testing.T, dir string) {
			writeTo(validateSkill, "---\nname: [\n---\nBody.\n")(t, dir)
			writeTo(validateSkillDir+"companion.md", "[Missing](missing.md)\n")(t, dir)
		}},
		{"backslash in a link", validateSkill, "stay within the skill folder", replaceIn(validateSkill, "Check the material against the guide.", `[Guide](references\\guide.md)`)},
		{"wrong-case skill file", validateSkillDir + "skill.md", "name the skill file SKILL.md", func(t *testing.T, dir string) {
			if err := os.Rename(filepath.Join(dir, validateSkill), filepath.Join(dir, validateSkillDir, "skill.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{"escape from portable skill", validateSkill, "stay within the skill folder", replaceIn(validateSkill, "Check the material against the guide.", "[Other](../%2e%2e/.claude-plugin/plugin.json)")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := validateFixture(t)
			tt.change(t, dir)
			res := validationJSON(t, dir, ExitFailure)
			if res.OK || !hasValidationFinding(res, validate.Error, tt.path, tt.message) {
				t.Errorf("want error for %s containing %q, got %+v", tt.path, tt.message, res)
			}
		})
	}
}

func TestValidateCECHRoleMetadata(t *testing.T) {
	const skill = "plugins/workflow/cech-release/skills/cech-release/SKILL.md"
	dir := t.TempDir()
	copyTree(t, filepath.Join("testdata", "validate", "cech"), dir, nil)
	if res := validationJSON(t, dir, ExitOK); !res.OK || len(res.Errors) != 0 || len(res.Findings) != 0 {
		t.Fatalf("want defined CECH roles to pass, got %+v", res)
	}

	replaceIn(skill, "cech-uses: issue-tracker", "cech-uses: acme-tracker")(t, dir)
	res := validationJSON(t, dir, ExitFailure)
	want := `metadata.cech-uses names role "acme-tracker", which is not defined`
	if res.OK || len(res.Errors) != 0 || len(res.Findings) != 1 || !hasValidationFinding(res, validate.Error, skill, want) {
		t.Errorf("want only an undefined role finding, got %+v", res)
	}
}

func TestValidateExtensionRoleMetadata(t *testing.T) {
	const vocabulary = `
[[roles]]
name = "acme-tracker"
means = "Formats references to Acme issues"
`
	for _, tt := range []struct {
		name, metadata, want string
	}{
		{"both keys", `cech-fills: acme-tracker
  cech-uses: " issue-tracker\tacmeother-tracker  "`, ""},
		{"fills only", "cech-fills: acme-tracker", ""},
		{"uses only", "cech-uses: acme-tracker", ""},
		{"undefined local role", "cech-fills: acme-tracker acme-missing", `metadata.cech-fills names role "acme-missing", which is not defined`},
		{"reserved prefix", "cech-uses: cech-tracker", `metadata.cech-uses: "cech-tracker" starts with cech-`},
		{"empty value", `cech-fills: ""`, "metadata.cech-fills must list at least one role"},
		{"whitespace only", `cech-uses: " \t "`, "metadata.cech-uses must list at least one role"},
		{"comma-separated names", "cech-uses: issue-tracker, release-notes", `metadata.cech-uses: "issue-tracker," is not a valid name`},
		{"YAML sequence", "cech-fills: [acme-tracker]", "metadata.cech-fills must be a string"},
		{"duplicate fill", "cech-fills: acme-tracker acme-tracker acme-tracker", `metadata.cech-fills lists role "acme-tracker" more than once`},
		{"duplicate use", "cech-uses: issue-tracker release-notes issue-tracker", `metadata.cech-uses lists role "issue-tracker" more than once`},
		{"fills and uses same role", "cech-uses: issue-tracker\n  cech-fills: issue-tracker release-notes", `role "issue-tracker" appears in both metadata.cech-fills and metadata.cech-uses`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := validateFixture(t)
			appendTo(validateData, vocabulary)(t, dir)
			replaceIn(validateSkill, "metadata:", "metadata:\n  "+tt.metadata)(t, dir)
			if tt.want == "" {
				if res := validationJSON(t, dir, ExitOK); !res.OK || len(res.Errors) != 0 || len(res.Findings) != 0 {
					t.Errorf("want valid role metadata to pass, got %+v", res)
				}
				return
			}
			res := validationJSON(t, dir, ExitFailure)
			if res.OK || len(res.Errors) != 0 || len(res.Findings) != 1 || !hasValidationFinding(res, validate.Error, validateSkill, tt.want) {
				t.Errorf("want only a skill finding containing %q, got %+v", tt.want, res)
			}
		})
	}
}

func TestValidateRoleMetadataWithoutDefinedRoles(t *testing.T) {
	dir := validateFixture(t)
	replaceIn(validateSkill, "metadata:", "metadata:\n  cech-uses: acme-tracker")(t, dir)

	res := validationJSON(t, dir, ExitFailure)
	want := `metadata.cech-uses names role "acme-tracker", which is not defined`
	if res.OK || len(res.Errors) != 0 || len(res.Findings) != 1 || !hasValidationFinding(res, validate.Error, validateSkill, want) {
		t.Errorf("want only an undefined role finding, got %+v", res)
	}
}

func TestValidateRoleMetadataWithoutMarketplaceData(t *testing.T) {
	dir := validateFixture(t)
	remove(validateData)(t, dir)
	replaceIn(validateSkill, "metadata:", "metadata:\n  cech-uses: acme-tracker bad_name")(t, dir)

	res := validationJSON(t, dir, ExitFailure)
	want := `metadata.cech-uses: "bad_name" is not a valid name`
	if res.OK || len(res.Findings) != 1 || !hasValidationFinding(res, validate.Error, validateSkill, want) {
		t.Errorf("want only the invalid name skill finding, got %+v", res)
	}
	if len(res.Errors) != 1 || !strings.HasPrefix(res.Errors[0], validateData+":") {
		t.Errorf("want a marketplace data source error, got %v", res.Errors)
	}
}

// TestValidateLoaderErrors checks what the loader rejects: a SKILL.md
// that breaks a rule is a finding, a plugin folder name a source error.
func TestValidateLoaderErrors(t *testing.T) {
	for _, tt := range []struct {
		name, message string
		finding       bool
		change        func(*testing.T, string)
	}{
		{"missing skill file", "not found", true, remove(validateSkill)},
		{"wrong skill name", "not the plugin's name", true, replaceIn(validateSkill, "name: acme-guide", "name: acme-other")},
		{"malformed frontmatter", "no frontmatter", true, writeTo(validateSkill, "Missing frontmatter.\n")},
		{"missing description", "description is missing", true, replaceIn(validateSkill, "description: Apply the brand guide when editing public material.\n", "")},
		{"non-string description", "description is not a string", true, replaceIn(validateSkill, "description: Apply the brand guide when editing public material.", "description: 123")},
		{"invalid name form", "is not a valid plugin name", false, writeTo(validateCategory+"/acme--guide/README.md", "Extra plugin.\n")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := validateFixture(t)
			tt.change(t, dir)
			// A rejected source must not mask a finding on the same plugin.
			writeTo(validatePlugin+"/plugin.json", "{}\n")(t, dir)
			res := validationJSON(t, dir, ExitFailure)
			reported := hasValidationFinding(res, validate.Error, validateSkill, tt.message) && len(res.Errors) == 0
			if !tt.finding {
				reported = slices.ContainsFunc(res.Errors, func(err string) bool { return strings.Contains(err, tt.message) })
			}
			if res.OK || !reported || !hasValidationFinding(res, validate.Error, validatePlugin+"/plugin.json", "remove the manifest at the plugin root") {
				t.Errorf("want %q as a finding %t and a root manifest error, got %+v", tt.message, tt.finding, res)
			}
		})
	}
}

// TestValidateRejectedPlugins checks plugins whose folder or manifest
// the loader rejects, so one source error does not hide other findings.
func TestValidateRejectedPlugins(t *testing.T) {
	for _, tt := range []struct {
		name, path, message string
		change              func(*testing.T, string)
	}{
		{
			"invalid plugin name", "plugins/brand/acme--other/plugin.json", "remove the manifest at the plugin root",
			writeTo("plugins/brand/acme--other/plugin.json", "{}\n"),
		},
		{"duplicate plugin name", "plugins/other/acme-guide/plugin.json", "remove the manifest at the plugin root", func(t *testing.T, dir string) {
			replaceIn(validateData, `holds = "Brand assets and guidance"`, "holds = \"Brand assets and guidance\"\n\n[[categories]]\nname = \"other\"\nholds = \"Other guidance\"")(t, dir)
			writeTo("plugins/other/acme-guide/plugin.json", "{}\n")(t, dir)
		}},
		{
			"manifest name differs", validateManifest, "omit dependencies",
			writeTo(validateManifest, `{"name":"acme-other","dependencies":[]}`),
		},
		{
			"manifest name not a string", validateManifest, "omit dependencies",
			writeTo(validateManifest, `{"name":42,"dependencies":[]}`),
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := validateFixture(t)
			tt.change(t, dir)
			res := validationJSON(t, dir, ExitFailure)
			if len(res.Errors) == 0 || !hasValidationFinding(res, validate.Error, tt.path, tt.message) {
				t.Errorf("want a source error and an error for %s containing %q, got %+v", tt.path, tt.message, res)
			}
		})
	}
}

// TestValidateOrder checks that findings come in path order, then by
// message, though the checks run plugin by plugin and SKILL.md first.
func TestValidateOrder(t *testing.T) {
	dir := validateFixture(t)
	const zeta = validateCategory + "/acme-zeta"
	writeTo(zeta+"/.claude-plugin/plugin.json", `{"name":"acme-zeta"}`)(t, dir)
	writeTo(zeta+"/skills/acme-zeta/notes.md", "Notes.\n")(t, dir)
	writeTo(validatePlugin+"/plugin.json", "{}\n")(t, dir)
	// The metadata check reports before the link check.
	replaceIn(validateSkill, "metadata:", "metadata:\n  cech-extra: \"x\"")(t, dir)
	replaceIn(validateSkill, "Check the material against the guide.", "[Guide](guide.md)")(t, dir)
	want := []string{validatePlugin + "/plugin.json", validateSkill, validateSkill, zeta + "/skills/acme-zeta/SKILL.md"}
	res := validationJSON(t, dir, ExitFailure)
	var paths []string
	for _, f := range res.Findings {
		paths = append(paths, f.Path)
	}
	if !slices.Equal(paths, want) || !strings.HasPrefix(res.Findings[1].Message, "link") {
		t.Errorf("--json findings %+v, want paths %q and the link finding first on SKILL.md", res.Findings, want)
	}
	code, out, _ := runIn(t, "validate", "-C", dir)
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	paths = nil
	for _, line := range lines {
		path, _, _ := strings.Cut(line, ": ")
		paths = append(paths, path)
	}
	if code != ExitFailure || !slices.Equal(paths, want) || !strings.Contains(lines[1], ": link ") {
		t.Errorf("exit %d, stdout:\n%s\nwant exit %d and the --json order", code, out, ExitFailure)
	}
}

func TestValidateUnreadable(t *testing.T) {
	skipWithoutModes(t)
	for _, tt := range []struct {
		name, path string
		change     func(*testing.T, string)
	}{
		{"companion file", validateSkillDir + "references/guide.md", func(t *testing.T, dir string) {
			writeTo(validateSkillDir+"references/guide.md", "Guide.\n")(t, dir)
			chmod(validateSkillDir+"references/guide.md", 0)(t, dir)
		}},
		// Both the layout check and the link check walk the skill folder.
		{"folder in the skill", validateSkillDir + "secret", func(t *testing.T, dir string) {
			writeTo(validateSkillDir+"secret/note.md", "Note.\n")(t, dir)
			chmodDir(validateSkillDir+"secret")(t, dir)
		}},
		// A link into the folder reports the folder once, not the file
		// that links to it.
		{"folder a link reaches", validateSkillDir + "secret", func(t *testing.T, dir string) {
			writeTo(validateSkillDir+"secret/note.md", "Note.\n")(t, dir)
			replaceIn(validateSkill, "Check the material against the guide.", "[Note](secret/note.md)")(t, dir)
			chmodDir(validateSkillDir+"secret")(t, dir)
		}},
		// The loader reads agents/ and the layout check walks it.
		{"agents folder", validatePlugin + "/agents", func(t *testing.T, dir string) {
			writeTo(validatePlugin+"/agents/reviewer.md", "Reviewer.\n")(t, dir)
			chmodDir(validatePlugin+"/agents")(t, dir)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := validateFixture(t)
			tt.change(t, dir)
			res := validationJSON(t, dir, ExitUnreachable)
			if res.OK || len(res.Errors) != 1 || !strings.HasPrefix(res.Errors[0], tt.path+": ") {
				t.Errorf("want one source error for %s, got %+v", tt.path, res)
			}
		})
	}
}

// TestValidateLinkMessage checks that a link finding leaves out the
// system's error, whose text differs by OS.
func TestValidateLinkMessage(t *testing.T) {
	dir := validateFixture(t)
	replaceIn(validateSkill, "Check the material against the guide.", "[Guide](guide.md)")(t, dir)
	res := validationJSON(t, dir, ExitFailure)
	want := validate.Finding{Path: validateSkill, Severity: validate.Error, Message: `link "guide.md" does not resolve inside the skill folder`}
	if !slices.Equal(res.Findings, []validate.Finding{want}) {
		t.Errorf("findings %+v, want %+v", res.Findings, want)
	}
}

// TestValidateLineLimit checks the boundary of the recommendation to keep
// SKILL.md under 500 lines, frontmatter included.
func TestValidateLineLimit(t *testing.T) {
	head := "---\nname: acme-guide\ndescription: Apply the brand guide.\nmetadata:\n  cech-managed-only: \"false\"\n---\n"
	for _, lines := range []int{499, 500} {
		dir := validateFixture(t)
		writeTo(validateSkill, head+strings.Repeat("Check an item.\n", lines-6))(t, dir)
		res := validationJSON(t, dir, ExitOK)
		if warned := hasValidationFinding(res, validate.Warning, validateSkill, "under 500 lines"); warned != (lines >= 500) {
			t.Errorf("%d lines: warned %t, findings %+v", lines, warned, res.Findings)
		}
	}
}

func TestValidateWarnings(t *testing.T) {
	dir := validateFixture(t)
	replaceIn(validateSkill, "metadata:", "disable-model-invocation: true\nmetadata:")(t, dir)
	code, out, errOut := runIn(t, "validate", "--json", "-C", dir)
	if code != ExitOK || errOut != "" {
		t.Fatalf("exit %d, stderr %q; warnings must pass", code, errOut)
	}
	checkGolden(t, "validate-warnings-json.golden", []byte(out))

	replaceIn(validateSkill, "Check the material against the guide.", strings.Repeat("Check an item.\n", 500)+
		"\n[Guide](references/guide.md), [local](/guide.md), [drive](C:/guide.md) and [file](file:///guide.md).\n\n"+
		// An unused definition is no reference, so the chain stays deep.
		"[unused]: references/more.md\n")(t, dir)
	writeTo(validateSkillDir+"references/guide.md", "[More](more.md) and [back](../SKILL.md).\n")(t, dir)
	writeTo(validateSkillDir+"references/more.md", "More documentation.\n")(t, dir)
	res := validationJSON(t, dir, ExitOK)
	if !res.OK || !hasValidationFinding(res, validate.Warning, validateSkill, "under 500 lines") ||
		!hasValidationFinding(res, validate.Warning, validateSkill, `use a relative path for the file link "/guide.md"`) ||
		!hasValidationFinding(res, validate.Warning, validateSkill, `use a relative path for the file link "C:/guide.md"`) ||
		!hasValidationFinding(res, validate.Warning, validateSkill, `use a relative path for the file link "file:///guide.md"`) ||
		!hasValidationFinding(res, validate.Warning, validateSkillDir+"references/guide.md", "more than one reference away") {
		t.Errorf("missing warnings for size, absolute file paths or link depth: %+v", res)
	}
	code, out, errOut = runIn(t, "validate", "-C", dir)
	if code != ExitOK || errOut != "" || !strings.Contains(out, validateSkill+": warning: ") {
		t.Errorf("exit %d, stdout %q, stderr %q; want a plain warning on stdout", code, out, errOut)
	}
}

func TestValidateLinkThroughSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating a symlink can require extra privileges on Windows")
	}
	dir := validateFixture(t)
	writeTo(validatePlugin+"/outside.txt", "Outside the standalone skill.\n")(t, dir)
	if err := os.Symlink("../../outside.txt", filepath.Join(dir, validateSkillDir, "alias.txt")); err != nil {
		t.Fatal(err)
	}
	replaceIn(validateSkill, "Check the material against the guide.", "[Guide](alias.txt)")(t, dir)
	res := validationJSON(t, dir, ExitFailure)
	if !hasValidationFinding(res, validate.Error, validateSkill, "does not resolve inside the skill folder") {
		t.Errorf("want an error for a link through a symlink outside the skill, got %+v", res)
	}

	// A Markdown symlink that is broken, leaves the folder or names a
	// folder is a finding with a message free of the system's error, not
	// a source error. SKILL.md is no exception, though the loader reads it
	// from the marketplace root.
	for _, tt := range []struct{ file, target string }{
		{"notes.md", "missing.md"},
		{"notes.md", "../../outside.txt"},
		{"notes.md", "references"},
		{"SKILL.md", "../../instructions.md"},
	} {
		dir := validateFixture(t)
		writeTo(validatePlugin+"/outside.txt", "Outside the standalone skill.\n")(t, dir)
		writeTo(validateSkillDir+"references/guide.md", "Guide.\n")(t, dir)
		link := filepath.Join(dir, validateSkillDir, tt.file)
		if tt.file == "SKILL.md" {
			if err := os.Rename(link, filepath.Join(dir, validatePlugin, "instructions.md")); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Symlink(tt.target, link); err != nil {
			t.Fatal(err)
		}
		res := validationJSON(t, dir, ExitFailure)
		want := validate.Finding{Path: validateSkillDir + tt.file, Severity: validate.Error, Message: "must be a file, or a symlink to a file, inside the skill folder"}
		if len(res.Errors) != 0 || !slices.Equal(res.Findings, []validate.Finding{want}) {
			t.Errorf("%s linked to %s: got %+v, want only %+v", tt.file, tt.target, res, want)
		}
	}
}

func TestValidateRoot(t *testing.T) {
	dir := t.TempDir()
	if res := validationJSON(t, filepath.Join(dir, "absent"), ExitUnreachable); res.OK || len(res.Errors) != 1 {
		t.Errorf("want an unreachable root error, got %+v", res)
	}
	if res := validationJSON(t, dir, ExitFailure); res.OK || len(res.Errors) != 1 || !strings.Contains(res.Errors[0], validateData) {
		t.Errorf("want a missing marketplace error, got %+v", res)
	}
	writeTo(validateData, baseMarketplace)(t, dir)
	if res := validationJSON(t, dir, ExitOK); !res.OK || len(res.Errors) != 0 || len(res.Findings) != 0 {
		t.Errorf("want an empty marketplace to pass, got %+v", res)
	}
}

func validationJSON(t *testing.T, dir string, wantCode int) validateResult {
	t.Helper()
	code, out, errOut := runIn(t, "validate", "--json", "-C", dir)
	if code != wantCode || errOut != "" {
		t.Fatalf("exit %d, stdout %q, stderr %q; want exit %d and empty stderr", code, out, errOut, wantCode)
	}
	var res validateResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	return res
}

func hasValidationFinding(res validateResult, severity validate.Severity, path, message string) bool {
	return slices.ContainsFunc(res.Findings, func(f validate.Finding) bool {
		return f.Severity == severity && f.Path == path && strings.Contains(f.Message, message)
	})
}
