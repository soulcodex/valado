package gitrevision

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	applicationchangeguard "github.com/soulcodex/valado/internal/application/changeguard"
)

var gitSafetyOptions = []string{
	"--no-lazy-fetch",
	"-c", "core.hooksPath=/dev/null",
	"-c", "core.fsmonitor=false",
	"-c", "core.untrackedCache=false",
	"-c", "core.attributesFile=/dev/null",
	"-c", "core.useReplaceRefs=false",
	"-c", "gc.auto=0",
	"-c", "maintenance.auto=false",
}

func discover(ctx context.Context, workspace workspace, root string) (gitPaths, error) {
	values := make([]string, 0, 6)
	for _, args := range [][]string{
		{"rev-parse", "--path-format=absolute", "--show-toplevel"},
		{"rev-parse", "--path-format=absolute", "--git-dir"},
		{"rev-parse", "--path-format=absolute", "--git-common-dir"},
		{"rev-parse", "--path-format=absolute", "--git-path", "index"},
		{"rev-parse", "--path-format=absolute", "--git-path", "objects"},
		{"rev-parse", "--show-object-format"},
	} {
		output, code, err := runGit(ctx, root, workspace.environment(), nil, append(gitSafetyOptions, args...)...)
		if err != nil || code != 0 {
			return gitPaths{}, applicationchangeguard.ErrSnapshotUnavailable
		}
		value := strings.TrimSpace(string(output))
		if value == "" {
			return gitPaths{}, applicationchangeguard.ErrSnapshotUnavailable
		}
		values = append(values, filepath.ToSlash(value))
	}
	top, err := canonicalDirectory(values[0])
	if err != nil || top != root {
		return gitPaths{}, applicationchangeguard.ErrInvalidInvocation
	}
	gitDir, err := canonicalDirectory(values[1])
	if err != nil {
		return gitPaths{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	commonDir, err := canonicalDirectory(values[2])
	if err != nil {
		return gitPaths{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	objects, err := canonicalDirectory(values[4])
	if err != nil {
		return gitPaths{}, applicationchangeguard.ErrSnapshotUnavailable
	}
	format := values[5]
	if format != objectFormatSHA1 && format != objectFormatSHA256 {
		return gitPaths{}, applicationchangeguard.ErrSnapshotUnsupported
	}
	return gitPaths{
		worktree:  top,
		gitDir:    gitDir,
		commonDir: commonDir,
		objects:   objects,
		index:     values[3],
		format:    format,
	}, nil
}

func (p gitPaths) sourceEnvironment(workspace workspace) []string {
	return append(workspace.environment(),
		"GIT_DIR="+p.gitDir,
		"GIT_OBJECT_DIRECTORY="+p.objects,
	)
}

func runGit(
	ctx context.Context,
	directory string,
	environment []string,
	stdin io.Reader,
	args ...string,
) ([]byte, int, error) {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = directory
	command.Env = environment
	if stdin != nil {
		command.Stdin = stdin
	}
	var stdout bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = io.Discard
	err := command.Run()
	if err == nil {
		return stdout.Bytes(), 0, nil
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		if ctx.Err() != nil {
			return nil, exitError.ExitCode(), ctx.Err()
		}
		return stdout.Bytes(), exitError.ExitCode(), nil
	}
	if ctx.Err() != nil {
		return nil, -1, ctx.Err()
	}
	return nil, -1, fmt.Errorf("run native git: %w", err)
}

func runGitTo(
	ctx context.Context,
	directory string,
	environment []string,
	stdout io.Writer,
	args ...string,
) (int, error) {
	command := exec.CommandContext(ctx, "git", args...)
	command.Dir = directory
	command.Env = environment
	command.Stdout = stdout
	command.Stderr = io.Discard
	err := command.Run()
	if err == nil {
		return 0, nil
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) {
		if ctx.Err() != nil {
			return exitError.ExitCode(), ctx.Err()
		}
		return exitError.ExitCode(), nil
	}
	if ctx.Err() != nil {
		return -1, ctx.Err()
	}
	return -1, fmt.Errorf("run native git: %w", err)
}

func verifyCommit(
	ctx context.Context,
	workspace workspace,
	paths gitPaths,
	value string,
	failure error,
) (string, error) {
	environment := paths.sourceEnvironment(workspace)
	output, code, err := runGit(ctx, paths.worktree, environment, nil,
		append(gitSafetyOptions, "--no-optional-locks", "rev-parse", "--verify", "--end-of-options", value+"^{commit}")...)
	if err != nil {
		return "", applicationchangeguard.ErrSnapshotUnavailable
	}
	if code != 0 {
		return "", failure
	}
	resolved := strings.TrimSpace(string(output))
	if resolved == "" {
		return "", failure
	}
	return resolved, nil
}

func verifyAncestry(
	ctx context.Context,
	workspace workspace,
	paths gitPaths,
	base, candidate string,
) error {
	environment := paths.sourceEnvironment(workspace)
	_, code, err := runGit(ctx, paths.worktree, environment, nil,
		append(gitSafetyOptions, "--no-optional-locks", "merge-base", "--is-ancestor", base, candidate)...)
	if err != nil {
		return applicationchangeguard.ErrSnapshotUnavailable
	}
	switch code {
	case 0:
		return nil
	case 1:
		return applicationchangeguard.ErrSnapshotNotAncestor
	default:
		return applicationchangeguard.ErrSnapshotUnavailable
	}
}
