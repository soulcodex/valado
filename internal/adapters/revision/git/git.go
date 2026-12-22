package gitrevision

import (
	"context"
	"os"
	"path/filepath"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

type Snapshotter struct{}

func removeOwnedRoot(root string) {
	if err := os.RemoveAll(root); err != nil {
		return
	}
}

func (Snapshotter) Snapshots(
	ctx context.Context,
	request applicationchangeguard.SnapshotRequest,
) (pair applicationchangeguard.SnapshotPair, err error) {
	invocationDirectory, err := os.Getwd()
	if err != nil {
		return applicationchangeguard.SnapshotPair{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	selection := indexSelection{}
	if request.Staged {
		selection, err = captureIndexSelection()
		if err != nil {
			return applicationchangeguard.SnapshotPair{}, err
		}
	}
	workspaceRoot, err := os.MkdirTemp("", "valado-guard-")
	if err != nil {
		return applicationchangeguard.SnapshotPair{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	workspace := newWorkspace(workspaceRoot)
	if err := workspace.prepare(); err != nil {
		removeOwnedRoot(workspaceRoot)
		return applicationchangeguard.SnapshotPair{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	cleanup := func() { removeOwnedRoot(workspaceRoot) }
	defer func() {
		if err != nil {
			cleanup()
		}
	}()

	root := request.Root
	if root == "" {
		root = invocationDirectory
	}
	root, err = canonicalDirectory(root)
	if err != nil {
		return applicationchangeguard.SnapshotPair{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	paths, err := discover(ctx, workspace, root)
	if err != nil {
		return applicationchangeguard.SnapshotPair{}, err
	}
	if request.Staged {
		selection, err = selection.resolve(paths, invocationDirectory)
		if err != nil {
			return applicationchangeguard.SnapshotPair{}, err
		}
	}

	before, err := captureInventory(paths)
	if err != nil {
		return applicationchangeguard.SnapshotPair{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	baseCommit, err := verifyCommit(ctx, workspace, paths, request.Base, applicationchangeguard.ErrSnapshotBaseInvalid)
	if err != nil {
		return applicationchangeguard.SnapshotPair{}, err
	}
	var candidateCommit string
	if request.Staged {
		candidateCommit, err = verifyCommit(ctx, workspace, paths, "HEAD", applicationchangeguard.ErrSnapshotUnsupported)
	} else {
		candidateCommit, err = verifyCommit(ctx, workspace, paths, request.Candidate, applicationchangeguard.ErrSnapshotCandidateInvalid)
	}
	if err != nil {
		return applicationchangeguard.SnapshotPair{}, err
	}
	if err := verifyAncestry(ctx, workspace, paths, baseCommit, candidateCommit); err != nil {
		return applicationchangeguard.SnapshotPair{}, err
	}

	baseSnapshot, err := materializeCommit(ctx, workspace, paths, baseCommit, filepath.Join(workspaceRoot, "base"))
	if err != nil {
		return applicationchangeguard.SnapshotPair{}, err
	}
	var candidateSnapshot applicationchangeguard.Snapshot
	indexDigest := ""
	if request.Staged {
		candidateSnapshot, indexDigest, err = materializeStaged(
			ctx, workspace, paths, selection, filepath.Join(workspaceRoot, "candidate"),
		)
	} else {
		candidateSnapshot, err = materializeCommit(
			ctx, workspace, paths, candidateCommit, filepath.Join(workspaceRoot, "candidate"),
		)
	}
	if err != nil {
		return applicationchangeguard.SnapshotPair{}, err
	}

	verifier := snapshotVerifier{
		workspace: workspace,
		source:    paths,
		original:  before,
		selection: selection,
		base:      baseSnapshot,
		candidate: candidateSnapshot,
	}
	if err := verifier.verify(ctx); err != nil {
		return applicationchangeguard.SnapshotPair{}, err
	}
	return applicationchangeguard.SnapshotPair{
		Base:                 baseSnapshot,
		Candidate:            candidateSnapshot,
		BaseCommit:           baseCommit,
		CandidateCommit:      candidateCommit,
		CandidateIndexDigest: indexDigest,
		Staged:               request.Staged,
		Cleanup:              cleanup,
		Verify: func() error {
			return verifier.verify(ctx)
		},
	}, nil
}

const (
	objectFormatSHA1   = "sha1"
	objectFormatSHA256 = "sha256"
)

type gitPaths struct {
	worktree  string
	gitDir    string
	commonDir string
	objects   string
	index     string
	format    string
}

type workspace struct {
	root string
	home string
	xdg  string
	tmp  string
	base string
}

func newWorkspace(root string) workspace {
	return workspace{
		root: root,
		home: filepath.Join(root, "home"),
		xdg:  filepath.Join(root, "xdg"),
		tmp:  filepath.Join(root, "tmp"),
		base: filepath.Join(root, "neutral"),
	}
}

func (w workspace) prepare() error {
	for _, directory := range []string{w.home, w.xdg, w.tmp, w.base} {
		if err := os.MkdirAll(directory, 0o700); err != nil {
			return err
		}
	}
	return nil
}

func (w workspace) environment() []string {
	environment := []string{
		"HOME=" + w.home,
		"XDG_CONFIG_HOME=" + w.xdg,
		"TMPDIR=" + w.tmp,
		"TEMP=" + w.tmp,
		"TMP=" + w.tmp,
		"LC_ALL=C",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_ATTR_NOSYSTEM=1",
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_NO_LAZY_FETCH=1",
		"GIT_NO_REPLACE_OBJECTS=1",
		"GIT_PAGER=cat",
	}
	if path, ok := os.LookupEnv("PATH"); ok {
		environment = append(environment, "PATH="+path)
	}
	return environment
}
