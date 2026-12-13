package typescript

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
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

func trustedDirectory(path string) (string, error) {
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return "", fmt.Errorf("typescript location must be an absolute clean path")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("inspect typescript location: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("typescript location is not a directory")
	}
	return path, nil
}

func fileSHA256(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("inspect typescript executable: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("typescript executable is not a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read typescript executable: %w", err)
	}
	return hex.EncodeToString(sha256Bytes(data)), nil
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
