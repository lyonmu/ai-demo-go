//go:build !unix

package skills

import "io/fs"

func fileIdentity(fs.FileInfo) any { return nil }
