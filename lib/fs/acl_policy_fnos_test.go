//go:build linux && fnosacl

// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package fs

import (
	"strings"
	"testing"
)

func TestFnOSACLMountDetection(t *testing.T) {
	mountinfo := `30 1 8:1 / / rw - ext4 /dev/sda1 rw
31 30 0:2 / /vol1 rw,relatime - btrfs /dev/mapper/volume1 rw,trimacl,ssd
32 31 0:3 / /vol1/normal rw - tmpfs tmpfs rw
33 30 0:4 / /vol2 rw,trimacl - btrfs /dev/mapper/volume2 rw
34 30 0:5 / /a\040b rw - btrfs /dev/mapper/volume3 rw,trimacl
35 30 0:6 / /other rw - btrfs /dev/mapper/volume4 rw,notrimacl
`
	mounts, err := parseACLMounts(strings.NewReader(mountinfo))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"/", false},
		{"/tmp/data", false},
		{"/vol1", true},
		{"/vol1/1000/syncthing", true},
		{"/vol10/1000", false},
		{"/vol1/normal", false},
		{"/vol1/normal/nested", false},
		{"/vol2/backup", true},
		{"/a b/backup", true},
		{"/other/backup", false},
	} {
		if got := mountPreservesACL(mounts, tc.path); got != tc.want {
			t.Errorf("%s: preserve = %v, want %v", tc.path, got, tc.want)
		}
	}
	if !mountPreservesACL(nil, "/vol1/unknown") {
		t.Fatal("unknown mount must preserve ACL conservatively")
	}
}
