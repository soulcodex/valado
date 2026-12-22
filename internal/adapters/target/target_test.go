package target_test

import (
	"path/filepath"
	"testing"

	adaptertarget "github.com/soulcodex/valado/internal/adapters/target"
)

func TestReadTargetExplicitNestedRootDoesNotWiden(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "repo")
	initGitRepository(t, repo)
	nested := mkdirAll(t, repo, "services", "api")
	writeFile(t, filepath.Join(nested, "valado.yaml"), "apiVersion: test\n")
	t.Setenv("PATH", "")

	got := mustReadTarget(t, adaptertarget.Request{Root: nested})

	requireSamePath(t, got.Root(), nested)
	requireSamePath(t, got.Config(), filepath.Join(nested, "valado.yaml"))
	if provenance := got.ConfigProvenance().String(); provenance != "valado.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "valado.yaml")
	}
}

func TestReadTargetOmittedRootDiscoversContainingWorktree(t *testing.T) {
	requireGit(t)
	repo := filepath.Join(t.TempDir(), "repo")
	initGitRepository(t, repo)
	writeFile(t, filepath.Join(repo, "valado.yaml"), "apiVersion: test\n")
	sub := mkdirAll(t, repo, "services", "api")
	t.Chdir(sub)

	got := mustReadTarget(t, adaptertarget.Request{})

	requireSamePath(t, got.Root(), repo)
	requireSamePath(t, got.Config(), filepath.Join(repo, "valado.yaml"))
	if provenance := got.ConfigProvenance().String(); provenance != "valado.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "valado.yaml")
	}
}

func TestReadTargetOmittedRootUsesConfigParentAsDiscoveryStart(t *testing.T) {
	requireGit(t)
	base := t.TempDir()
	working := filepath.Join(base, "working")
	other := filepath.Join(base, "other")
	initGitRepository(t, working)
	initGitRepository(t, other)
	service := mkdirAll(t, other, "service")
	writeFile(t, filepath.Join(service, "policy.yaml"), "apiVersion: test\n")
	t.Chdir(working)

	got := mustReadTarget(t, adaptertarget.Request{Config: "../other/service/policy.yaml"})

	requireSamePath(t, got.Root(), other)
	requireSamePath(t, got.Config(), filepath.Join(service, "policy.yaml"))
	if provenance := got.ConfigProvenance().String(); provenance != "service/policy.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "service/policy.yaml")
	}
}

func TestReadTargetOmittedRootFallsBackOnlyToStart(t *testing.T) {
	dir := t.TempDir()
	sub := mkdirAll(t, dir, "workspace")
	writeFile(t, filepath.Join(sub, "valado.yaml"), "apiVersion: test\n")
	requireNoGitMarkerAbove(t, sub)
	t.Chdir(sub)

	got := mustReadTarget(t, adaptertarget.Request{})

	requireSamePath(t, got.Root(), sub)
	requireSamePath(t, got.Config(), filepath.Join(sub, "valado.yaml"))
	if provenance := got.ConfigProvenance().String(); provenance != "valado.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "valado.yaml")
	}
}

func TestReadTargetGitMarkerWithFailedDiscoveryIsIncomplete(t *testing.T) {
	dir := t.TempDir()
	requireNoGitMarkerAbove(t, dir)
	mkdirAll(t, dir, ".git")
	writeFile(t, filepath.Join(dir, "valado.yaml"), "apiVersion: test\n")
	t.Chdir(dir)

	_, err := adaptertarget.ReadTarget(t.Context(), adaptertarget.Request{})
	requireFailure(t, err, adaptertarget.ClassIncomplete, "git-discovery-failed")
}

func TestReadTargetGitMarkerWithoutGitIsIncomplete(t *testing.T) {
	dir := t.TempDir()
	requireNoGitMarkerAbove(t, dir)
	mkdirAll(t, dir, ".git")
	writeFile(t, filepath.Join(dir, "valado.yaml"), "apiVersion: test\n")
	t.Chdir(dir)
	t.Setenv("PATH", "")

	_, err := adaptertarget.ReadTarget(t.Context(), adaptertarget.Request{})
	requireFailure(t, err, adaptertarget.ClassIncomplete, "git-discovery-failed")
}

func TestReadTargetClearsInheritedGitDiscoveryContext(t *testing.T) {
	requireGit(t)
	base := t.TempDir()
	actual := filepath.Join(base, "actual")
	other := filepath.Join(base, "other")
	initGitRepository(t, actual)
	initGitRepository(t, other)
	writeFile(t, filepath.Join(actual, "valado.yaml"), "apiVersion: test\n")
	sub := mkdirAll(t, actual, "sub")
	t.Setenv("GIT_DIR", filepath.Join(other, ".git"))
	t.Setenv("GIT_WORK_TREE", other)
	t.Chdir(sub)

	got := mustReadTarget(t, adaptertarget.Request{})

	requireSamePath(t, got.Root(), actual)
	requireSamePath(t, got.Config(), filepath.Join(actual, "valado.yaml"))
}

func TestReadTargetRejectsNonContainingGitRoot(t *testing.T) {
	requireGit(t)
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	sibling := filepath.Join(base, "sibling")
	initGitRepository(t, repo)
	mkdirAll(t, sibling)
	runGit(t, repo, "config", "core.worktree", sibling)
	sub := mkdirAll(t, repo, "sub")
	writeFile(t, filepath.Join(sub, "valado.yaml"), "apiVersion: test\n")
	t.Chdir(sub)

	_, err := adaptertarget.ReadTarget(t.Context(), adaptertarget.Request{})
	requireFailure(t, err, adaptertarget.ClassIncomplete, "git-root-outside-start")
}
