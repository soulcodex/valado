package collector

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"
)

const testReadLimit = 64 * 1024

func writeContainedFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("create directory: %v", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
}

func TestContainedReadEnforcesLimitOnActualBytes(t *testing.T) {
	root := t.TempDir()
	writeContainedFile(t, filepath.Join(root, "data.txt"), []byte("12345"))
	ctx := context.Background()
	tree, err := OpenContainedRoot(ctx, root)
	if err != nil {
		t.Fatalf("open contained root: %v", err)
	}
	if _, err := tree.ReadFile(ctx, "data.txt", 4); err == nil {
		t.Fatal("ReadFile accepted bytes beyond the admitted limit")
	}
	if _, err := tree.ReadFile(ctx, ".", 4); err == nil {
		t.Fatal("ReadFile accepted a non-regular input")
	}
	data, err := tree.ReadFile(ctx, "data.txt", 5)
	if err != nil || string(data) != "12345" {
		t.Fatalf("ReadFile within the limit = %q, %v", data, err)
	}
	if err := tree.Close(); err != nil {
		t.Fatalf("close contained root: %v", err)
	}
}

func TestContainedContentThroughAbsoluteLink(t *testing.T) {
	root := t.TempDir()
	writeContainedFile(t, filepath.Join(root, "packages", "lib", "index.ts"), []byte("export const lib = 1;\n"))
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatalf("canonicalize root: %v", err)
	}
	if err := os.Symlink(filepath.Join(canonical, "packages", "lib"), filepath.Join(root, "absolute-link")); err != nil {
		t.Fatalf("create absolute link: %v", err)
	}
	ctx := context.Background()
	tree, err := OpenContainedRoot(ctx, root)
	if err != nil {
		t.Fatalf("open contained root: %v", err)
	}
	data, err := tree.ReadFile(ctx, "absolute-link/index.ts", testReadLimit)
	if err != nil || string(data) != "export const lib = 1;\n" {
		t.Fatalf("read through absolute link = %q, %v", data, err)
	}
	entries, err := tree.ReadDirectory(ctx, "absolute-link")
	if err != nil || len(entries) != 1 || entries[0].Name != "index.ts" || entries[0].Kind != EntryFile {
		t.Fatalf("directory through absolute link = %v, %v", entries, err)
	}
	if err := tree.Close(); err != nil {
		t.Fatalf("close contained root: %v", err)
	}
}

func TestContainedRootObservesNeutralKindsAndNFC(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatalf("create directory: %v", err)
	}
	writeContainedFile(t, filepath.Join(root, "file.txt"), []byte("x"))
	if err := os.Symlink("file.txt", filepath.Join(root, "link")); err != nil {
		t.Fatalf("create link: %v", err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "pipe"), 0o600); err != nil {
		t.Fatalf("create fifo: %v", err)
	}
	writeContainedFile(t, filepath.Join(root, "e\u0301.txt"), []byte("x"))
	ctx := context.Background()
	tree, err := OpenContainedRoot(ctx, root)
	if err != nil {
		t.Fatalf("open contained root: %v", err)
	}
	entries, err := tree.ReadDirectory(ctx, ".")
	if err != nil {
		t.Fatalf("read directory: %v", err)
	}
	want := []DirectoryEntry{
		{Name: "dir", Kind: EntryDirectory},
		{Name: "file.txt", Kind: EntryFile},
		{Name: "link", Kind: EntrySymlink},
		{Name: "pipe", Kind: EntryOther},
		{Name: "\u00e9.txt", Kind: EntryFile},
	}
	if !slices.Equal(entries, want) {
		t.Fatalf("directory entries = %v, want %v", entries, want)
	}
	if err := tree.Close(); err != nil {
		t.Fatalf("close contained root: %v", err)
	}
}

func TestContainedRootRefusesEscapingReadAndLink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeContainedFile(t, filepath.Join(outside, "secret.txt"), []byte("secret"))
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "escape-file")); err != nil {
		t.Fatalf("create escaping file link: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.txt"), filepath.Join(root, "escape-target")); err != nil {
		t.Fatalf("create escaping target link: %v", err)
	}
	ctx := context.Background()
	tree, err := OpenContainedRoot(ctx, root)
	if err != nil {
		t.Fatalf("open contained root: %v", err)
	}
	if data, err := tree.ReadFile(ctx, "escape-file", testReadLimit); err == nil {
		t.Fatalf("ReadFile read outside the root: %q", data)
	}
	if target, err := tree.LinkTarget(ctx, "escape-target"); err == nil {
		t.Fatalf("LinkTarget accepted an escaping target: %q", target)
	}
	if err := tree.Close(); err != nil {
		t.Fatalf("close contained root: %v", err)
	}
}
