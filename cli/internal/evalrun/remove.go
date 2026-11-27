package evalrun

import (
	"io/fs"
	"os"
)

// RestorePermissionsAndRemoveAll removes path and what it holds, as
// os.RemoveAll does. When that fails, it gives the owner back read,
// write and search permission on path and each folder under it, and
// tries once more: a container runs as the user, so a run can take
// those permissions away from a folder it writes, which would otherwise
// leave the folder's files behind. It follows no symbolic link, so it
// changes no folder outside path.
func RestorePermissionsAndRemoveAll(path string) error {
	if os.RemoveAll(path) == nil {
		return nil
	}
	if info, err := os.Lstat(path); err == nil && info.IsDir() {
		_ = os.Chmod(path, 0o700) // #nosec G302 -- a folder, the owner's alone
		if r, err := os.OpenRoot(path); err == nil {
			// The walk gives a folder its permissions before it reads it.
			_ = fs.WalkDir(r.FS(), ".", func(p string, d fs.DirEntry, err error) error {
				if err == nil && d.IsDir() {
					_ = r.Chmod(p, 0o700)
				}
				return nil
			})
			_ = r.Close()
		}
	}
	return os.RemoveAll(path)
}
