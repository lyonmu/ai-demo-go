//go:build unix

package skills

import (
	"io/fs"
	"syscall"
)

func fileIdentity(info fs.FileInfo) any {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return nil
	}
	return []any{stat.Dev, stat.Ino}
}
