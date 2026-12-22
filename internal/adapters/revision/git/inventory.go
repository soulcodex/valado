package gitrevision

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

type indexSelection struct {
	path     string
	explicit bool
	sha256   string
}

func captureIndexSelection() (indexSelection, error) {
	value, present := os.LookupEnv("GIT_INDEX_FILE")
	if !present {
		return indexSelection{}, nil
	}
	if value == "" {
		return indexSelection{}, applicationchangeguard.ErrSnapshotUnsafe
	}
	return indexSelection{path: value, explicit: true}, nil
}

func (s indexSelection) resolve(paths gitPaths, invocationDirectory string) (indexSelection, error) {
	candidate := s.path
	if !s.explicit {
		candidate = paths.index
	} else if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(invocationDirectory, candidate)
	}
	if s.explicit {
		resolved, err := canonicalContained(paths.gitDir, candidate)
		if err != nil {
			return indexSelection{}, applicationchangeguard.ErrSnapshotUnsafe
		}
		s.path = resolved
	} else {
		s.path = candidate
	}
	digest, err := digestFile(s.path)
	if err != nil {
		return indexSelection{}, applicationchangeguard.ErrSnapshotUnsafe
	}
	s.sha256 = digest
	return s, nil
}

func (s indexSelection) digest() (string, error) {
	return digestFile(s.path)
}

func digestFile(value string) (string, error) {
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

type fileState struct {
	kind   string
	mode   uint32
	size   int64
	ino    uint64
	mtime  int64
	ctime  int64
	digest string
}

type inventory struct {
	entries map[string]fileState
}

func captureInventory(paths gitPaths) (inventory, error) {
	entries := make(map[string]fileState)
	err := filepath.WalkDir(paths.commonDir, func(value string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(paths.commonDir, value)
		if err != nil {
			return err
		}
		state := fileState{
			mode:  uint32(info.Mode()),
			size:  info.Size(),
			mtime: info.ModTime().UnixNano(),
		}
		state.ino, state.ctime = systemStat(info)
		switch {
		case info.IsDir():
			state.kind = "dir"
		case info.Mode()&fs.ModeSymlink != 0:
			state.kind = "symlink"
		case info.Mode().IsRegular():
			state.kind = "file"
			digest, err := digestFile(value)
			if err != nil {
				return err
			}
			state.digest = digest
		default:
			state.kind = "other"
		}
		entries[filepath.ToSlash(relative)] = state
		return nil
	})
	if err != nil {
		return inventory{}, err
	}
	return inventory{entries: entries}, nil
}

func (i inventory) equal(other inventory) bool {
	if len(i.entries) != len(other.entries) {
		return false
	}
	for path, left := range i.entries {
		right, exists := other.entries[path]
		if !exists || left != right {
			return false
		}
	}
	return true
}

func sharedIndexFiles(directory string) ([]string, error) {
	entries, err := os.ReadDir(directory)
	if err != nil {
		return nil, err
	}
	files := make([]string, 0)
	for _, entry := range entries {
		name := entry.Name()
		if entry.Type().IsRegular() && strings.HasPrefix(name, "sharedindex.") {
			files = append(files, filepath.Join(directory, name))
		}
	}
	return files, nil
}
