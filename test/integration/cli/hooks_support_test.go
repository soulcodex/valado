package cli_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func hooksEnvironment(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "gitconfig"))
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

func hooksRepository(t *testing.T) (string, string) {
	t.Helper()
	hooksEnvironment(t)
	return guardRepository(t)
}

func digestFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	require.NoError(t, err)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func hooksDirectory(t *testing.T, root string) string {
	t.Helper()
	return filepath.Join(root, ".git", "hooks")
}

func hookNames(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(hooksDirectory(t, root))
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func requireHookAbsent(t *testing.T, root string) {
	t.Helper()
	for _, name := range []string{"pre-commit", "valado-pre-commit.json"} {
		_, err := os.Lstat(filepath.Join(hooksDirectory(t, root), name))
		require.True(t, os.IsNotExist(err), "%s should be absent", name)
	}
}
