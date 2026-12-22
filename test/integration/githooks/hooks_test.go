package githooks_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	adaptergithooks "github.com/soulcodex/valado/internal/adapters/hooks/git"
	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
	applicationlocalhooks "github.com/soulcodex/valado/internal/application/localhooks"
)

type repository struct {
	root string
	base string
}

func newRepository(t *testing.T) repository {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	root := t.TempDir()
	gitRun(t, root, "init", "-q", "-b", "main")
	gitRun(t, root, "config", "user.email", "hooks@example.com")
	gitRun(t, root, "config", "user.name", "Hooks Test")
	write(t, filepath.Join(root, "valado.yaml"), "apiVersion: test\n")
	gitRun(t, root, "add", "-A")
	gitRun(t, root, "commit", "-q", "-m", "base")
	return repository{root: root, base: gitRun(t, root, "rev-parse", "HEAD")}
}

func gitRun(t *testing.T, root string, args ...string) string {
	t.Helper()
	command := exec.CommandContext(t.Context(), "git", args...)
	command.Dir = root
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	require.NoError(t, command.Run(), "git %v: %s", args, stderr.String())
	return strings.TrimSpace(stdout.String())
}

func write(t *testing.T, name, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(name), 0o755))
	require.NoError(t, os.WriteFile(name, []byte(content), 0o600))
}

func testReceipt(t *testing.T, base string) applicationlocalhooks.Receipt {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)
	resolved, err := filepath.EvalSymlinks(executable)
	require.NoError(t, err)
	receipt, err := applicationlocalhooks.NewReceipt(
		resolved, base, "valado.yaml", nil,
		applicationchangeguard.NewGoExpectedContext(applicationchangeguard.GoContext{
			GoVersion: "go1.27.4", GOOS: "darwin", GOARCH: "arm64", CGO: true,
		}),
	)
	require.NoError(t, err)
	return receipt
}

func discover(t *testing.T, root string) applicationlocalhooks.Layout {
	t.Helper()
	layout, err := adaptergithooks.Hooks{}.Discover(t.Context(), root)
	require.NoError(t, err)
	return layout
}

func TestDiscoverShouldResolveEffectiveNativeContext(t *testing.T) {
	repo := newRepository(t)
	layout := discover(t, repo.root)
	require.Equal(t, canonical(t, repo.root), layout.Root)
	require.True(t, layout.DefaultHooks)
	require.False(t, layout.HooksPathConfigured)
	require.False(t, layout.ConfiguredPreCommit)
	require.Equal(t, "directory", layout.HooksDirectoryKind)
	require.Equal(t, "absent", layout.PreCommitKind)

	sentinel := filepath.Join(t.TempDir(), "sentinel")
	hook := filepath.Join(layout.HooksDirectory, "pre-commit")
	write(t, hook, "#!/bin/sh\n: > "+sentinel+"\n")
	require.NoError(t, os.Chmod(hook, 0o755))
	layout = discover(t, repo.root)
	require.Equal(t, "file", layout.PreCommitKind)
	_, err := os.Stat(sentinel)
	require.True(t, errors.Is(err, os.ErrNotExist), "discovery must not execute user hooks")

	require.NoError(t, os.Remove(hook))
	require.NoError(t, os.Mkdir(hook, 0o755))
	layout = discover(t, repo.root)
	require.Equal(t, "directory", layout.PreCommitKind)
	require.NoError(t, os.Remove(hook))
	require.NoError(t, os.Symlink("missing-hook", hook))
	layout = discover(t, repo.root)
	require.Equal(t, "symlink", layout.PreCommitKind)
}

func TestDiscoverShouldReportConfiguredAndCustomHookPathsUnsupported(t *testing.T) {
	repo := newRepository(t)
	gitRun(t, repo.root, "config", "core.hooksPath", ".githooks")
	layout := discover(t, repo.root)
	require.True(t, layout.HooksPathConfigured)
	require.False(t, layout.DefaultHooks)

	gitRun(t, repo.root, "config", "--unset", "core.hooksPath")
	gitRun(t, repo.root, "config", "hook.managed.command", "true")
	gitRun(t, repo.root, "config", "hook.managed.event", "pre-commit")
	layout = discover(t, repo.root)
	require.False(t, layout.HooksPathConfigured)
	require.True(t, layout.ConfiguredPreCommit)
}

