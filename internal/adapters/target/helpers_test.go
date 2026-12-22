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

	adaptertarget "github.com/soulcodex/valado/internal/adapters/target"
	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

func mustReadTarget(t *testing.T, request adaptertarget.Request) domainpolicy.RepositoryTarget {
	t.Helper()
	got, err := adaptertarget.ReadTarget(t.Context(), request)
	if err != nil {
		t.Fatalf("ReadTarget: %v", err)
	}
	requireSafeTarget(t, got)
	return got
}

func requireSafeTarget(t *testing.T, got domainpolicy.RepositoryTarget) {
	t.Helper()
	provenance := got.ConfigProvenance().String()
	if path.IsAbs(provenance) || strings.Contains(provenance, "\\") {
		t.Fatalf("ConfigProvenance() = %q, want a safe relative slash path", provenance)
	}
}

func requireFailure(t *testing.T, err error, class adaptertarget.FailureClass, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s failure %q, got nil", class, code)
	}
	var failure *adaptertarget.Failure
	if !errors.As(err, &failure) {
		t.Fatalf("error type = %T, want *target.Failure: %v", err, err)
	}
	if failure.Class() != class || failure.Code() != code {
		t.Fatalf("failure = (%s, %q), want (%s, %q)", failure.Class(), failure.Code(), class, code)
	}
	if strings.ContainsRune(failure.Error(), filepath.Separator) {
		t.Fatalf("failure message %q leaks a path separator", failure.Error())
	}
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
