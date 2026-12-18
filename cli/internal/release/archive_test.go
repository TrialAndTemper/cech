package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"io/fs"
	"testing"
	"time"
)

var (
	testMtime   = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	testEntries = []entry{
		{name: "licences/a/", data: nil},
		{name: "NOTICE", data: []byte("notice\n")},
		{name: "cech", exec: true, data: []byte("binary")},
		{name: "licences/", data: nil},
		{name: "licences/a/LICENSE", data: []byte("licence\n")},
		{name: "LICENSE", data: []byte("mit\n")},
	}
	// wantEntries is testEntries in archive order, with each mode.
	wantEntries = []struct {
		name string
		mode fs.FileMode
	}{
		{"LICENSE", 0o644},
		{"NOTICE", 0o644},
		{"cech", 0o755},
		{"licences/", 0o755 | fs.ModeDir},
		{"licences/a/", 0o755 | fs.ModeDir},
		{"licences/a/LICENSE", 0o644},
	}
)

// Criterion 8: a tar.gz holds the entries in name order, each with a
// fixed mode, the commit's time and no owner.
func TestTarGz(t *testing.T) {
	var b bytes.Buffer
	if err := writeTarGz(&b, testEntries, testMtime); err != nil {
		t.Fatal(err)
	}
	gz, err := gzip.NewReader(&b)
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	for i := 0; ; i++ {
		h, err := tr.Next()
		if err == io.EOF {
			if i != len(wantEntries) {
				t.Errorf("%d entries; want %d", i, len(wantEntries))
			}
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		want := wantEntries[i]
		if h.Name != want.name || h.FileInfo().Mode() != want.mode || !h.ModTime.Equal(testMtime) ||
			h.Uid != 0 || h.Gid != 0 || h.Uname != "" || h.Gname != "" {
			t.Errorf("entry %d: %s %v %v uid %d gid %d %q %q; want %s %v %v and no owner",
				i, h.Name, h.FileInfo().Mode(), h.ModTime, h.Uid, h.Gid, h.Uname, h.Gname, want.name, want.mode, testMtime)
		}
	}
}

// Criterion 8: a zip holds the entries in name order, each with a Unix
// mode and the commit's time.
func TestZip(t *testing.T) {
	var b bytes.Buffer
	if err := writeZip(&b, testEntries, testMtime); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(b.Bytes()), int64(b.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != len(wantEntries) {
		t.Fatalf("%d entries; want %d", len(zr.File), len(wantEntries))
	}
	for i, f := range zr.File {
		want := wantEntries[i]
		if f.Name != want.name || f.Mode() != want.mode || !f.Modified.Equal(testMtime) {
			t.Errorf("entry %d: %s %v %v; want %s %v %v", i, f.Name, f.Mode(), f.Modified, want.name, want.mode, testMtime)
		}
		// The reader takes a folder from the trailing slash alone, so
		// check the Unix file type the writer stores.
		unixType, wantType := f.ExternalAttrs>>16&0o170000, uint32(0o100000)
		if want.mode.IsDir() {
			wantType = 0o040000
		}
		if unixType != wantType {
			t.Errorf("entry %d: %s has Unix file type %o; want %o", i, f.Name, unixType, wantType)
		}
	}
}

// Criterion 11: the bytes depend only on the entries and the time, not
// on the order the files were found in or the time's zone.
func TestArchivesAreStable(t *testing.T) {
	reversed := make([]entry, len(testEntries))
	for i, e := range testEntries {
		reversed[len(testEntries)-1-i] = e
	}
	for name, write := range map[string]func(io.Writer, []entry, time.Time) error{"tar.gz": writeTarGz, "zip": writeZip} {
		var a, b bytes.Buffer
		if err := write(&a, testEntries, testMtime); err != nil {
			t.Fatal(err)
		}
		if err := write(&b, reversed, testMtime.In(time.FixedZone("UTC+1", 3600))); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(a.Bytes(), b.Bytes()) {
			t.Errorf("%s: two writes of the same entries differ", name)
		}
	}
}

// Criterion 9.
func TestChecksums(t *testing.T) {
	got := string(checksums(map[string][]byte{"b.zip": []byte("b"), "a.tar.gz": []byte("a")}))
	want := "ca978112ca1bbdcafac231b39a23dc4da786eff8147c4e72b9807785afee48bb  a.tar.gz\n" +
		"3e23e8160039594a33894f6564e1b1348bbd7a0088d42c4acb73eeaed59c009d  b.zip\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
