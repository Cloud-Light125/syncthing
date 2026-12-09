//go:build linux && fnosacl

// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package fs

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// PreserveDirectoryACL indicates that trimacl detection is enabled in this
// build. Ordinary mounts retain upstream permission handling.
const PreserveDirectoryACL = true

type aclMount struct {
	path    string
	trimACL bool
}

var aclMountCache struct {
	sync.Mutex
	expires time.Time
	mounts  []aclMount
	err     error
}

var mountInfoUnescape = strings.NewReplacer(
	`\040`, " ",
	`\011`, "\t",
	`\012`, "\n",
	`\134`, `\`,
)

// ShouldPreserveDirectoryACL limits the workaround to trimacl mounts. The
// optional policy interface permits filesystem adapters (including the ACL
// regression fixtures) to describe their own permission semantics.
func ShouldPreserveDirectoryACL(filesystem Filesystem, name string) bool {
	if policy, ok := filesystem.(interface{ PreserveDirectoryACL(string) bool }); ok {
		return policy.PreserveDirectoryACL(name)
	}
	if filesystem.Type() != FilesystemTypeBasic {
		return false
	}
	path, err := rooted(name, filesystem.URI())
	if err != nil {
		return true
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}

	mounts, err := currentACLMounts()
	if err != nil {
		// If mount metadata is unavailable, do not risk destructive
		// permission changes in the opt-in compatibility build.
		return true
	}
	return mountPreservesACL(mounts, filepath.Clean(path))
}

func currentACLMounts() ([]aclMount, error) {
	aclMountCache.Lock()
	defer aclMountCache.Unlock()
	if time.Now().Before(aclMountCache.expires) {
		return aclMountCache.mounts, aclMountCache.err
	}
	file, err := os.Open("/proc/self/mountinfo")
	var mounts []aclMount
	if err == nil {
		mounts, err = parseACLMounts(file)
		_ = file.Close()
	}
	aclMountCache.mounts = mounts
	aclMountCache.err = err
	aclMountCache.expires = time.Now().Add(5 * time.Second)
	return mounts, err
}

func parseACLMounts(r io.Reader) ([]aclMount, error) {
	var mounts []aclMount
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		before, after, ok := strings.Cut(scanner.Text(), " - ")
		if !ok {
			continue
		}
		fields, fsFields := strings.Fields(before), strings.Fields(after)
		if len(fields) < 6 || len(fsFields) < 3 {
			continue
		}
		mounts = append(mounts, aclMount{
			path: filepath.Clean(mountInfoUnescape.Replace(fields[4])),
			trimACL: hasTrimACL(fields[5]) || hasTrimACL(fsFields[2]),
		})
	}
	return mounts, scanner.Err()
}

func hasTrimACL(options string) bool {
	for _, opt := range strings.Split(options, ",") {
		if opt == "trimacl" {
			return true
		}
	}
	return false
}

func mountPreservesACL(mounts []aclMount, path string) bool {
	// Longest matching mount point wins, including non-trimacl nested
	// mounts. A missing mount record is treated conservatively.
	longest, preserve := -1, true
	for _, mount := range mounts {
		if mount.path != "/" && path != mount.path && !strings.HasPrefix(path, mount.path+"/") {
			continue
		}
		if len(mount.path) >= longest {
			longest, preserve = len(mount.path), mount.trimACL
		}
	}
	return preserve
}
