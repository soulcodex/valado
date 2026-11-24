package target

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const maxGitMarkerDepth = 256

var errGitMarkerDepth = errors.New("git marker search exceeded its bound")

func discoverRoot(ctx context.Context, start string) (string, error) {
	marked, err := hasGitMarker(start)
	if err != nil {
		if errors.Is(err, errGitMarkerDepth) {
			return "", newFailure(ClassIncomplete, "git-marker-depth-exceeded", err)
		}
		return "", newFailure(ClassIncomplete, "git-marker-unreadable", err)
	}
	if !marked {
		return start, nil
	}

	root, err := gitWorktreeRoot(ctx, start)
	if err != nil {
		return "", err
	}
	if !contains(root, start) {
		return "", newFailure(ClassIncomplete, "git-root-outside-start", nil)
	}
	return root, nil
}

func hasGitMarker(start string) (bool, error) {
	current := start
	for depth := 0; depth <= maxGitMarkerDepth; depth++ {
		if _, err := os.Lstat(filepath.Join(current, ".git")); err == nil {
			return true, nil
		} else if !errors.Is(err, fs.ErrNotExist) {
			return false, err
		}
		parent := filepath.Dir(current)
		if parent == current {
			return false, nil
		}
		current = parent
	}
	return false, errGitMarkerDepth
}

func gitWorktreeRoot(ctx context.Context, start string) (string, error) {
	command := exec.CommandContext(
		ctx,
		"git",
		"-C",
		start,
		"rev-parse",
		"--path-format=absolute",
		"--show-toplevel",
	)
	command.Env = gitEnvironment()
	output, err := command.Output()
	if err != nil {
		return "", newFailure(ClassIncomplete, "git-discovery-failed", err)
	}

	root := strings.TrimSuffix(string(output), "\n")
	root = strings.TrimSuffix(root, "\r")
	if root == "" || strings.ContainsAny(root, "\x00\r\n") || !filepath.IsAbs(root) {
		return "", newFailure(ClassIncomplete, "git-result-invalid", nil)
	}
	canonical, err := canonicalDirectory(root)
	if err != nil {
		return "", newFailure(ClassIncomplete, "git-result-invalid", err)
	}
	return canonical, nil
}

func gitEnvironment() []string {
	environment := os.Environ()
	filtered := make([]string, 0, len(environment))
	for _, entry := range environment {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(strings.ToUpper(name), "GIT_") {
			continue
		}
		filtered = append(filtered, entry)
	}
	return filtered
}
