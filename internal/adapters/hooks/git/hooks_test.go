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

	"github.com/soulcodex/valado/internal/adapters/hooks/git"
	"github.com/soulcodex/valado/internal/application/changeguard"
	"github.com/soulcodex/valado/internal/application/localhooks"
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

func testReceipt(t *testing.T, base string) localhooks.Receipt {
	t.Helper()
	executable, err := os.Executable()
	require.NoError(t, err)
	resolved, err := filepath.EvalSymlinks(executable)
	require.NoError(t, err)
	receipt, err := localhooks.NewReceipt(
		resolved, base, "valado.yaml", nil,
		changeguard.NewGoExpectedContext(changeguard.GoContext{
			GoVersion: "go1.27.4", GOOS: "darwin", GOARCH: "arm64", CGO: true,
		}),
	)
	require.NoError(t, err)
	return receipt
}

func discover(t *testing.T, root string) localhooks.Layout {
	t.Helper()
	layout, err := githooks.Hooks{}.Discover(t.Context(), root)
	require.NoError(t, err)
	return layout
}

func TestDiscoverEffectiveNativeContext(t *testing.T) {
	repo := newRepository(t)
	layout := discover(t, repo.root)
	require.Equal(t, canonical(t, repo.root), layout.Root)
	require.True(t, layout.DefaultHooks)
	require.False(t, layout.HooksPathConfigured)
	require.False(t, layout.ConfiguredPreCommit)
	require.Equal(t, "directory", layout.HooksDirectoryKind)
	require.Equal(t, "absent", layout.PreCommitKind)
	require.True(t, installable(layout))

	sentinel := filepath.Join(t.TempDir(), "sentinel")
	hook := filepath.Join(layout.HooksDirectory, "pre-commit")
	write(t, hook, "#!/bin/sh\n: > "+sentinel+"\n")
	require.NoError(t, os.Chmod(hook, 0o755))
	layout = discover(t, repo.root)
	require.Equal(t, "file", layout.PreCommitKind)
	require.False(t, installable(layout))
	_, err := os.Stat(sentinel)
	require.True(t, errors.Is(err, os.ErrNotExist), "discovery must not execute user hooks")

	require.NoError(t, os.Remove(hook))
	require.NoError(t, os.Mkdir(hook, 0o755))
	layout = discover(t, repo.root)
	require.Equal(t, "directory", layout.PreCommitKind)
	require.False(t, installable(layout))
	require.NoError(t, os.Remove(hook))
	require.NoError(t, os.Symlink("missing-hook", hook))
	layout = discover(t, repo.root)
	require.Equal(t, "symlink", layout.PreCommitKind)
	require.False(t, installable(layout))
}

func TestDiscoverConfiguredAndCustomHookPathsAreUnsupported(t *testing.T) {
	repo := newRepository(t)
	gitRun(t, repo.root, "config", "core.hooksPath", ".githooks")
	layout := discover(t, repo.root)
	require.True(t, layout.HooksPathConfigured)
	require.False(t, layout.DefaultHooks)
	require.False(t, installable(layout))

	gitRun(t, repo.root, "config", "--unset", "core.hooksPath")
	gitRun(t, repo.root, "config", "hook.managed.command", "true")
	gitRun(t, repo.root, "config", "hook.managed.event", "pre-commit")
	layout = discover(t, repo.root)
	require.False(t, layout.HooksPathConfigured)
	require.True(t, layout.ConfiguredPreCommit)
	require.False(t, installable(layout))
}

