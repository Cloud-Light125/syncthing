//go:build linux

// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package versioner

import (
	"slices"
	"testing"

	"github.com/syncthing/syncthing/lib/fs"
)

type fnosACLVersionInfo struct {
	fs.FileInfo
}

func (i fnosACLVersionInfo) Mode() fs.FileMode {
	return i.FileInfo.Mode() & fs.ModeType
}

type fnosACLVersionFS struct {
	fs.Filesystem
	chmods []string
}

func (f *fnosACLVersionFS) Lstat(name string) (fs.FileInfo, error) {
	info, err := f.Filesystem.Lstat(name)
	if err == nil && info.IsDir() {
		return fnosACLVersionInfo{info}, nil
	}
	return info, err
}

func (f *fnosACLVersionFS) PreserveDirectoryACL(_ string) bool {
	return true
}

func (f *fnosACLVersionFS) Chmod(name string, _ fs.FileMode) error {
	f.chmods = append(f.chmods, name)
	return nil
}

func TestFnOSACLVersionerDirTree(t *testing.T) {
	src := fs.NewFilesystem(fs.FilesystemTypeBasic, t.TempDir())
	base := fs.NewFilesystem(fs.FilesystemTypeBasic, t.TempDir())
	dst := &fnosACLVersionFS{Filesystem: base}
	if err := src.MkdirAll("new/nested", 0o750); err != nil {
		t.Fatal(err)
	}
	if err := base.Mkdir("existing", 0o700); err != nil {
		t.Fatal(err)
	}

	if err := dupDirTree(src, dst, "existing"); err != nil {
		t.Fatal(err)
	}
	if err := dupDirTree(src, dst, "new/nested"); err != nil {
		t.Fatal(err)
	}
	if err := fs.WriteFile(dst, "new/nested/payload", []byte("version"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := dupDirTree(src, dst, "new/nested/payload"); err == nil {
		t.Fatal("regular file accepted as a directory")
	}

	var want []string
	if !fs.PreserveDirectoryACL {
		want = []string{"existing", "new", "new/nested"}
	}
	if !slices.Equal(dst.chmods, want) {
		t.Fatalf("chmod paths = %v, want %v", dst.chmods, want)
	}
}
