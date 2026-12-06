//go:build darwin

package gitrevision

import (
	"os"
	"syscall"
)

func systemStat(info os.FileInfo) (uint64, int64) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, 0
	}
	return stat.Ino, stat.Ctimespec.Nano()
}
