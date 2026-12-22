package target_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	adaptertarget "github.com/soulcodex/valado/internal/adapters/target"
)

func TestCreateTargetAllowsAbsentContainedDestination(t *testing.T) {
	root := t.TempDir()
	mkdirAll(t, root, "policy")

	got, err := adaptertarget.CreateTarget(t.Context(), adaptertarget.Request{Root: root, Config: "policy/new.yaml"})
	if err != nil {
		t.Fatalf("CreateTarget: %v", err)
	}
	requireSafeTarget(t, got)
	requireSamePath(t, got.Root(), root)
	requireSamePath(t, got.Config(), filepath.Join(root, "policy", "new.yaml"))
	if provenance := got.ConfigProvenance().String(); provenance != "policy/new.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "policy/new.yaml")
	}
	if _, err := os.Lstat(got.Config()); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Lstat(%q) error = %v, want not-exist", got.Config(), err)
	}
}

func TestCreateTargetRejectsMissingParent(t *testing.T) {
	root := t.TempDir()

	_, err := adaptertarget.CreateTarget(t.Context(), adaptertarget.Request{Root: root, Config: "missing/new.yaml"})
	requireFailure(t, err, adaptertarget.ClassInvalidInvocation, "config-parent-missing")
}

func TestCreateTargetRefusesExistingDestination(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "valado.yaml"), "apiVersion: test\n")

	_, err := adaptertarget.CreateTarget(t.Context(), adaptertarget.Request{Root: root})
	requireFailure(t, err, adaptertarget.ClassInvalidInvocation, "destination-exists")
}

func TestCreateTargetRefusesExistingSymlink(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "real.yaml"), "apiVersion: test\n")
	if err := os.Symlink("real.yaml", filepath.Join(root, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	_, err := adaptertarget.CreateTarget(t.Context(), adaptertarget.Request{Root: root})
	requireFailure(t, err, adaptertarget.ClassInvalidInvocation, "destination-exists")

	danglingRoot := t.TempDir()
	if err := os.Symlink("absent.yaml", filepath.Join(danglingRoot, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}
	_, err = adaptertarget.CreateTarget(t.Context(), adaptertarget.Request{Root: danglingRoot})
	requireFailure(t, err, adaptertarget.ClassInvalidInvocation, "destination-exists")
}

func TestCreateTargetRejectsOutsideDestination(t *testing.T) {
	root := t.TempDir()
	outsideParent := filepath.Join(t.TempDir(), "missing")

	_, err := adaptertarget.CreateTarget(t.Context(), adaptertarget.Request{
		Root:   root,
		Config: filepath.Join(outsideParent, "new.yaml"),
	})
	requireFailure(t, err, adaptertarget.ClassIncomplete, "config-outside-root")
}

func TestCreateTargetRejectsEscapingDestinationSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideConfig := filepath.Join(outside, "policy.yaml")
	writeFile(t, outsideConfig, "apiVersion: test\n")
	if err := os.Symlink(outsideConfig, filepath.Join(root, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	_, err := adaptertarget.CreateTarget(t.Context(), adaptertarget.Request{Root: root})
	requireFailure(t, err, adaptertarget.ClassIncomplete, "config-outside-root")
}

func TestCreateTargetRejectsEscapingParentSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	_, err := adaptertarget.CreateTarget(t.Context(), adaptertarget.Request{Root: root, Config: "linked/new.yaml"})
	requireFailure(t, err, adaptertarget.ClassIncomplete, "config-parent-outside-root")
}

func TestCreateTargetOmittedRootDiscoversContainingWorktree(t *testing.T) {
	requireGit(t)
	repo := filepath.Join(t.TempDir(), "repo")
	initGitRepository(t, repo)
	sub := mkdirAll(t, repo, "service")
	t.Chdir(sub)

	got, err := adaptertarget.CreateTarget(t.Context(), adaptertarget.Request{Config: "valado.yaml"})
	if err != nil {
		t.Fatalf("CreateTarget: %v", err)
	}
	requireSafeTarget(t, got)
	requireSamePath(t, got.Root(), repo)
	requireSamePath(t, got.Config(), filepath.Join(sub, "valado.yaml"))
	if provenance := got.ConfigProvenance().String(); provenance != "service/valado.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "service/valado.yaml")
	}
}
