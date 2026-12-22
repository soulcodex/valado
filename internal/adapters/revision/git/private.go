package gitrevision

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

type privateRepo struct {
	workspace workspace
	repo      string
	index     string
	objects   string
	neutral   string
	noHooks   string
	template  string
	format    string
}

func newPrivateRepo(
	ctx context.Context,
	workspace workspace,
	root, format string,
) (privateRepo, error) {
	private := privateRepo{
		workspace: workspace,
		repo:      filepath.Join(root, "repo.git"),
		index:     filepath.Join(root, "repo.git", "index"),
		objects:   filepath.Join(root, "repo.git", "objects"),
		neutral:   filepath.Join(root, "neutral"),
		noHooks:   filepath.Join(root, "no-hooks"),
		template:  filepath.Join(root, "template"),
		format:    format,
	}
	for _, directory := range []string{private.neutral, private.noHooks, private.template} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			return privateRepo{}, applicationchangeguard.ErrSnapshotUnavailable
		}
	}
	if err := os.WriteFile(filepath.Join(private.template, "description"), []byte("private guard template\n"), 0o600); err != nil {
		return privateRepo{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	environment := workspace.environment()
	_, code, err := runGit(ctx, workspace.base, environment, nil,
		append(gitSafetyOptions, "init", "-q", "--bare", "--object-format="+format, "--template="+private.template, private.repo)...)
	if err != nil || code != 0 {
		return privateRepo{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	configuration := filepath.Join(private.repo, "config")
	const privateSparsePattern = "/*\n"
	for _, setting := range [][2]string{
		{"core.hooksPath", private.noHooks},
		{"core.fsmonitor", "false"},
		{"core.untrackedCache", "false"},
		{"core.attributesFile", "/dev/null"},
		{"gc.auto", "0"},
		{"maintenance.auto", "false"},
		{"index.sparse", "false"},
		{"core.sparseCheckout", "true"},
		{"core.sparseCheckoutCone", "true"},
	} {
		_, code, err := runGit(ctx, workspace.base, environment, nil,
			append(gitSafetyOptions, "config", "--file", configuration, setting[0], setting[1])...)
		if err != nil || code != 0 {
			return privateRepo{}, applicationchangeguard.ErrSnapshotUnavailable
		}
	}
	infoPath := filepath.Join(private.repo, "info")
	if err := os.MkdirAll(infoPath, 0o700); err != nil {
		return privateRepo{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	if err := os.WriteFile(filepath.Join(infoPath, "sparse-checkout"), []byte(privateSparsePattern), 0o600); err != nil {
		return privateRepo{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	return private, nil
}

func (p privateRepo) environment() []string {
	return append(p.workspace.environment(),
		"GIT_DIR="+p.repo,
		"GIT_INDEX_FILE="+p.index,
		"GIT_OBJECT_DIRECTORY="+p.objects,
	)
}

func (p privateRepo) copyIndex(selection indexSelection) error {
	if err := copyFile(selection.path, p.index, 0o600); err != nil {
		return applicationchangeguard.ErrSnapshotUnavailable
	}
	files, err := sharedIndexFiles(filepath.Dir(selection.path))
	if err != nil {
		return applicationchangeguard.ErrSnapshotUnavailable
	}
	for _, file := range files {
		if err := copyFile(file, filepath.Join(p.repo, filepath.Base(file)), 0o600); err != nil {
			return applicationchangeguard.ErrSnapshotUnavailable
		}
	}
	alternates := filepath.Join(p.objects, "info", "alternates")
	if err := os.Remove(alternates); err != nil && !os.IsNotExist(err) {
		return applicationchangeguard.ErrSnapshotUnavailable
	}
	return nil
}

func (p privateRepo) hasObject(ctx context.Context, oid string) bool {
	_, code, err := runGit(ctx, p.neutral, p.environment(), nil,
		append(gitSafetyOptions, "cat-file", "-e", oid)...)
	return err == nil && code == 0
}

func (p privateRepo) writeObject(ctx context.Context, kind string, content []byte) (string, error) {
	output, code, err := runGit(ctx, p.neutral, p.environment(), bytes.NewReader(content),
		append(gitSafetyOptions, "hash-object", "-t", kind, "-w", "--stdin", "--no-filters")...)
	if err != nil || code != 0 {
		return "", applicationchangeguard.ErrSnapshotUnavailable
	}
	return strings.TrimSpace(string(output)), nil
}

func (p privateRepo) listTree(ctx context.Context, tree string) ([]treeEntry, error) {
	output, code, err := runGit(ctx, p.neutral, p.environment(), nil,
		append(gitSafetyOptions, "ls-tree", "-z", tree)...)
	if err != nil || code != 0 {
		return nil, applicationchangeguard.ErrSnapshotMissing
	}
	return parseTreeRecords(output)
}

func (p privateRepo) listTreeRecursive(ctx context.Context, tree string) ([]treeEntry, error) {
	output, code, err := runGit(ctx, p.neutral, p.environment(), nil,
		append(gitSafetyOptions, "ls-tree", "-r", "-z", "--full-tree", tree)...)
	if err != nil || code != 0 {
		return nil, applicationchangeguard.ErrSnapshotMissing
	}
	return parseTreeRecords(output)
}

func (p privateRepo) writeTree(ctx context.Context) (string, error) {
	output, code, err := runGit(ctx, p.neutral, p.environment(), nil,
		append(gitSafetyOptions, "write-tree")...)
	if err != nil || code != 0 {
		return "", applicationchangeguard.ErrSnapshotUnavailable
	}
	tree := strings.TrimSpace(string(output))
	if tree == "" {
		return "", applicationchangeguard.ErrSnapshotUnavailable
	}
	return tree, nil
}

func copyFile(source, target string, mode os.FileMode) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	output, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		if closeErr := input.Close(); closeErr != nil {
			return closeErr
		}
		return err
	}
	_, copyErr := io.Copy(output, input)
	inputErr := input.Close()
	outputErr := output.Close()
	if copyErr != nil {
		return copyErr
	}
	if inputErr != nil {
		return inputErr
	}
	return outputErr
}
