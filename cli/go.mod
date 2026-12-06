module github.com/TrialAndTemper/cech/cli

go 1.27.0

require (
	github.com/BurntSushi/toml v1.6.0 // TOML data files; the standard library reads no TOML
	github.com/pelletier/go-toml/v2 v2.3.1 // TOML source positions for byte-preserving settings edits
	github.com/spf13/cobra v1.10.2 // the command tree, help and completion (ADR 16 item 1)
	github.com/yuin/goldmark v1.8.7 // parse links and images in skill Markdown as CommonMark
	go.yaml.in/yaml/v3 v3.0.5 // SKILL.md and agent frontmatter, read as the harnesses read it
)

require (
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.0.10 // indirect
)
