package projectinit

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/TrialAndTemper/cech/cli/internal/marketplace"
)

type snapshot struct {
	info    fs.FileInfo
	content []byte
}

func readSnapshot(root *os.Root, path string) (snapshot, error) {
	name := filepath.FromSlash(path)
	parent, err := root.Lstat(filepath.Dir(name))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return snapshot{}, nil
	case err != nil:
		return snapshot{}, marketplace.ReadError(err)
	case !parent.IsDir():
		return snapshot{}, fmt.Errorf("%s is not a real directory", filepath.Dir(path))
	}

	info, err := root.Lstat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return snapshot{}, nil
	case err != nil:
		return snapshot{}, marketplace.ReadError(err)
	case !info.Mode().IsRegular():
		return snapshot{info: info}, errors.New("expected a regular file, without a symlink")
	}

	content, err := root.ReadFile(name)
	if err != nil {
		return snapshot{info: info}, marketplace.ReadError(err)
	}
	if content == nil {
		content = []byte{}
	}
	return snapshot{info: info, content: content}, nil
}

func (s snapshot) mode() fs.FileMode {
	if s.info == nil {
		if runtime.GOOS == "windows" {
			return 0o666 // Windows reports only the read-only attribute.
		}
		return 0o644
	}
	return s.info.Mode() & (fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky)
}

func (s snapshot) same(other snapshot) bool {
	if s.info == nil || other.info == nil {
		return s.info == nil && other.info == nil
	}
	return os.SameFile(s.info, other.info) && s.mode() == other.mode() && bytes.Equal(s.content, other.content)
}

type edit struct {
	path           string
	before         snapshot
	after          []byte
	staged, backup string
	published      snapshot
}

type transaction struct {
	root    *os.Root
	edits   []edit
	madeDir []string
}

func (tx *transaction) stage() error {
	for i := range tx.edits {
		edit := &tx.edits[i]
		if err := tx.stageEdit(edit); err != nil {
			return fmt.Errorf("%s: prepare write: %w", edit.path, err)
		}
	}
	return nil
}

func (tx *transaction) stageEdit(edit *edit) error {
	dir := filepath.Dir(filepath.FromSlash(edit.path))
	if err := tx.root.Mkdir(dir, 0o755); err == nil {
		tx.madeDir = append(tx.madeDir, dir)
	} else if !errors.Is(err, fs.ErrExist) {
		return err
	}
	if err := tx.checkUnchanged(edit); err != nil {
		return err
	}
	next, err := tx.stageFile(dir, edit.after, edit.before.mode())
	edit.staged = next
	if err != nil || edit.before.info == nil {
		return err
	}
	// Link the old inode so a rollback also preserves its metadata.
	backup := filepath.Join(dir, ".cech-init-"+rand.Text()+".tmp")
	if err := tx.root.Link(filepath.FromSlash(edit.path), backup); err != nil {
		return err
	}
	edit.backup = backup
	return nil
}

func (tx *transaction) stageFile(dir string, data []byte, mode fs.FileMode) (string, error) {
	name := filepath.Join(dir, ".cech-init-"+rand.Text()+".tmp")
	file, err := tx.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	if _, err = file.Write(data); err == nil {
		// Chmod runs after writing to preserve the mode despite umask and
		// systems that clear special mode bits during a write.
		err = file.Chmod(mode)
	}
	return name, errors.Join(err, file.Close())
}

func (tx *transaction) checkUnchanged(edit *edit) error {
	current, err := readSnapshot(tx.root, edit.path)
	if err != nil {
		return err
	}
	if !edit.before.same(current) {
		return errors.New("file changed while init was running")
	}
	return nil
}

func (tx *transaction) apply(report func() error) error {
	// Publishing the config first with a no-clobber link prevents two
	// concurrent invocations from installing competing settings.
	applied := 0
	for i := range tx.edits {
		edit := &tx.edits[i]
		published, err := readSnapshot(tx.root, edit.staged)
		if err == nil && published.info == nil {
			err = fs.ErrNotExist
		}
		if err != nil {
			return tx.fail(applied, fmt.Errorf("%s: publish: %w", edit.path, err))
		}
		if err = tx.checkUnchanged(edit); err != nil {
			return tx.fail(applied, fmt.Errorf("%s: %w", edit.path, err))
		}
		name := filepath.FromSlash(edit.path)
		if edit.before.info == nil {
			err = tx.root.Link(edit.staged, name)
		} else {
			err = tx.root.Rename(edit.staged, name)
		}
		if err != nil {
			return tx.fail(applied, fmt.Errorf("%s: publish: %w", edit.path, err))
		}
		edit.published = published
		applied++
	}
	for i := range tx.edits {
		edit := &tx.edits[i]
		actual, err := readSnapshot(tx.root, edit.path)
		if err == nil && (!edit.published.same(actual) || !bytes.Equal(actual.content, edit.after) ||
			edit.before.info != nil && actual.mode() != edit.before.mode()) {
			err = errors.New("file identity, contents or mode differ")
		}
		if err != nil {
			return tx.fail(applied, fmt.Errorf("%s: read back: %w", edit.path, err))
		}
	}
	if err := report(); err != nil {
		return tx.fail(applied, err)
	}
	return nil
}

func (tx *transaction) fail(applied int, cause error) error {
	errs := []error{cause}
	for i := applied - 1; i >= 0; i-- {
		edit := &tx.edits[i]
		current, err := readSnapshot(tx.root, edit.path)
		if err == nil && !edit.published.same(current) {
			err = errors.New("file changed after init published it")
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: skip rollback: %w", edit.path, err))
			continue
		}
		name := filepath.FromSlash(edit.path)
		if edit.backup != "" {
			err = tx.root.Rename(edit.backup, name)
			// If restore fails, leave the original accessible for recovery.
			if err != nil {
				err = fmt.Errorf("restore from %s: %w", edit.backup, err)
				edit.backup = ""
			}
		} else {
			err = tx.root.Remove(name)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: roll back: %w", edit.path, err))
		}
	}
	return errors.Join(errs...)
}

func (tx *transaction) clean() {
	for _, edit := range tx.edits {
		for _, name := range []string{edit.staged, edit.backup} {
			if name != "" {
				_ = tx.root.Remove(name)
			}
		}
	}
	for _, dir := range tx.madeDir {
		_ = tx.root.Remove(dir) // only removes an empty directory
	}
}
