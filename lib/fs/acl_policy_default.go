//go:build !linux || !fnosacl

// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package fs

// PreserveDirectoryACL is opt-in; regular builds keep upstream behavior.
const PreserveDirectoryACL = false

// ShouldPreserveDirectoryACL leaves normal builds unchanged.
func ShouldPreserveDirectoryACL(Filesystem, string) bool {
	return false
}
