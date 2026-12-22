package githooks

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"

	applicationlocalhooks "github.com/soulcodex/valado/internal/application/localhooks"
)

func installable(layout applicationlocalhooks.Layout) error {
	if layout.HooksPathConfigured || !layout.DefaultHooks || layout.ConfiguredPreCommit {
		return applicationlocalhooks.ErrHooksUnsupported
	}
	if layout.HooksDirectoryKind != "absent" && layout.HooksDirectoryKind != "directory" {
		return applicationlocalhooks.ErrHooksUnsupported
	}
	return nil
}

func sameLocation(left, right applicationlocalhooks.Layout) bool {
	return left.Root == right.Root &&
		left.CommonDirectory == right.CommonDirectory &&
		left.HooksDirectory == right.HooksDirectory &&
		left.DefaultHooks == right.DefaultHooks &&
		left.HooksPathConfigured == right.HooksPathConfigured &&
		left.ConfiguredPreCommit == right.ConfiguredPreCommit &&
		left.HooksDirectoryKind == right.HooksDirectoryKind
}

func openHooks(layout applicationlocalhooks.Layout, create bool) (*os.Root, error) {
	common, err := os.OpenRoot(layout.CommonDirectory)
	if err != nil {
		return nil, applicationlocalhooks.ErrHooksUnavailable
	}
	defer closeQuietly(common)
	if create && layout.HooksDirectoryKind == "absent" {
		if err := common.Mkdir("hooks", 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, applicationlocalhooks.ErrHooksUnavailable
		}
	}
	hooks, err := common.OpenRoot("hooks")
	if err != nil {
		return nil, applicationlocalhooks.ErrHooksUnavailable
	}
	expected, err := os.Lstat(layout.HooksDirectory)
	if err != nil {
		closeQuietly(hooks)
		return nil, applicationlocalhooks.ErrHooksUnavailable
	}
	actual, err := hooks.Stat(".")
	if err != nil || !os.SameFile(expected, actual) {
		closeQuietly(hooks)
		return nil, applicationlocalhooks.ErrHooksUnavailable
	}
	return hooks, nil
}

func createExclusive(root *os.Root, name string, content []byte, mode os.FileMode) error {
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	info, statErr := file.Stat()
	if statErr != nil {
		closeQuietly(file)
		return statErr
	}
	if _, err := file.Write(content); err != nil {
		truncateQuietly(file)
		closeQuietly(file)
		removeSame(root, name, info)
		return err
	}
	if err := file.Chmod(mode); err != nil {
		closeQuietly(file)
		removeSame(root, name, info)
		return err
	}
	return file.Close()
}

func removeSame(root *os.Root, name string, info os.FileInfo) {
	current, err := root.Lstat(name)
	if err == nil && os.SameFile(info, current) {
		removeQuietly(root, name)
	}
}

func removeIfBytes(root *os.Root, name string, content []byte) {
	data, err := readBytes(root, name, int64(len(content)))
	if err == nil && bytes.Equal(data, content) {
		removeQuietly(root, name)
	}
}

func removeExact(root *os.Root, name string, content []byte, mode os.FileMode) error {
	info, err := root.Lstat(name)
	if err != nil || !regularNotSymlink(info) || info.Mode().Perm() != mode {
		return applicationlocalhooks.ErrInstallationChanged
	}
	data, err := readBytes(root, name, int64(len(content)))
	if err != nil || !bytes.Equal(data, content) {
		return applicationlocalhooks.ErrInstallationChanged
	}
	if err := root.Remove(name); err != nil {
		return err
	}
	return nil
}

func readBytes(root *os.Root, name string, limit int64) ([]byte, error) {
	file, err := root.Open(name)
	if err != nil {
		return nil, err
	}
	defer closeQuietly(file)
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errFileTooLarge
	}
	return data, nil
}

func regularNotSymlink(info os.FileInfo) bool {
	return info != nil && info.Mode().IsRegular() && info.Mode()&fs.ModeSymlink == 0
}

func closeQuietly(closer io.Closer) {
	if err := closer.Close(); err != nil {
		return
	}
}

func truncateQuietly(file *os.File) {
	if err := file.Truncate(0); err != nil {
		return
	}
}

func removeQuietly(root *os.Root, name string) {
	if err := root.Remove(name); err != nil {
		return
	}
}
