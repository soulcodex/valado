package collector

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestRegularFileSHA256HashesActualBytes(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "artifact")
	data := []byte("collector-bytes")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write artifact: %v", err)
	}
	got, err := RegularFileSHA256(ctx, path)
	if err != nil {
		t.Fatalf("RegularFileSHA256: %v", err)
	}
	sum := sha256.Sum256(data)
	if want := hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("digest = %q, want %q", got, want)
	}
	if _, err := RegularFileSHA256(ctx, t.TempDir()); err == nil {
		t.Fatal("RegularFileSHA256 accepted a directory")
	}
	if _, err := RegularFileSHA256(ctx, filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Fatal("RegularFileSHA256 accepted a missing file")
	}
}

func TestTrustedDirectoryValidatesLocation(t *testing.T) {
	ctx := context.Background()
	directory := t.TempDir()
	got, err := TrustedDirectory(ctx, directory)
	if err != nil || got != directory {
		t.Fatalf("TrustedDirectory = %q, %v", got, err)
	}
	file := filepath.Join(directory, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	rejected := []string{
		"",
		"relative/path",
		directory + string(filepath.Separator),
		file,
		filepath.Join(directory, "missing"),
	}
	for _, path := range rejected {
		if _, err := TrustedDirectory(ctx, path); err == nil {
			t.Fatalf("TrustedDirectory accepted %q", path)
		}
	}
}
