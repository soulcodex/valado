package typescript

import (
	"crypto/sha256"
	"fmt"
	"runtime"
	"strings"
)

func isCollectorBuildID(value string) bool {
	version, ok := strings.CutPrefix(value, "valado-typescript-collector/")
	if !ok || version == "" {
		return false
	}
	parts := strings.Split(version, ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, char := range part {
			if char < '0' || char > '9' {
				return false
			}
		}
	}
	return true
}

func isReleasedCoreVersion(value string) bool {
	if len(value) < 2 || value[0] != 'v' {
		return false
	}
	parts := strings.Split(value[1:], ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, char := range part {
			if char < '0' || char > '9' {
				return false
			}
		}
	}
	return true
}

func releaseCollectorBuildID(coreVersion string) string {
	return collectorBuildIDKey + strings.TrimPrefix(coreVersion, "v")
}

func sha256Bytes(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

func hostTargetForCurrentHost() (hostTarget, error) {
	target := hostTarget{OS: runtime.GOOS, Arch: runtime.GOARCH}
	switch target.OS {
	case "darwin", "linux":
	default:
		return hostTarget{}, fmt.Errorf("typescript target %q is not qualified", target.OS)
	}
	switch target.Arch {
	case "arm64", "amd64":
	default:
		return hostTarget{}, fmt.Errorf("typescript target %q is not qualified", target.Arch)
	}
	return target, nil
}
