//go:build linux

// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package model

import (
	"errors"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/syncthing/syncthing/lib/fs"
)

// Emulate fnOS: directory mode bits report 000 although the effective
// filesystem permissions allow access. Record chmod without changing the
// real temporary directory's permissions.
type fnosACLModelInfo struct {
	fs.FileInfo
}

func (i fnosACLModelInfo) Mode() fs.FileMode {
	return i.FileInfo.Mode() & fs.ModeType
}

type fnosACLModelFS struct {
	fs.Filesystem
	chmods []fs.FileMode
}

func (f *fnosACLModelFS) Stat(name string) (fs.FileInfo, error) {
	info, err := f.Filesystem.Stat(name)
	if err == nil && info.IsDir() {
		return fnosACLModelInfo{info}, nil
	}
	return info, err
}

func (f *fnosACLModelFS) PreserveDirectoryACL(_ string) bool {
	return true
}

func (f *fnosACLModelFS) Chmod(_ string, mode fs.FileMode) error {
	f.chmods = append(f.chmods, mode&fs.ModePerm)
	return nil
}

func TestFnOSACLInWritableDir(t *testing.T) {
	for _, ignorePerms := range []bool{false, true} {
		t.Run(strconv.FormatBool(ignorePerms), func(t *testing.T) {
			base := fs.NewFilesystem(fs.FilesystemTypeBasic, t.TempDir())
			if err := base.Mkdir("dir", 0o700); err != nil {
				t.Fatal(err)
			}
			f := &fnosACLModelFS{Filesystem: base}
			const name = "dir/file"

			if err := inWritableDir(func(path string) error {
				return fs.WriteFile(f, path, []byte("payload"), 0o600)
			}, f, name, ignorePerms); err != nil {
				t.Fatal(err)
			}
			if _, err := base.Stat(name); err != nil {
				t.Fatal(err)
			}
			if err := inWritableDir(f.Remove, f, name, ignorePerms); err != nil {
				t.Fatal(err)
			}
			if _, err := base.Stat(name); !fs.IsNotExist(err) {
				t.Fatalf("file was not removed: %v", err)
			}

			calls := 0
			err := inWritableDir(func(string) error {
				calls++
				return os.ErrPermission
			}, f, name, ignorePerms)
			if !errors.Is(err, os.ErrPermission) || calls != 1 {
				t.Fatalf("permission error was not propagated: err=%v calls=%d", err, calls)
			}

			err = inWritableDir(func(string) error {
				t.Fatal("operation executed with missing parent")
				return nil
			}, f, "missing/file", ignorePerms)
			if !fs.IsNotExist(err) {
				t.Fatalf("expected missing parent error, got %v", err)
			}

			var want []fs.FileMode
			if !fs.PreserveDirectoryACL {
				want = []fs.FileMode{0o700, 0, 0o700, 0, 0o700, 0}
			}
			if !slices.Equal(f.chmods, want) {
				t.Fatalf("chmod sequence = %v, want %v", f.chmods, want)
			}
		})
	}
}
