//go:build linux && fnosacl

// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this file,
// You can obtain one at https://mozilla.org/MPL/2.0/.

package fs

// PreserveDirectoryACL avoids chmod-based directory preparation in the fnOS
// compatibility build. Access decisions are left to the filesystem's ACL.
const PreserveDirectoryACL = true
