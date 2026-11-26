package validate

import (
	"slices"
	"strings"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/TrialAndTemper/cech/cli/internal/frontmatter"
	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
)

func (c *checker) checkSkill(p marketplace.Plugin, managedBy []string) {
	file, fm := p.SkillPath(), p.Skill
	for _, key := range fm.Keys {
		switch {
		case !frontmatter.IsString(fm.KeyNodes[key]):
			c.fail(file, "frontmatter key %q must be a string", key)
		case !slices.Contains(marketplace.SkillFields, key):
			c.warn(file, "frontmatter field %q is outside the Agent Skills specification at revision %s", key, marketplace.SkillFieldsRevision[:12])
		}
	}
	// The loader already checks the name against the directory and
	// requires a non-empty string description.
	if description, _ := fm.Str("description"); description != "" {
		if strings.TrimSpace(description) == "" || utf8.RuneCountInString(description) > 1024 {
			c.fail(file, "description must be non-blank and have at most 1024 characters")
		}
	}
	for _, key := range []string{"license", "compatibility", "allowed-tools"} {
		if _, present := fm.Fields[key]; !present {
			continue
		}
		value, err := fm.Str(key)
		if err != nil {
			c.fail(file, "%s", err)
		} else if key == "compatibility" && (strings.TrimSpace(value) == "" || utf8.RuneCountInString(value) > 500) {
			c.fail(file, "compatibility must have 1–500 characters when provided")
		}
	}
	c.checkMetadata(file, fm.Fields["metadata"], managedBy)
	if strings.TrimSpace(fm.Body) == "" {
		c.fail(file, "add Markdown instructions after the frontmatter")
	}
	lines := fm.BodyLine - 1 + strings.Count(fm.Body, "\n")
	if fm.Body != "" && !strings.HasSuffix(fm.Body, "\n") {
		lines++
	}
	if lines >= 500 {
		c.warn(file, "keep SKILL.md under 500 lines")
	}
	c.checkLinks(file, fm.Body, true)
}

const managedKey = "cech-managed-only"

func (c *checker) checkMetadata(file string, n *yaml.Node, managedBy []string) {
	if n != nil && n.Kind != yaml.MappingNode {
		c.fail(file, "metadata must be a mapping of strings to strings")
		return
	}
	var flag *yaml.Node
	if n != nil {
		fields, keys, err := frontmatter.Mapping(n)
		if err != nil {
			c.fail(file, "metadata: %s", err)
			return
		}
		for i, key := range keys {
			k, value := n.Content[2*i], fields[key]
			if !frontmatter.IsString(k) {
				c.fail(file, "metadata key %q must be a string", key)
				continue
			}
			switch {
			case key == managedKey:
				flag = value
			case strings.HasPrefix(key, "cech-"):
				c.fail(file, "unknown reserved metadata key %q", key)
			}
			if key != managedKey && !frontmatter.IsString(value) {
				c.fail(file, "metadata.%s must be a string", key)
			}
		}
	}
	switch {
	case !frontmatter.IsString(flag) ||
		flag.Style&(yaml.SingleQuotedStyle|yaml.DoubleQuotedStyle) == 0 ||
		(flag.Value != "true" && flag.Value != "false"):
		c.fail(file, "set metadata.%s to quoted \"true\" or \"false\"", managedKey)
	case flag.Value == "false" && len(managedBy) > 0:
		c.fail(file, "metadata.%s must be \"true\" because the plugin declares %s", managedKey, strings.Join(managedBy, ", "))
	}
}
