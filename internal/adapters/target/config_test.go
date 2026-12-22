package target_test

import (
	"os"
	"path/filepath"
	"testing"

	adaptertarget "github.com/soulcodex/valado/internal/adapters/target"
)

func TestReadTargetExplicitRootResolvesConfigFromRoot(t *testing.T) {
	root := t.TempDir()
	policyDir := mkdirAll(t, root, "policy")
	writeFile(t, filepath.Join(policyDir, "org.yaml"), "apiVersion: test\n")
	t.Chdir(t.TempDir())

	got := mustReadTarget(t, adaptertarget.Request{Root: root, Config: "policy/org.yaml"})
	requireSamePath(t, got.Root(), root)
	requireSamePath(t, got.Config(), filepath.Join(policyDir, "org.yaml"))
	if provenance := got.ConfigProvenance().String(); provenance != "policy/org.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "policy/org.yaml")
	}

	absoluteInside := filepath.Join(policyDir, "org.yaml")
	got = mustReadTarget(t, adaptertarget.Request{Root: root, Config: absoluteInside})
	requireSamePath(t, got.Config(), absoluteInside)

	outside := filepath.Join(t.TempDir(), "org.yaml")
	writeFile(t, outside, "apiVersion: test\n")
	_, err := adaptertarget.ReadTarget(t.Context(), adaptertarget.Request{Root: root, Config: outside})
	requireFailure(t, err, adaptertarget.ClassIncomplete, "config-outside-root")

	_, err = adaptertarget.ReadTarget(t.Context(), adaptertarget.Request{Root: root, Config: "../org.yaml"})
	requireFailure(t, err, adaptertarget.ClassIncomplete, "config-outside-root")
}

func TestReadTargetRejectsEscapingConfigSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideConfig := filepath.Join(outside, "policy.yaml")
	writeFile(t, outsideConfig, "apiVersion: test\n")
	if err := os.Symlink(outsideConfig, filepath.Join(root, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	_, err := adaptertarget.ReadTarget(t.Context(), adaptertarget.Request{Root: root})
	requireFailure(t, err, adaptertarget.ClassIncomplete, "config-outside-root")
}

func TestReadTargetAcceptsContainedConfigSymlink(t *testing.T) {
	root := t.TempDir()
	policyDir := mkdirAll(t, root, "policy")
	contained := filepath.Join(policyDir, "policy.yaml")
	writeFile(t, contained, "apiVersion: test\n")
	if err := os.Symlink(filepath.Join("policy", "policy.yaml"), filepath.Join(root, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	got := mustReadTarget(t, adaptertarget.Request{Root: root})

	requireSamePath(t, got.Config(), contained)
	if provenance := got.ConfigProvenance().String(); provenance != "policy/policy.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "policy/policy.yaml")
	}
}

func TestReadTargetRejectsMissingConfig(t *testing.T) {
	root := t.TempDir()

	_, err := adaptertarget.ReadTarget(t.Context(), adaptertarget.Request{Root: root})
	requireFailure(t, err, adaptertarget.ClassInvalidPolicy, "config-missing")
}

func TestReadTargetRejectsUnreadableConfig(t *testing.T) {
	root := t.TempDir()
	config := filepath.Join(root, "valado.yaml")
	writeFile(t, config, "apiVersion: test\n")
	if err := os.Chmod(config, 0o000); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(config, 0o600); err != nil {
			t.Errorf("Chmod cleanup: %v", err)
		}
	})
	if file, err := os.Open(config); err == nil {
		if closeErr := file.Close(); closeErr != nil {
			t.Fatalf("Close: %v", closeErr)
		}
		t.Skip("file permissions do not prevent reads in this environment")
	}

	_, err := adaptertarget.ReadTarget(t.Context(), adaptertarget.Request{Root: root})
	requireFailure(t, err, adaptertarget.ClassInvalidPolicy, "config-unreadable")
}

func TestReadTargetRejectsDirectoryConfig(t *testing.T) {
	root := t.TempDir()
	mkdirAll(t, root, "valado.yaml")

	_, err := adaptertarget.ReadTarget(t.Context(), adaptertarget.Request{Root: root})
	requireFailure(t, err, adaptertarget.ClassInvalidPolicy, "config-not-file")
}
