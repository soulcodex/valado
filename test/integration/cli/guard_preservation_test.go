package cli_test

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

type sourceState struct {
	Kind   string
	Mode   uint32
	Size   int64
	MTime  int64
	Digest string
}

func TestGuardPreservesSourceAndDoesNotRunHostileGitSettings(t *testing.T) {
	root, base := guardRepository(t)
	writeFile(t, filepath.Join(root, ".gitattributes"), "*.txt filter=hostile\n")
	writeFile(t, filepath.Join(root, "data.txt"), "hostile filter input\n")
	candidate := commitAll(t, root, "hostile settings")

	markers := filepath.Join(root, "markers")
	require.NoError(t, os.MkdirAll(markers, 0o755))
	writeMarkerScripts(t, root, markers)
	git(t, root, "config", "core.hooksPath", filepath.Join(root, "scripts"))
	git(t, root, "config", "core.fsmonitor", filepath.Join(root, "scripts", "fsmonitor"))
	git(t, root, "config", "filter.hostile.clean", filepath.Join(root, "scripts", "filter"))
	git(t, root, "config", "filter.hostile.smudge", filepath.Join(root, "scripts", "filter"))
	git(t, root, "config", "core.pager", filepath.Join(root, "scripts", "pager"))
	git(t, root, "config", "diff.external", filepath.Join(root, "scripts", "pager"))

	beforeGit := snapshotTree(t, filepath.Join(root, ".git"))
	beforeSource := snapshotTree(t, root)
	status, stdout, stderr := runGuard(t, root, base, "--candidate", candidate)
	requireGuardPass(t, status, stdout, stderr, "implementation")
	afterGit := snapshotTree(t, filepath.Join(root, ".git"))
	afterSource := snapshotTree(t, root)

	require.Equal(t, beforeGit, afterGit, "source Git metadata changed during the guard window")
	require.Equal(t, beforeSource, afterSource, "source worktree changed during the guard window")
	for _, name := range []string{"hook-ran", "filter-ran", "fsmonitor-ran", "pager-ran"} {
		_, err := os.Stat(filepath.Join(markers, name))
		require.True(t, os.IsNotExist(err), "hostile Git setting executed: %s", name)
	}
}

func writeMarkerScripts(t *testing.T, root, markers string) {
	t.Helper()
	scripts := filepath.Join(root, "scripts")
	require.NoError(t, os.MkdirAll(scripts, 0o755))
	for name, marker := range map[string]string{
		"pre-commit":    "hook-ran",
		"post-checkout": "hook-ran",
		"fsmonitor":     "fsmonitor-ran",
		"filter":        "filter-ran",
		"pager":         "pager-ran",
	} {
		script := "#!/bin/sh\nprintf ran > " + filepath.Join(markers, marker) + "\nexit 1\n"
		require.NoError(t, os.WriteFile(filepath.Join(scripts, name), []byte(script), 0o700))
	}
}

func snapshotTree(t *testing.T, root string) map[string]sourceState {
	t.Helper()
	states := make(map[string]sourceState)
	err := filepath.WalkDir(root, func(value string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, value)
		if err != nil {
			return err
		}
		state := sourceState{
			Mode:  uint32(info.Mode()),
			Size:  info.Size(),
			MTime: info.ModTime().UnixNano(),
		}
		switch {
		case info.IsDir():
			state.Kind = "dir"
		case info.Mode().IsRegular():
			state.Kind = "file"
			digest, err := digestPath(value)
			if err != nil {
				return err
			}
			state.Digest = digest
		default:
			state.Kind = "other"
		}
		states[filepath.ToSlash(relative)] = state
		return nil
	})
	require.NoError(t, err)
	return states
}

func digestPath(value string) (string, error) {
	file, err := os.Open(value)
	if err != nil {
		return "", err
	}
	hasher := sha256.New()
	_, copyErr := io.Copy(hasher, file)
	closeErr := file.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}
