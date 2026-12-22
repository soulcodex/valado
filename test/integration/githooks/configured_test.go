package githooks_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	adaptergithooks "github.com/soulcodex/valado/internal/adapters/hooks/git"
	applicationlocalhooks "github.com/soulcodex/valado/internal/application/localhooks"
)

func TestDiscoverShouldReportConfiguredHookNameCollidingWithHookdirLabel(t *testing.T) {
	repo := newRepository(t)
	sentinel := filepath.Join(t.TempDir(), "configured-hook-sentinel")
	gitRun(t, repo.root, "config", "hook.hook from hookdir.command", "printf executed > "+sentinel)
	gitRun(t, repo.root, "config", "hook.hook from hookdir.event", "pre-commit")

	layout := discover(t, repo.root)
	require.True(t, layout.ConfiguredPreCommit)
	_, err := os.Stat(sentinel)
	require.True(t, errors.Is(err, os.ErrNotExist), "discovery must not execute configured hooks")
}

func TestDiscoverShouldNotTreatPlainHookdirLabelAsConfigured(t *testing.T) {
	repo := newRepository(t)
	layout := discover(t, repo.root)
	write(t, filepath.Join(layout.HooksDirectory, "pre-commit"), "#!/bin/sh\nexit 0\n")
	require.NoError(t, os.Chmod(filepath.Join(layout.HooksDirectory, "pre-commit"), 0o755))

	layout = discover(t, repo.root)
	require.False(t, layout.ConfiguredPreCommit)
}

func TestInstallShouldRejectConfiguredAndCustomHooks(t *testing.T) {
	t.Run("should reject installation when a hooks path is configured", func(t *testing.T) {
		repo := newRepository(t)
		customHook := filepath.Join(repo.root, ".githooks", "pre-commit")
		write(t, customHook, "#!/bin/sh\nexit 0\n")
		gitRun(t, repo.root, "config", "core.hooksPath", ".githooks")
		layout := discover(t, repo.root)
		require.True(t, layout.HooksPathConfigured)
		require.False(t, layout.DefaultHooks)

		wrote, err := adaptergithooks.Hooks{}.Install(t.Context(), layout, testReceipt(t, repo.base))
		require.False(t, wrote)
		require.ErrorIs(t, err, applicationlocalhooks.ErrHooksUnsupported)

		data, err := os.ReadFile(customHook)
		require.NoError(t, err)
		require.Equal(t, "#!/bin/sh\nexit 0\n", string(data))
		defaultHooks := filepath.Join(layout.CommonDirectory, "hooks")
		for _, name := range []string{"pre-commit", "valado-pre-commit.json"} {
			_, err := os.Lstat(filepath.Join(defaultHooks, name))
			require.True(t, errors.Is(err, os.ErrNotExist), "managed path %s must remain absent", name)
		}
	})

	t.Run("should reject installation when a native hook is configured", func(t *testing.T) {
		repo := newRepository(t)
		gitRun(t, repo.root, "config", "hook.managed.command", "true")
		gitRun(t, repo.root, "config", "hook.managed.event", "pre-commit")
		layout := discover(t, repo.root)
		require.True(t, layout.ConfiguredPreCommit)
		unrelated := filepath.Join(layout.HooksDirectory, "post-commit")
		write(t, unrelated, "keep\n")

		wrote, err := adaptergithooks.Hooks{}.Install(t.Context(), layout, testReceipt(t, repo.base))
		require.False(t, wrote)
		require.ErrorIs(t, err, applicationlocalhooks.ErrHooksUnsupported)

		data, err := os.ReadFile(unrelated)
		require.NoError(t, err)
		require.Equal(t, "keep\n", string(data))
		for _, name := range []string{"pre-commit", "valado-pre-commit.json"} {
			_, err := os.Lstat(filepath.Join(layout.HooksDirectory, name))
			require.True(t, errors.Is(err, os.ErrNotExist), "managed path %s must remain absent", name)
		}
	})
}
