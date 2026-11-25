package goadapter

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEmptyRepositoryRejectsRootReplacedByOutsideSymlink(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "valado.yaml"), []byte("apiVersion: test\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Rename(root, filepath.Join(base, "repo-original")); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	outside := filepath.Join(base, "outside")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.Symlink(outside, root); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	empty, err := emptyRepository(t.Context(), root, "valado.yaml")
	if err == nil || empty {
		t.Fatalf("emptyRepository = (%v, %v), want a containment error", empty, err)
	}
}

func TestEmptyDirectoryRejectsChildReplacementBetweenInspectionAndOpen(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	child := filepath.Join(root, "child")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(child, "source.ts"), []byte("export const value = 1;\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	parent, err := os.OpenRoot(root)
	if err != nil {
		t.Fatalf("OpenRoot: %v", err)
	}
	t.Cleanup(func() {
		if err := parent.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	info, err := parent.Lstat("child")
	if err != nil {
		t.Fatalf("Lstat: %v", err)
	}
	if err := os.Rename(child, filepath.Join(root, "child-original")); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}

	opened, err := openVerifiedDirectory(parent, "child", info)
	if opened != nil {
		if closeErr := opened.Close(); closeErr != nil {
			t.Errorf("Close: %v", closeErr)
		}
	}
	if !errors.Is(err, errDirectoryReplaced) {
		t.Fatalf("openVerifiedDirectory error = %v, want replacement rejection", err)
	}
}

func TestEmptyDirectoryReadsPinnedParentAfterPathReplacement(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "root")
	content := filepath.Join(root, "content")
	if err := os.MkdirAll(content, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(content, "source.ts"), []byte("export const value = 1;\n"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	rootHandle, err := os.OpenRoot(root)
	if err != nil {
		t.Fatalf("OpenRoot: %v", err)
	}
	t.Cleanup(func() {
		if err := rootHandle.Close(); err != nil {
			t.Errorf("Close root: %v", err)
		}
	})
	parent, err := rootHandle.OpenRoot("content")
	if err != nil {
		t.Fatalf("OpenRoot(content): %v", err)
	}
	t.Cleanup(func() {
		if err := parent.Close(); err != nil {
			t.Errorf("Close parent: %v", err)
		}
	})

	if err := os.Rename(root, filepath.Join(base, "root-original")); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(filepath.Join(outside, "content"), 0o755); err != nil {
		t.Fatalf("MkdirAll outside: %v", err)
	}
	if err := os.Symlink(outside, root); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	empty, err := emptyDirectory(t.Context(), parent, "content", "valado.yaml")
	if err != nil {
		t.Fatalf("emptyDirectory: %v", err)
	}
	if empty {
		t.Fatal("emptyDirectory followed the replaced repository path and reported empty")
	}
}
