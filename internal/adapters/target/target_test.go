package target_test

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"github.com/soulcodex/valado/internal/adapters/target"
	"github.com/soulcodex/valado/internal/domain/policy"
)

func TestReadTargetExplicitNestedRootDoesNotWiden(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "repo")
	initGitRepository(t, repo)
	nested := mkdirAll(t, repo, "services", "api")
	writeFile(t, filepath.Join(nested, "valado.yaml"), "apiVersion: test\n")
	t.Setenv("PATH", "")

	got := mustReadTarget(t, target.Request{Root: nested})

	requireSamePath(t, got.Root(), nested)
	requireSamePath(t, got.Config(), filepath.Join(nested, "valado.yaml"))
	if provenance := got.ConfigProvenance().String(); provenance != "valado.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "valado.yaml")
	}
}

func TestReadTargetExplicitRootResolvesConfigFromRoot(t *testing.T) {
	root := t.TempDir()
	policyDir := mkdirAll(t, root, "policy")
	writeFile(t, filepath.Join(policyDir, "org.yaml"), "apiVersion: test\n")
	t.Chdir(t.TempDir())

	got := mustReadTarget(t, target.Request{Root: root, Config: "policy/org.yaml"})
	requireSamePath(t, got.Root(), root)
	requireSamePath(t, got.Config(), filepath.Join(policyDir, "org.yaml"))
	if provenance := got.ConfigProvenance().String(); provenance != "policy/org.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "policy/org.yaml")
	}

	absoluteInside := filepath.Join(policyDir, "org.yaml")
	got = mustReadTarget(t, target.Request{Root: root, Config: absoluteInside})
	requireSamePath(t, got.Config(), absoluteInside)

	outside := filepath.Join(t.TempDir(), "org.yaml")
	writeFile(t, outside, "apiVersion: test\n")
	_, err := target.ReadTarget(t.Context(), target.Request{Root: root, Config: outside})
	requireFailure(t, err, target.ClassIncomplete, "config-outside-root")

	_, err = target.ReadTarget(t.Context(), target.Request{Root: root, Config: "../org.yaml"})
	requireFailure(t, err, target.ClassIncomplete, "config-outside-root")
}

func TestReadTargetOmittedRootDiscoversContainingWorktree(t *testing.T) {
	requireGit(t)
	repo := filepath.Join(t.TempDir(), "repo")
	initGitRepository(t, repo)
	writeFile(t, filepath.Join(repo, "valado.yaml"), "apiVersion: test\n")
	sub := mkdirAll(t, repo, "services", "api")
	t.Chdir(sub)

	got := mustReadTarget(t, target.Request{})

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

	got := mustReadTarget(t, target.Request{Config: "../other/service/policy.yaml"})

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

	got := mustReadTarget(t, target.Request{})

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

	_, err := target.ReadTarget(t.Context(), target.Request{})
	requireFailure(t, err, target.ClassIncomplete, "git-discovery-failed")
}

func TestReadTargetGitMarkerWithoutGitIsIncomplete(t *testing.T) {
	dir := t.TempDir()
	requireNoGitMarkerAbove(t, dir)
	mkdirAll(t, dir, ".git")
	writeFile(t, filepath.Join(dir, "valado.yaml"), "apiVersion: test\n")
	t.Chdir(dir)
	t.Setenv("PATH", "")

	_, err := target.ReadTarget(t.Context(), target.Request{})
	requireFailure(t, err, target.ClassIncomplete, "git-discovery-failed")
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

	got := mustReadTarget(t, target.Request{})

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

	_, err := target.ReadTarget(t.Context(), target.Request{})
	requireFailure(t, err, target.ClassIncomplete, "git-root-outside-start")
}

func TestReadTargetRejectsEscapingConfigSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideConfig := filepath.Join(outside, "policy.yaml")
	writeFile(t, outsideConfig, "apiVersion: test\n")
	if err := os.Symlink(outsideConfig, filepath.Join(root, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	_, err := target.ReadTarget(t.Context(), target.Request{Root: root})
	requireFailure(t, err, target.ClassIncomplete, "config-outside-root")
}

func TestReadTargetAcceptsContainedConfigSymlink(t *testing.T) {
	root := t.TempDir()
	policyDir := mkdirAll(t, root, "policy")
	contained := filepath.Join(policyDir, "policy.yaml")
	writeFile(t, contained, "apiVersion: test\n")
	if err := os.Symlink(filepath.Join("policy", "policy.yaml"), filepath.Join(root, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	got := mustReadTarget(t, target.Request{Root: root})

	requireSamePath(t, got.Config(), contained)
	if provenance := got.ConfigProvenance().String(); provenance != "policy/policy.yaml" {
		t.Fatalf("ConfigProvenance() = %q, want %q", provenance, "policy/policy.yaml")
	}
}

func TestReadTargetRejectsMissingConfig(t *testing.T) {
	root := t.TempDir()

	_, err := target.ReadTarget(t.Context(), target.Request{Root: root})
	requireFailure(t, err, target.ClassInvalidPolicy, "config-missing")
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

	_, err := target.ReadTarget(t.Context(), target.Request{Root: root})
	requireFailure(t, err, target.ClassInvalidPolicy, "config-unreadable")
}

func TestReadTargetRejectsDirectoryConfig(t *testing.T) {
	root := t.TempDir()
	mkdirAll(t, root, "valado.yaml")

	_, err := target.ReadTarget(t.Context(), target.Request{Root: root})
	requireFailure(t, err, target.ClassInvalidPolicy, "config-not-file")
}

func TestCreateTargetAllowsAbsentContainedDestination(t *testing.T) {
	root := t.TempDir()
	mkdirAll(t, root, "policy")

	got, err := target.CreateTarget(t.Context(), target.Request{Root: root, Config: "policy/new.yaml"})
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

	_, err := target.CreateTarget(t.Context(), target.Request{Root: root, Config: "missing/new.yaml"})
	requireFailure(t, err, target.ClassInvalidInvocation, "config-parent-missing")
}

func TestCreateTargetRefusesExistingDestination(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "valado.yaml"), "apiVersion: test\n")

	_, err := target.CreateTarget(t.Context(), target.Request{Root: root})
	requireFailure(t, err, target.ClassInvalidInvocation, "destination-exists")
}

func TestCreateTargetRefusesExistingSymlink(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "real.yaml"), "apiVersion: test\n")
	if err := os.Symlink("real.yaml", filepath.Join(root, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	_, err := target.CreateTarget(t.Context(), target.Request{Root: root})
	requireFailure(t, err, target.ClassInvalidInvocation, "destination-exists")

	danglingRoot := t.TempDir()
	if err := os.Symlink("absent.yaml", filepath.Join(danglingRoot, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}
	_, err = target.CreateTarget(t.Context(), target.Request{Root: danglingRoot})
	requireFailure(t, err, target.ClassInvalidInvocation, "destination-exists")
}

func TestCreateTargetRejectsOutsideDestination(t *testing.T) {
	root := t.TempDir()
	outsideParent := filepath.Join(t.TempDir(), "missing")

	_, err := target.CreateTarget(t.Context(), target.Request{
		Root:   root,
		Config: filepath.Join(outsideParent, "new.yaml"),
	})
	requireFailure(t, err, target.ClassIncomplete, "config-outside-root")
}

func TestCreateTargetRejectsEscapingDestinationSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	outsideConfig := filepath.Join(outside, "policy.yaml")
	writeFile(t, outsideConfig, "apiVersion: test\n")
	if err := os.Symlink(outsideConfig, filepath.Join(root, "valado.yaml")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	_, err := target.CreateTarget(t.Context(), target.Request{Root: root})
	requireFailure(t, err, target.ClassIncomplete, "config-outside-root")
}

func TestCreateTargetRejectsEscapingParentSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "linked")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	_, err := target.CreateTarget(t.Context(), target.Request{Root: root, Config: "linked/new.yaml"})
	requireFailure(t, err, target.ClassIncomplete, "config-parent-outside-root")
}

func TestCreateTargetOmittedRootDiscoversContainingWorktree(t *testing.T) {
	requireGit(t)
	repo := filepath.Join(t.TempDir(), "repo")
	initGitRepository(t, repo)
	sub := mkdirAll(t, repo, "service")
	t.Chdir(sub)

	got, err := target.CreateTarget(t.Context(), target.Request{Config: "valado.yaml"})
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

func mustReadTarget(t *testing.T, request target.Request) policy.RepositoryTarget {
	t.Helper()
	got, err := target.ReadTarget(t.Context(), request)
	if err != nil {
		t.Fatalf("ReadTarget: %v", err)
	}
	requireSafeTarget(t, got)
	return got
}

func requireSafeTarget(t *testing.T, got policy.RepositoryTarget) {
	t.Helper()
	provenance := got.ConfigProvenance().String()
	if path.IsAbs(provenance) || strings.Contains(provenance, "\\") {
		t.Fatalf("ConfigProvenance() = %q, want a safe relative slash path", provenance)
	}
}

func requireFailure(t *testing.T, err error, class target.FailureClass, code string) *target.Failure {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s failure %q, got nil", class, code)
	}
	var failure *target.Failure
	if !errors.As(err, &failure) {
		t.Fatalf("error type = %T, want *target.Failure: %v", err, err)
	}
	if failure.Class() != class || failure.Code() != code {
		t.Fatalf("failure = (%s, %q), want (%s, %q)", failure.Class(), failure.Code(), class, code)
	}
	if strings.ContainsRune(failure.Error(), filepath.Separator) {
		t.Fatalf("failure message %q leaks a path separator", failure.Error())
	}
	return failure
}

func requireSamePath(t *testing.T, got, want string) {
	t.Helper()
	if got != canonicalPath(t, want) {
		t.Fatalf("path = %q, want canonical %q", got, canonicalPath(t, want))
	}
}

func canonicalPath(t *testing.T, value string) string {
	t.Helper()
	absolute, err := filepath.Abs(value)
	if err != nil {
		t.Fatalf("Abs(%q): %v", value, err)
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if errors.Is(err, fs.ErrNotExist) {
		parent, parentErr := filepath.EvalSymlinks(filepath.Dir(absolute))
		if parentErr != nil {
			t.Fatalf("EvalSymlinks(%q): %v", value, parentErr)
		}
		return filepath.ToSlash(filepath.Join(parent, filepath.Base(absolute)))
	}
	if err != nil {
		t.Fatalf("EvalSymlinks(%q): %v", value, err)
	}
	return filepath.ToSlash(filepath.Clean(resolved))
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q): %v", name, err)
	}
}

func mkdirAll(t *testing.T, parts ...string) string {
	t.Helper()
	dir := filepath.Join(parts...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", dir, err)
	}
	return dir
}

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not installed")
	}
}

func initGitRepository(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll(%q): %v", dir, err)
	}
	runGit(t, filepath.Dir(dir), "init", "--quiet", dir)
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
}

func requireNoGitMarkerAbove(t *testing.T, start string) {
	t.Helper()
	for current := start; ; current = filepath.Dir(current) {
		if _, err := os.Lstat(filepath.Join(current, ".git")); err == nil {
			t.Skipf("temporary directory is inside Git worktree %q", current)
		}
		parent := filepath.Dir(current)
		if parent == current {
			return
		}
	}
}
