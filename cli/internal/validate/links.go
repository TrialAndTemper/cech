package validate

import (
	"bytes"
	"errors"
	"io/fs"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/TrialAndTemper/cech/cli/internal/frontmatter"
)

// checkLinks checks the links in the Markdown files of the skill folder
// of skillFile. body is the Markdown of skillFile, or, without parsed, it
// is unknown and only the other files' links are checked.
func (c *checker) checkLinks(skillFile, body string, parsed bool) {
	dir := path.Dir(skillFile)
	root, err := c.root.OpenRoot(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		// The loader has reported the missing SKILL.md.
		return
	case err != nil:
		c.readError(dir, err)
		return
	}
	defer func() { _ = root.Close() }()
	fsys := root.FS()
	md := goldmark.DefaultParser()
	main := path.Base(skillFile)
	links := make(map[string][]string)
	err = fs.WalkDir(fsys, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			c.readError(path.Join(dir, file), err)
			return nil
		}
		if entry.IsDir() || !strings.EqualFold(path.Ext(file), ".md") {
			return nil
		}
		// A symlink that is broken, leaves the folder or names a folder
		// breaks the standalone copy, SKILL.md included, though the
		// loader reads it from the marketplace root. The message leaves
		// out the system's error.
		info, err := fs.Stat(fsys, file)
		switch {
		case errors.Is(err, fs.ErrPermission):
			c.readError(path.Join(dir, file), err)
			return nil
		case err != nil || !info.Mode().IsRegular():
			c.fail(path.Join(dir, file), "must be a file, or a symlink to a file, inside the skill folder")
			return nil
		}
		src := []byte(body)
		switch {
		case file == main && !parsed:
			return nil
		case file != main:
			src, err = fs.ReadFile(fsys, file)
			if err != nil {
				c.readError(path.Join(dir, file), err)
				return nil
			}
			if bytes.HasPrefix(src, []byte("---")) {
				if fm, err := frontmatter.Parse(src); err == nil {
					src = []byte(fm.Body)
				}
			}
		}
		used, unused := destinations(md, src)
		for _, dest := range used {
			if target := c.checkLink(fsys, dir, file, dest); target != "" {
				links[file] = append(links[file], target)
			}
		}
		// An unused definition must resolve, but is no reference.
		for _, dest := range unused {
			c.checkLink(fsys, dir, file, dest)
		}
		return nil
	})
	if err != nil {
		c.readError(dir, err)
	}
	c.checkReferenceDepth(dir, main, links)
}

// destinations returns the destinations of the inline and
// reference-style links and images in src, and apart from them those of
// the reference definitions no link uses. The Markdown parser handles
// titles, escaped punctuation and code examples.
func destinations(md parser.Parser, src []byte) (used, unused []string) {
	ctx := parser.NewContext()
	doc := md.Parse(text.NewReader(src), parser.WithContext(ctx))
	// The visitor always continues and returns no error.
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			switch v := n.(type) {
			case *ast.Link:
				used = append(used, string(v.Destination))
			case *ast.Image:
				used = append(used, string(v.Destination))
			}
		}
		return ast.WalkContinue, nil
	})
	slices.Sort(used)
	used = slices.Compact(used)
	for _, ref := range ctx.References() {
		if dest := string(ref.Destination()); !slices.Contains(used, dest) {
			unused = append(unused, dest)
		}
	}
	slices.Sort(unused)
	return used, slices.Compact(unused)
}

// scheme matches a URL scheme, and drive a Windows drive path, which
// url.Parse would read as the scheme of a one-letter name.
var (
	scheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)
	drive  = regexp.MustCompile(`^[A-Za-z]:[/\\]`)
)

