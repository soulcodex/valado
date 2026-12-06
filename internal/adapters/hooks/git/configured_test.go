package githooks_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDiscoverConfiguredHookNameCollidingWithHookdirLabel(t *testing.T) {
	repo := newRepository(t)
	sentinel := filepath.Join(t.TempDir(), "configured-hook-sentinel")
	gitRun(t, repo.root, "config", "hook.hook from hookdir.command", "printf executed > "+sentinel)
	gitRun(t, repo.root, "config", "hook.hook from hookdir.event", "pre-commit")

	layout := discover(t, repo.root)
	require.True(t, layout.ConfiguredPreCommit)
	require.False(t, installable(layout))
	_, err := os.Stat(sentinel)
	require.True(t, errors.Is(err, os.ErrNotExist), "discovery must not execute configured hooks")
}

func TestDiscoverPlainHookdirLabelIsNotConfigured(t *testing.T) {
	repo := newRepository(t)
	layout := discover(t, repo.root)
	write(t, filepath.Join(layout.HooksDirectory, "pre-commit"), "#!/bin/sh\nexit 0\n")
	require.NoError(t, os.Chmod(filepath.Join(layout.HooksDirectory, "pre-commit"), 0o755))

	layout = discover(t, repo.root)
	require.False(t, layout.ConfiguredPreCommit)
	require.False(t, installable(layout), "an existing hookdir hook still requires instructions")
}