func TestDiscoverShouldNotExecuteFsmonitor(t *testing.T) {
	repo := newRepository(t)
	sentinel := filepath.Join(t.TempDir(), "fsmonitor-sentinel")
	command := filepath.Join(t.TempDir(), "fsmonitor.sh")
	write(t, command, "#!/bin/sh\n: > "+sentinel+"\n")
	require.NoError(t, os.Chmod(command, 0o755))
	gitRun(t, repo.root, "config", "core.fsmonitor", command)
	layout := discover(t, repo.root)
	require.True(t, layout.DefaultHooks)
	_, err := os.Stat(sentinel)
	require.True(t, errors.Is(err, os.ErrNotExist), "discovery must not execute fsmonitor")
}

func TestDiscoverShouldUseSharedHooksForLinkedWorktree(t *testing.T) {
	repo := newRepository(t)
	linked := filepath.Join(t.TempDir(), "linked")
	gitRun(t, repo.root, "worktree", "add", "-q", "-b", "feature", linked)
	layout := discover(t, linked)
	require.Equal(t, canonical(t, linked), layout.Root)
	require.Equal(t, "directory", layout.HooksDirectoryKind)
	common := gitRun(t, linked, "rev-parse", "--path-format=absolute", "--git-common-dir")
	require.Equal(t, filepath.Join(canonical(t, common), "hooks"), layout.HooksDirectory)
}

func TestInstallShouldBeIdempotentAndRemoveShouldPreserveUnrelatedHooks(t *testing.T) {
	repo := newRepository(t)
	layout := discover(t, repo.root)
	receipt := testReceipt(t, repo.base)
	unrelated := filepath.Join(layout.HooksDirectory, "post-commit")
	write(t, unrelated, "keep\n")

	wrote, err := adaptergithooks.Hooks{}.Install(t.Context(), layout, receipt)
	require.NoError(t, err)
	require.True(t, wrote)
	receiptPath := filepath.Join(layout.HooksDirectory, "valado-pre-commit.json")
	launcherPath := filepath.Join(layout.HooksDirectory, "pre-commit")
	receiptBytes, err := os.ReadFile(receiptPath)
	require.NoError(t, err)
	launcherBytes, err := os.ReadFile(launcherPath)
	require.NoError(t, err)
	receiptInfo, err := os.Stat(receiptPath)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), receiptInfo.Mode().Perm())
	launcherInfo, err := os.Stat(launcherPath)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o755), launcherInfo.Mode().Perm())
	require.Contains(t, string(launcherBytes), "hooks check --receipt-sha256")
	require.Contains(t, string(launcherBytes), "valado-managed-hook/v1")

	installation, err := adaptergithooks.Hooks{}.Inspect(t.Context(), layout)
	require.NoError(t, err)
	require.Equal(t, applicationlocalhooks.InstallationOwned, installation.State)
	require.True(t, installation.Receipt.Equal(receipt))
	require.Len(t, installation.Digest, 64)

	wrote, err = adaptergithooks.Hooks{}.Install(t.Context(), layout, receipt)
	require.NoError(t, err)
	require.False(t, wrote)
	after, err := os.ReadFile(receiptPath)
	require.NoError(t, err)
	require.Equal(t, receiptBytes, after)
	after, err = os.ReadFile(launcherPath)
	require.NoError(t, err)
	require.Equal(t, launcherBytes, after)

	changed := testReceipt(t, strings.Repeat("a", 40))
	_, err = adaptergithooks.Hooks{}.Install(t.Context(), layout, changed)
	require.ErrorIs(t, err, applicationlocalhooks.ErrInstallationChanged)

	removed, err := adaptergithooks.Hooks{}.Remove(t.Context(), layout, receipt)
	require.NoError(t, err)
	require.True(t, removed)
	_, err = os.Lstat(receiptPath)
	require.True(t, errors.Is(err, os.ErrNotExist))
	_, err = os.Lstat(launcherPath)
	require.True(t, errors.Is(err, os.ErrNotExist))
	_, err = os.Stat(unrelated)
	require.NoError(t, err, "unrelated hooks must be preserved")
	removed, err = adaptergithooks.Hooks{}.Remove(t.Context(), layout, receipt)
	require.NoError(t, err)
	require.False(t, removed)
}

func canonical(t *testing.T, value string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(value)
	require.NoError(t, err)
	return filepath.Clean(resolved)
}
