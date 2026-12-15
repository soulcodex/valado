package collector

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
)

// TrustedDirectory verifies an absolute clean directory location.
func TrustedDirectory(ctx context.Context, path string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if path == "" || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return "", fmt.Errorf("location must be an absolute clean path")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("inspect location: %w", err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("location is not a directory")
	}
	return path, nil
}

// RegularFileSHA256 hashes the actual bytes of one regular file.
func RegularFileSHA256(ctx context.Context, path string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("inspect collector artifact: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("collector artifact is not a regular file")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read collector artifact: %w", err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