func TestDiscoverDoesNotExecuteFsmonitor(t *testing.T) {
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

func TestDiscoverLinkedWorktreeUsesSharedHooks(t *testing.T) {
	repo := newRepository(t)
	linked := filepath.Join(t.TempDir(), "linked")
	gitRun(t, repo.root, "worktree", "add", "-q", "-b", "feature", linked)
	layout := discover(t, linked)
	require.Equal(t, canonical(t, linked), layout.Root)
	require.Equal(t, "directory", layout.HooksDirectoryKind)
	common := gitRun(t, linked, "rev-parse", "--path-format=absolute", "--git-common-dir")
	require.Equal(t, filepath.Join(canonical(t, common), "hooks"), layout.HooksDirectory)
}

func TestInstallInspectIdempotenceAndRemove(t *testing.T) {
	repo := newRepository(t)
	layout := discover(t, repo.root)
	receipt := testReceipt(t, repo.base)
	unrelated := filepath.Join(layout.HooksDirectory, "post-commit")
	write(t, unrelated, "keep\n")

	wrote, err := githooks.Hooks{}.Install(t.Context(), layout, receipt)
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

	installation, err := githooks.Hooks{}.Inspect(t.Context(), layout)
	require.NoError(t, err)
	require.Equal(t, localhooks.InstallationOwned, installation.State)
	require.True(t, installation.Receipt.Equal(receipt))
	require.Len(t, installation.Digest, 64)

	wrote, err = githooks.Hooks{}.Install(t.Context(), layout, receipt)
	require.NoError(t, err)
	require.False(t, wrote)
	after, err := os.ReadFile(receiptPath)
	require.NoError(t, err)
	require.Equal(t, receiptBytes, after)
	after, err = os.ReadFile(launcherPath)
	require.NoError(t, err)
	require.Equal(t, launcherBytes, after)

	changed := testReceipt(t, strings.Repeat("a", 40))
	_, err = githooks.Hooks{}.Install(t.Context(), layout, changed)
	require.ErrorIs(t, err, localhooks.ErrInstallationChanged)

	removed, err := githooks.Hooks{}.Remove(t.Context(), layout, receipt)
	require.NoError(t, err)
	require.True(t, removed)
	_, err = os.Lstat(receiptPath)
	require.True(t, errors.Is(err, os.ErrNotExist))
	_, err = os.Lstat(launcherPath)
	require.True(t, errors.Is(err, os.ErrNotExist))
	_, err = os.Stat(unrelated)
	require.NoError(t, err, "unrelated hooks must be preserved")
	removed, err = githooks.Hooks{}.Remove(t.Context(), layout, receipt)
	require.NoError(t, err)
	require.False(t, removed)
}

func TestTamperedOrPartialInstallationIsPreserved(t *testing.T) {
	for _, test := range []struct {
		name   string
		tamper func(*testing.T, string)
	}{
		{name: "launcher", tamper: func(t *testing.T, root string) {
			appendBytes(t, filepath.Join(root, "pre-commit"), []byte("# changed\n"))
		}},
		{name: "receipt", tamper: func(t *testing.T, root string) {
			appendBytes(t, filepath.Join(root, "valado-pre-commit.json"), []byte(" \n"))
		}},
		{name: "orphan", tamper: func(t *testing.T, root string) {
			require.NoError(t, os.Remove(filepath.Join(root, "pre-commit")))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := newRepository(t)
			layout := discover(t, repo.root)
			receipt := testReceipt(t, repo.base)
			_, err := githooks.Hooks{}.Install(t.Context(), layout, receipt)
			require.NoError(t, err)
			test.tamper(t, layout.HooksDirectory)

			installation, err := githooks.Hooks{}.Inspect(t.Context(), layout)
			require.NoError(t, err)
			require.Equal(t, localhooks.InstallationChanged, installation.State)
			_, err = githooks.Hooks{}.Remove(t.Context(), layout, receipt)
			require.ErrorIs(t, err, localhooks.ErrInstallationChanged)
			entries, err := os.ReadDir(layout.HooksDirectory)
			require.NoError(t, err)
			require.NotEmpty(t, entries, "tampered files must remain for instructions")
		})
	}
}

func TestInstallPreservesUnownedPreCommit(t *testing.T) {
	repo := newRepository(t)
	layout := discover(t, repo.root)
	hook := filepath.Join(layout.HooksDirectory, "pre-commit")
	write(t, hook, "#!/bin/sh\nexit 0\n")
	_, err := githooks.Hooks{}.Install(t.Context(), layout, testReceipt(t, repo.base))
	require.ErrorIs(t, err, localhooks.ErrInstallationChanged)
	data, err := os.ReadFile(hook)
	require.NoError(t, err)
	require.Equal(t, "#!/bin/sh\nexit 0\n", string(data))
	_, err = os.Stat(filepath.Join(layout.HooksDirectory, "valado-pre-commit.json"))
	require.True(t, errors.Is(err, os.ErrNotExist))
}

func appendBytes(t *testing.T, name string, extra []byte) {
	t.Helper()
	data, err := os.ReadFile(name)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(name, append(data, extra...), 0o600))
	require.NoError(t, os.Chmod(name, 0o755))
}

func installable(layout localhooks.Layout) bool {
	return layout.DefaultHooks && !layout.HooksPathConfigured && !layout.ConfiguredPreCommit &&
		(layout.HooksDirectoryKind == "absent" || layout.HooksDirectoryKind == "directory") &&
		layout.PreCommitKind == "absent" && layout.ReceiptKind == "absent"
}

func canonical(t *testing.T, value string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(value)
	require.NoError(t, err)
	return filepath.Clean(resolved)
}
