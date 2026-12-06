//go:build !darwin && !linux

package gitrevision

import "os"

func systemStat(os.FileInfo) (uint64, int64) {
	return 0, 0
}