// linkPath returns the local path that dest names after its query and
// fragment, with local false for an external URL or a link within the
// same file. A percent sign that starts no valid escape stays literal,
// as browsers keep it.
func linkPath(dest string) (p string, local bool) {
	decoded := string(util.ResolveEntityNames(util.ResolveNumericReferences(util.UnescapePunctuations([]byte(dest)))))
	if drive.MatchString(decoded) {
		return decoded, true
	}
	if u, err := url.Parse(decoded); err == nil {
		switch {
		case strings.EqualFold(u.Scheme, "file"):
			return decoded, true
		case u.Scheme != "", u.Host != "":
			return "", false
		}
		return u.Path, u.Path != ""
	}
	if scheme.MatchString(decoded) {
		return "", false
	}
	p, _, _ = strings.Cut(decoded, "#")
	p, _, _ = strings.Cut(p, "?")
	return p, p != ""
}

// checkLink checks the destination dest in file, a path in the skill
// folder fsys at dir, and returns the Markdown file it names in the
// folder, or "".
func (c *checker) checkLink(fsys fs.FS, dir, file, dest string) string {
	source := path.Join(dir, file)
	p, local := linkPath(dest)
	switch {
	case !local:
		return ""
	case drive.MatchString(p) || path.IsAbs(p) || scheme.MatchString(p):
		c.warn(source, "use a relative path for the file link %q", dest)
		return ""
	}
	target := path.Join(path.Dir(file), p)
	if !fs.ValidPath(target) || strings.Contains(p, "\\") {
		c.fail(source, "link %q must stay within the skill folder", dest)
		return ""
	}
	// The names are matched before the system resolves them, so a
	// link resolves alike where the file system ignores case and where
	// it does not.
	found, denied, err := lookup(fsys, target)
	if errors.Is(err, fs.ErrPermission) {
		// The folder is reported, as the walks report it, not the
		// file whose link reached it.
		c.readError(path.Join(dir, denied), err)
		return ""
	}
	if found == caseDiffers {
		c.fail(source, "link %q must match the case of the names in the skill folder", dest)
		return ""
	}
	// The message leaves out the system's error, whose text differs by
	// OS: a missing target and a symlink out of the folder read the same.
	var info fs.FileInfo
	if found == exact {
		info, err = fs.Stat(fsys, target)
	}
	switch {
	case errors.Is(err, fs.ErrPermission):
		c.readError(path.Join(dir, target), err)
	case found == missing || err != nil:
		c.fail(source, "link %q does not resolve inside the skill folder", dest)
	case !info.IsDir() && strings.EqualFold(path.Ext(target), ".md"):
		return target
	}
	return ""
}

// How lookup found a path.
const (
	missing = iota
	caseDiffers
	exact
)

// lookup finds each name of target, a valid path in fsys, among the
// entries of its folder, and reports whether all match exactly, one
// differs only in case, or one is missing. A folder it cannot list
// makes target missing, unless reading it was denied: then it returns
// that folder and the error.
func lookup(fsys fs.FS, target string) (found int, denied string, err error) {
	if target == "." {
		return exact, "", nil
	}
	dir := "."
	found = exact
	for name := range strings.SplitSeq(target, "/") {
		entries, err := fs.ReadDir(fsys, dir)
		if errors.Is(err, fs.ErrPermission) {
			return missing, dir, err
		} else if err != nil {
			return missing, "", nil
		}
		i := slices.IndexFunc(entries, func(e fs.DirEntry) bool { return e.Name() == name })
		if i < 0 {
			i = slices.IndexFunc(entries, func(e fs.DirEntry) bool { return strings.EqualFold(e.Name(), name) })
			if i < 0 {
				return missing, "", nil
			}
			found = caseDiffers
		}
		dir = path.Join(dir, entries[i].Name())
	}
	return found, "", nil
}

// checkReferenceDepth follows the links between Markdown files breadth
// first, so a file SKILL.md links to directly is never also reported as
// a deep reference through another file. Only chains reachable from
// SKILL.md count, and an image or other asset is never a reference.
func (c *checker) checkReferenceDepth(dir, main string, links map[string][]string) {
	queue := []string{main}
	seen := map[string]bool{main: true}
	for len(queue) > 0 {
		from := queue[0]
		queue = queue[1:]
		for _, target := range links[from] {
			if seen[target] {
				continue
			}
			seen[target] = true
			if from != main {
				c.warn(path.Join(dir, from), "link to %q is more than one reference away from SKILL.md", target)
			}
			queue = append(queue, target)
		}
	}
}
