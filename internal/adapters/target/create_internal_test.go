package target

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteExclusiveRejectsRepositoryRootReplacedByOutsideSymlink(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	if err := os.MkdirAll(filepath.Join(root, "policy"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	resolved, err := CreateTarget(t.Context(), Request{Root: root, Config: "policy/valado.yaml"})
	if err != nil {
		t.Fatalf("CreateTarget: %v", err)
	}

	if err := os.Rename(root, filepath.Join(base, "repo-original")); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(filepath.Join(outside, "policy"), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.Symlink(outside, root); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	err = writeExclusive(t.Context(), resolved, []byte("content"))
	var failure *Failure
	if !errors.As(err, &failure) || failure.Class() != ClassIncomplete ||
		failure.Code() != "root-unresolvable" {
		t.Fatalf("writeExclusive error = %v, want root-unresolvable incomplete failure", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "valado.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("writeExclusive escaped to the replacement root: %v", err)
	}
}

func TestWriteExclusiveRejectsParentReplacedByOutsideSymlink(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	policyDirectory := filepath.Join(root, "policy")
	if err := os.MkdirAll(policyDirectory, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	resolved, err := CreateTarget(t.Context(), Request{Root: root, Config: "policy/valado.yaml"})
	if err != nil {
		t.Fatalf("CreateTarget: %v", err)
	}

	if err := os.Remove(policyDirectory); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	outside := filepath.Join(base, "outside")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.Symlink(outside, policyDirectory); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	err = writeExclusive(t.Context(), resolved, []byte("content"))
	var failure *Failure
	if !errors.As(err, &failure) || failure.Class() != ClassIncomplete ||
		failure.Code() != "config-parent-unresolvable" {
		t.Fatalf("writeExclusive error = %v, want config-parent-unresolvable", err)
	}
	if _, err := os.Stat(filepath.Join(outside, "valado.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("writeExclusive escaped through the replacement parent: %v", err)
	}
}

func TestCreateFileRefusesExistingFileWithoutDeletingIt(t *testing.T) {
	root := t.TempDir()
	destination := filepath.Join(root, "valado.yaml")
	if err := os.WriteFile(destination, []byte("replacement"), 0o600); err != nil {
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

	err = createFile(t.Context(), parent, "valado.yaml", []byte("starter"))
	var failure *Failure
	if !errors.As(err, &failure) || failure.Class() != ClassInvalidInvocation ||
		failure.Code() != "destination-exists" {
		t.Fatalf("createFile error = %v, want destination-exists", err)
	}
	data, err := os.ReadFile(destination)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "replacement" {
		t.Fatalf("existing destination content = %q, want preserved", data)
	}
}

func TestCreateFileUsesPinnedParentAfterPathReplacement(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "repo")
	policyDirectory := filepath.Join(root, "policy")
	if err := os.MkdirAll(policyDirectory, 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	rootHandle, err := openTargetRoot(root)
	if err != nil {
		t.Fatalf("openTargetRoot: %v", err)
	}
	t.Cleanup(func() {
		if err := rootHandle.Close(); err != nil {
			t.Errorf("Close root: %v", err)
		}
	})
	parent, err := rootHandle.OpenRoot("policy")
	if err != nil {
		t.Fatalf("OpenRoot(policy): %v", err)
	}
	t.Cleanup(func() {
		if err := parent.Close(); err != nil {
			t.Errorf("Close parent: %v", err)
		}
	})

	if err := os.Rename(policyDirectory, filepath.Join(root, "policy-original")); err != nil {
		t.Fatalf("Rename: %v", err)
	}
	outside := filepath.Join(base, "outside")
	if err := os.Mkdir(outside, 0o755); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := os.Symlink(outside, policyDirectory); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	if err := createFile(t.Context(), parent, "valado.yaml", []byte("content")); err != nil {
		t.Fatalf("createFile: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "policy-original", "valado.yaml"))
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(data) != "content" {
		t.Fatalf("pinned parent content = %q, want %q", data, "content")
	}
	if _, err := os.Stat(filepath.Join(outside, "valado.yaml")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("createFile escaped through the replacement parent: %v", err)
	}
}

func TestOpenVerifiedDirectoryRejectsReplacementBetweenInspectionAndOpen(t *testing.T) {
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
