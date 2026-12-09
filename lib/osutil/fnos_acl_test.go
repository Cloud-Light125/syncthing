//go:build linux

// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package osutil_test

import (
	"errors"
	"io"
	"os"
	"slices"
	"testing"

	"github.com/syncthing/syncthing/lib/fs"
	"github.com/syncthing/syncthing/lib/osutil"
)

type fnosACLTargetInfo struct {
	fs.FileInfo
}

func (i fnosACLTargetInfo) Mode() fs.FileMode {
	return i.FileInfo.Mode() & fs.ModeType
}

type fnosACLTargetFS struct {
	fs.Filesystem
	chmods    []fs.FileMode
	renameErr error
}

func (f *fnosACLTargetFS) Stat(name string) (fs.FileInfo, error) {
	info, err := f.Filesystem.Stat(name)
	if err == nil && info.IsDir() {
		return fnosACLTargetInfo{info}, nil
	}
	return info, err
}

func (f *fnosACLTargetFS) PreserveDirectoryACL(_ string) bool {
	return true
}

func (f *fnosACLTargetFS) Chmod(_ string, mode fs.FileMode) error {
	f.chmods = append(f.chmods, mode&fs.ModePerm)
	return nil
}

func (f *fnosACLTargetFS) Rename(from, to string) error {
	if f.renameErr != nil {
		return f.renameErr
	}
	return f.Filesystem.Rename(from, to)
}

func TestFnOSACLFileOperations(t *testing.T) {
	base := fs.NewFilesystem(fs.FilesystemTypeBasic, t.TempDir())
	if err := base.Mkdir("dir", 0o700); err != nil {
		t.Fatal(err)
	}
	f := &fnosACLTargetFS{Filesystem: base}
	const source = "dir/source"
	const copied = "dir/copied"
	const renamed = "dir/renamed"
	const payload = "fnOS ACL regression payload"

	if err := fs.WriteFile(f, source, []byte(payload), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := osutil.Copy(fs.CopyRangeMethodStandard, f, f, source, copied); err != nil {
		t.Fatal(err)
	}
	if err := osutil.RenameOrCopy(fs.CopyRangeMethodStandard, f, f, copied, renamed); err != nil {
		t.Fatal(err)
	}
	if _, err := base.Stat(copied); !fs.IsNotExist(err) {
		t.Fatalf("rename did not remove original path: %v", err)
	}

	f.renameErr = os.ErrPermission
	if err := osutil.RenameOrCopy(fs.CopyRangeMethodStandard, f, f, renamed, copied); !errors.Is(err, os.ErrPermission) {
		t.Fatalf("expected permission error, got %v", err)
	}
	for _, name := range []string{source, renamed} {
		fd, err := f.Open(name)
		if err != nil {
			t.Fatal(err)
		}
		data, readErr := io.ReadAll(fd)
		closeErr := fd.Close()
		if readErr != nil || closeErr != nil || string(data) != payload {
			t.Fatalf("%s: data=%q read=%v close=%v", name, data, readErr, closeErr)
		}
	}

	var want []fs.FileMode
	if !fs.PreserveDirectoryACL {
		want = []fs.FileMode{0o755, 0, 0o755, 0, 0o755, 0}
	}
	if !slices.Equal(f.chmods, want) {
		t.Fatalf("chmod sequence = %v, want %v", f.chmods, want)
	}
}
