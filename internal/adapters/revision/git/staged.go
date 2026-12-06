package gitrevision

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/soulcodex/valado/internal/application/changeguard"
)

func materializeStaged(
	ctx context.Context,
	workspace workspace,
	paths gitPaths,
	selection indexSelection,
	destination string,
) (changeguard.Snapshot, string, error) {
	private, err := newPrivateRepo(ctx, workspace, filepath.Join(workspace.root, "private"), paths.format)
	if err != nil {
		return changeguard.Snapshot{}, "", err
	}
	if err := private.copyIndex(selection); err != nil {
		return changeguard.Snapshot{}, "", err
	}
	files, err := readPrivateIndex(ctx, private)
	if err != nil {
		return changeguard.Snapshot{}, "", err
	}
	for _, oid := range uniqueOIDs(files) {
		if err := transferSourceBlob(ctx, workspace, paths, private, oid); err != nil {
			return changeguard.Snapshot{}, "", err
		}
	}
	tree, err := private.writeTree(ctx)
	if err != nil {
		return changeguard.Snapshot{}, "", err
	}
	if err := materializeTreeClosure(ctx, workspace, paths, private, tree); err != nil {
		return changeguard.Snapshot{}, "", err
	}
	entries, err := private.listTreeRecursive(ctx, tree)
	if err != nil {
		return changeguard.Snapshot{}, "", err
	}
	if err := compareIndexWithTree(files, entries); err != nil {
		return changeguard.Snapshot{}, "", err
	}
	if err := materializePrivateBlobs(ctx, private, files, destination); err != nil {
		return changeguard.Snapshot{}, "", err
	}
	digest, err := indexDigest(files)
	if err != nil {
		return changeguard.Snapshot{}, "", err
	}
	return changeguard.Snapshot{Directory: destination, Files: files}, digest, nil
}

func readPrivateIndex(ctx context.Context, private privateRepo) ([]changeguard.SnapshotFile, error) {
	output, code, err := runGit(ctx, private.neutral, private.environment(), nil,
		append(gitSafetyOptions, "-c", "index.sparse=true", "ls-files", "--sparse", "--stage", "-z", "--full-name")...)
	if err != nil || code != 0 {
		return nil, changeguard.ErrSnapshotUnsupported
	}
	files := make([]changeguard.SnapshotFile, 0)
	seen := make(map[string]bool)
	for _, record := range bytes.Split(output, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		file, err := parseIndexRecord(record)
		if err != nil {
			return nil, changeguard.ErrSnapshotUnsupported
		}
		if seen[file.Path] {
			return nil, changeguard.ErrSnapshotUnsafe
		}
		seen[file.Path] = true
		files = append(files, file)
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

func parseIndexRecord(record []byte) (changeguard.SnapshotFile, error) {
	tab := bytes.IndexByte(record, '\t')
	if tab < 0 {
		return changeguard.SnapshotFile{}, fmt.Errorf("index record is missing its path")
	}
	fields := strings.Fields(string(record[:tab]))
	if len(fields) != 3 || fields[2] != "0" {
		return changeguard.SnapshotFile{}, fmt.Errorf("index record is unmerged or malformed")
	}
	if _, err := regularMode(fields[0]); err != nil {
		return changeguard.SnapshotFile{}, err
	}
	path := string(record[tab+1:])
	if err := safeGitPath(path); err != nil {
		return changeguard.SnapshotFile{}, err
	}
	return changeguard.SnapshotFile{Path: path, Mode: fields[0], OID: fields[1]}, nil
}

func uniqueOIDs(files []changeguard.SnapshotFile) []string {
	unique := make([]string, 0, len(files))
	seen := make(map[string]bool, len(files))
	for _, file := range files {
		if !seen[file.OID] {
			seen[file.OID] = true
			unique = append(unique, file.OID)
		}
	}
	return unique
}

func transferSourceBlob(
	ctx context.Context,
	workspace workspace,
	source gitPaths,
	private privateRepo,
	oid string,
) error {
	sourceCommand := exec.CommandContext(ctx, "git",
		append(gitSafetyOptions, "--no-optional-locks", "cat-file", "blob", oid)...)
	sourceCommand.Dir = source.worktree
	sourceCommand.Env = source.sourceEnvironment(workspace)
	sourceCommand.Stderr = io.Discard
	stdout, err := sourceCommand.StdoutPipe()
	if err != nil {
		return changeguard.ErrSnapshotUnavailable
	}
	if err := sourceCommand.Start(); err != nil {
		return changeguard.ErrSnapshotUnavailable
	}
	privateCommand := exec.CommandContext(ctx, "git",
		append(gitSafetyOptions, "hash-object", "-t", "blob", "-w", "--stdin", "--no-filters")...)
	privateCommand.Dir = private.neutral
	privateCommand.Env = private.environment()
	privateCommand.Stdin = stdout
	privateCommand.Stderr = io.Discard
	var output bytes.Buffer
	privateCommand.Stdout = &output
	if err := privateCommand.Start(); err != nil {
		reapProcess(sourceCommand)
		return changeguard.ErrSnapshotUnavailable
	}
	sourceErr := sourceCommand.Wait()
	privateErr := privateCommand.Wait()
	if sourceErr != nil {
		return changeguard.ErrSnapshotMissing
	}
	if privateErr != nil {
		return changeguard.ErrSnapshotUnavailable
	}
	if strings.TrimSpace(output.String()) != oid {
		return changeguard.ErrSnapshotUnsafe
	}
	return nil
}

func reapProcess(command *exec.Cmd) {
	if command.Process != nil {
		if err := command.Process.Kill(); err != nil {
			return
		}
	}
	if err := command.Wait(); err != nil {
		return
	}
}

func materializePrivateBlobs(
	ctx context.Context,
	private privateRepo,
	files []changeguard.SnapshotFile,
	destination string,
) error {
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return changeguard.ErrSnapshotUnavailable
	}
	for _, file := range files {
		permission, err := regularMode(file.Mode)
		if err != nil {
			return changeguard.ErrSnapshotUnsupported
		}
		target, err := containedTarget(destination, file.Path)
		if err != nil {
			return changeguard.ErrSnapshotUnsafe
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return changeguard.ErrSnapshotUnavailable
		}
		handle, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, permission)
		if err != nil {
			return changeguard.ErrSnapshotUnavailable
		}
		code, runErr := runGitTo(ctx, private.neutral, private.environment(), handle,
			append(gitSafetyOptions, "cat-file", "blob", file.OID)...)
		closeErr := handle.Close()
		if runErr != nil || code != 0 || closeErr != nil {
			return changeguard.ErrSnapshotMissing
		}
		if err := os.Chmod(target, permission); err != nil {
			return changeguard.ErrSnapshotUnavailable
		}
		output, code, err := runGit(ctx, private.neutral, private.environment(), nil,
			append(gitSafetyOptions, "hash-object", "--no-filters", target)...)
		if err != nil || code != 0 || strings.TrimSpace(string(output)) != file.OID {
			return changeguard.ErrSnapshotUnsafe
		}
	}
	return nil
}

func indexDigest(files []changeguard.SnapshotFile) (string, error) {
	sorted := append([]changeguard.SnapshotFile{}, files...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Path < sorted[j].Path })
	hasher := sha256.New()
	for _, file := range sorted {
		if _, err := fmt.Fprintf(hasher, "%s\x00%s\x00%s\x000\n", file.Path, file.Mode, file.OID); err != nil {
			return "", changeguard.ErrSnapshotUnavailable
		}
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}
