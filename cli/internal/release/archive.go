package main

import (
	"archive/tar"
	"archive/zip"
	"compress/flate"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"time"
)

// entry is one file or folder in a release archive.
type entry struct {
	// name is the slash-separated path in the archive, ending in "/"
	// for a folder.
	name string
	// exec marks the binary, which gets mode 0755; other files get 0644.
	exec bool
	data []byte
}

func (e entry) dir() bool { return strings.HasSuffix(e.name, "/") }

func (e entry) mode() fs.FileMode {
	switch {
	case e.dir(), e.exec:
		return 0o755
	default:
		return 0o644
	}
}

// sortEntries puts entries in name order, so the archive's bytes do not
// depend on the order the files were found in.
func sortEntries(entries []entry) []entry {
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, func(a, b entry) int { return strings.Compare(a.name, b.name) })
	return sorted
}

// writeTarGz writes entries to w as a gzip-compressed tar archive whose
// bytes depend only on the entries, mtime and the Go release: every
// entry has mtime, owner 0 with no names, and a fixed mode, and the
// gzip header has no name or time.
func writeTarGz(w io.Writer, entries []entry, mtime time.Time) error {
	gz, err := gzip.NewWriterLevel(w, gzip.BestCompression)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(gz)
	for _, e := range sortEntries(entries) {
		h := &tar.Header{
			Name:    e.name,
			Mode:    int64(e.mode()),
			ModTime: mtime,
		}
		if e.dir() {
			h.Typeflag = tar.TypeDir
		} else {
			h.Typeflag = tar.TypeReg
			h.Size = int64(len(e.data))
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if _, err := tw.Write(e.data); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	return gz.Close()
}

// writeZip writes entries to w as a zip archive whose bytes depend only
// on the entries, mtime and the Go release. Each entry records a Unix
// mode, so the binary unpacks as executable where the unpacker honours
// modes.
func writeZip(w io.Writer, entries []entry, mtime time.Time) error {
	zw := zip.NewWriter(w)
	zw.RegisterCompressor(zip.Deflate, func(out io.Writer) (io.WriteCloser, error) {
		return flate.NewWriter(out, flate.BestCompression)
	})
	for _, e := range sortEntries(entries) {
		h := &zip.FileHeader{Name: e.name, Modified: mtime.UTC(), Method: zip.Deflate}
		mode := e.mode()
		if e.dir() {
			h.Method = zip.Store
			mode |= fs.ModeDir
		}
		h.SetMode(mode)
		f, err := zw.CreateHeader(h)
		if err != nil {
			return err
		}
		if _, err := f.Write(e.data); err != nil {
			return err
		}
	}
	return zw.Close()
}

// checksums returns a SHA256SUMS file for files, which maps each file's
// name to its bytes: one "<hex>  <name>" line per file in name order,
// the form sha256sum -c and shasum -a 256 -c read.
func checksums(files map[string][]byte) []byte {
	var b strings.Builder
	for _, name := range slices.Sorted(maps.Keys(files)) {
		fmt.Fprintf(&b, "%x  %s\n", sha256.Sum256(files[name]), name)
	}
	return []byte(b.String())
}
