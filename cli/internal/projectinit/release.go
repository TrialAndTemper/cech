package projectinit

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/TrialAndTemper/cech/cli/internal/build"
	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
	"github.com/TrialAndTemper/cech/cli/internal/projectconfig"
)

type release struct {
	projectconfig.Pin
	namespace, catalogue string
	plugins              []string
}

func readRelease(ctx context.Context, source, ref string) (release, error) {
	dir, err := os.MkdirTemp("", "cech-release-")
	if err != nil {
		return release{}, marketplace.Unreadable(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	ref, err = selectTag(ctx, dir, source, ref)
	if err != nil {
		return release{}, err
	}
	if _, err = git(ctx, dir, "init", "--bare", "--template="); err != nil {
		return release{}, marketplace.Unreadable(fmt.Errorf("prepare git fetch: %w", err))
	}
	if _, err = git(ctx, dir, "fetch", "--depth=1", "--no-tags", "--no-recurse-submodules", "--", source, "refs/tags/"+ref); err != nil {
		return release{}, marketplace.Unreadable(fmt.Errorf("fetch %s: %w", ref, err))
	}
	id, err := git(ctx, dir, "rev-parse", "--verify", "FETCH_HEAD^{commit}")
	if err != nil {
		return release{}, fmt.Errorf("resolve %s to a commit: %w", ref, err)
	}
	commit := strings.TrimSpace(string(id))
	if !projectconfig.IsCommit(commit) {
		return release{}, fmt.Errorf("%s did not resolve to a 40-character commit ID", ref)
	}
	catalogue, err := git(ctx, dir, "show", commit+":"+build.CataloguePath)
	if err != nil {
		return release{}, fmt.Errorf("%s at %s: %w", build.CataloguePath, ref, err)
	}
	data, err := git(ctx, dir, "show", commit+":"+marketplace.DataFile)
	if err != nil {
		return release{}, fmt.Errorf("%s at %s: %w", marketplace.DataFile, ref, err)
	}
	return parseRelease(projectconfig.Pin{Source: source, Ref: ref, Commit: commit}, data, catalogue)
}

func selectTag(ctx context.Context, dir, source, ref string) (string, error) {
	patterns := []string{"refs/tags/v*", "refs/heads/v*"}
	if ref != "" {
		patterns = []string{"refs/tags/" + ref, "refs/heads/" + ref}
	}
	out, err := git(ctx, dir, append([]string{"ls-remote", "--refs", "--", source}, patterns...)...)
	if err != nil {
		return "", marketplace.Unreadable(fmt.Errorf("list source tags: %w", err))
	}

	// Git matches patterns against ref suffixes, so use the full names
	// in its output to distinguish tags and branches.
	heads := make(map[string]bool)
	var selected string
	for line := range strings.SplitSeq(string(out), "\n") {
		_, name, _ := strings.Cut(line, "\t")
		if branch, ok := strings.CutPrefix(name, "refs/heads/"); ok {
			heads[branch] = true
		}
		if tag, ok := strings.CutPrefix(name, "refs/tags/"); ok {
			if ref != "" && tag == ref ||
				ref == "" && projectconfig.IsTag(tag) && !marketplace.IsPreRelease(tag) && newer(tag, selected) {
				selected = tag
			}
		}
	}
	switch {
	case selected == "" && ref != "":
		return "", fmt.Errorf("source has no tag %s", ref)
	case selected == "":
		return "", errors.New("source has no final release tag; pass --ref to select a release candidate")
	case heads[selected]:
		return "", fmt.Errorf("source has both a branch and a tag named %s (rename the branch so both harnesses pin the tag)", selected)
	}
	return selected, nil
}

func newer(tag, current string) bool {
	if current == "" {
		return true
	}
	// The components are canonical decimal strings. Comparing their lengths
	// first gives numeric order without an integer size limit.
	parts := strings.Split(tag[1:], ".")
	for i, number := range strings.Split(current[1:], ".") {
		if parts[i] != number {
			if len(parts[i]) != len(number) {
				return len(parts[i]) > len(number)
			}
			return parts[i] > number
		}
	}
	return false
}

func git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	// Source URLs are validated and are separated from options by --.
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // Git only runs the fixed subcommands above.
	cmd.Dir = dir
	// A caller running during a Git hook may have these set for its own tree.
	cmd.Env = slices.DeleteFunc(os.Environ(), func(env string) bool {
		name, _, _ := strings.Cut(env, "=")
		switch name {
		case "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES":
			return true
		}
		return false
	})
	out, err := cmd.Output()
	if err != nil {
		// Git diagnostics can include a URL rewritten by the user's config.
		// Keep the command's status without printing a rewritten URL or credentials.
		return nil, err
	}
	return out, nil
}

func parseRelease(pin projectconfig.Pin, data, catalogue []byte) (release, error) {
	var fields map[string]any
	if _, err := toml.Decode(string(data), &fields); err != nil {
		return release{}, fmt.Errorf("%s: %w", marketplace.DataFile, err)
	}
	namespace, _ := fields["namespace"].(string)
	if !marketplace.IsNamespace(namespace) {
		return release{}, fmt.Errorf("%s: invalid or missing namespace", marketplace.DataFile)
	}
	var manifest struct {
		Name    string `json:"name"`
		Plugins []struct {
			Name string `json:"name"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(catalogue, &manifest); err != nil {
		return release{}, fmt.Errorf("%s: %w", build.CataloguePath, err)
	}
	expected := marketplace.CatalogueName(namespace, pin.Ref[1:])
	if manifest.Name != expected {
		return release{}, fmt.Errorf("%s: name is %q, want %q for %s", build.CataloguePath, manifest.Name, expected, pin.Ref)
	}
	if manifest.Plugins == nil {
		return release{}, fmt.Errorf("%s: plugins must be an array", build.CataloguePath)
	}
	plugins := make([]string, 0, len(manifest.Plugins))
	seen := make(map[string]bool)
	for _, plugin := range manifest.Plugins {
		if !marketplace.IsPluginName(namespace, plugin.Name) || seen[plugin.Name] {
			return release{}, fmt.Errorf("%s: plugin name %q is invalid or repeated", build.CataloguePath, plugin.Name)
		}
		seen[plugin.Name] = true
		plugins = append(plugins, plugin.Name)
	}
	return release{Pin: pin, namespace: namespace, catalogue: expected, plugins: plugins}, nil
}
