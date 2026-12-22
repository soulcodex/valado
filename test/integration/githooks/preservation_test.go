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

func TestTamperedOrPartialInstallationShouldBePreserved(t *testing.T) {
	for _, test := range []struct {
		name   string
		tamper func(*testing.T, string)
	}{
		{name: "should preserve a tampered launcher", tamper: func(t *testing.T, root string) {
			appendBytes(t, filepath.Join(root, "pre-commit"), []byte("# changed\n"))
		}},
		{name: "should preserve a tampered receipt", tamper: func(t *testing.T, root string) {
			appendBytes(t, filepath.Join(root, "valado-pre-commit.json"), []byte(" \n"))
		}},
		{name: "should preserve an orphaned receipt", tamper: func(t *testing.T, root string) {
			require.NoError(t, os.Remove(filepath.Join(root, "pre-commit")))
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := newRepository(t)
			layout := discover(t, repo.root)
			receipt := testReceipt(t, repo.base)
			_, err := adaptergithooks.Hooks{}.Install(t.Context(), layout, receipt)
			require.NoError(t, err)
			test.tamper(t, layout.HooksDirectory)

			installation, err := adaptergithooks.Hooks{}.Inspect(t.Context(), layout)
			require.NoError(t, err)
			require.Equal(t, applicationlocalhooks.InstallationChanged, installation.State)
			_, err = adaptergithooks.Hooks{}.Remove(t.Context(), layout, receipt)
			require.ErrorIs(t, err, applicationlocalhooks.ErrInstallationChanged)
			entries, err := os.ReadDir(layout.HooksDirectory)
			require.NoError(t, err)
			require.NotEmpty(t, entries, "tampered files must remain for instructions")
		})
	}
}

func TestInstallShouldPreserveUnownedPreCommit(t *testing.T) {
	for _, test := range []struct {
		name   string
		create func(*testing.T, string)
		verify func(*testing.T, string)
	}{
		{
			name: "should preserve an unowned file",
			create: func(t *testing.T, hook string) {
				write(t, hook, "#!/bin/sh\nexit 0\n")
			},
			verify: func(t *testing.T, hook string) {
				data, err := os.ReadFile(hook)
				require.NoError(t, err)
				require.Equal(t, "#!/bin/sh\nexit 0\n", string(data))
			},
		},
		{
			name: "should preserve an unowned directory",
			create: func(t *testing.T, hook string) {
				require.NoError(t, os.Mkdir(hook, 0o755))
				write(t, filepath.Join(hook, "keep"), "keep\n")
			},
			verify: func(t *testing.T, hook string) {
				info, err := os.Lstat(hook)
				require.NoError(t, err)
				require.True(t, info.IsDir())
				data, err := os.ReadFile(filepath.Join(hook, "keep"))
				require.NoError(t, err)
				require.Equal(t, "keep\n", string(data))
			},
		},
		{
			name: "should preserve an unowned symlink",
			create: func(t *testing.T, hook string) {
				require.NoError(t, os.Symlink("missing-hook", hook))
			},
			verify: func(t *testing.T, hook string) {
				target, err := os.Readlink(hook)
				require.NoError(t, err)
				require.Equal(t, "missing-hook", target)
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			repo := newRepository(t)
			layout := discover(t, repo.root)
			hook := filepath.Join(layout.HooksDirectory, "pre-commit")
			test.create(t, hook)
			wrote, err := adaptergithooks.Hooks{}.Install(t.Context(), layout, testReceipt(t, repo.base))
			require.False(t, wrote)
			require.ErrorIs(t, err, applicationlocalhooks.ErrInstallationChanged)
			test.verify(t, hook)
			_, err = os.Lstat(filepath.Join(layout.HooksDirectory, "valado-pre-commit.json"))
			require.True(t, errors.Is(err, os.ErrNotExist))
		})
	}
}

func appendBytes(t *testing.T, name string, extra []byte) {
	t.Helper()
	data, err := os.ReadFile(name)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(name, append(data, extra...), 0o600))
	require.NoError(t, os.Chmod(name, 0o755))
}
