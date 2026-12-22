package githooks

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	applicationlocalhooks "github.com/soulcodex/valado/internal/application/localhooks"
)

// Hooks is the native Git hook discovery, executable and owned-file adapter.
type Hooks struct{}

var (
	_ applicationlocalhooks.Repository = Hooks{}
	_ applicationlocalhooks.Executable = Hooks{}
)

// Discover reads the effective native hook context without executing hooks.
func (Hooks) Discover(ctx context.Context, requestedRoot string) (applicationlocalhooks.Layout, error) {
	root := requestedRoot
	if root == "" {
		workingDirectory, err := os.Getwd()
		if err != nil {
			return applicationlocalhooks.Layout{}, applicationlocalhooks.ErrInvalidInvocation
		}
		root = workingDirectory
	}
	root, err := canonicalDirectory(root)
	if err != nil {
		return applicationlocalhooks.Layout{}, applicationlocalhooks.ErrInvalidInvocation
	}
	top, ok, err := gitPath(ctx, root, "--show-toplevel")
	if err != nil {
		return applicationlocalhooks.Layout{}, err
	}
	if !ok || top != root {
		return applicationlocalhooks.Layout{}, applicationlocalhooks.ErrInvalidInvocation
	}
	common, ok, err := gitPath(ctx, root, "--git-common-dir")
	if err != nil {
		return applicationlocalhooks.Layout{}, err
	}
	if !ok {
		return applicationlocalhooks.Layout{}, applicationlocalhooks.ErrHooksUnavailable
	}
	hooksPathConfigured, err := coreHooksPathConfigured(ctx, root)
	if err != nil {
		return applicationlocalhooks.Layout{}, err
	}
	configuredPreCommit, err := configuredPreCommit(ctx, root)
	if err != nil {
		return applicationlocalhooks.Layout{}, err
	}
	layout := applicationlocalhooks.Layout{
		Root:                root,
		CommonDirectory:     common,
		DefaultHooks:        !hooksPathConfigured,
		HooksPathConfigured: hooksPathConfigured,
		ConfiguredPreCommit: configuredPreCommit,
	}
	if hooksPathConfigured {
		layout.HooksDirectoryKind = "unsupported"
		layout.PreCommitKind = "unsupported"
		layout.ReceiptKind = "unsupported"
		return layout, nil
	}
	layout.HooksDirectory = filepath.Join(common, "hooks")
	kind, err := pathKind(layout.HooksDirectory)
	if err != nil {
		return applicationlocalhooks.Layout{}, applicationlocalhooks.ErrHooksUnavailable
	}
	layout.HooksDirectoryKind = kind
	layout.PreCommitKind = "absent"
	layout.ReceiptKind = "absent"
	if kind == "directory" {
		preCommitKind, err := pathKind(filepath.Join(layout.HooksDirectory, preCommitName))
		if err != nil {
			return applicationlocalhooks.Layout{}, applicationlocalhooks.ErrHooksUnavailable
		}
		layout.PreCommitKind = preCommitKind
		receiptKind, err := pathKind(filepath.Join(layout.HooksDirectory, receiptName))
		if err != nil {
			return applicationlocalhooks.Layout{}, applicationlocalhooks.ErrHooksUnavailable
		}
		layout.ReceiptKind = receiptKind
	}
	return layout, nil
}

// Resolve binds the currently invoking executable to its canonical regular path.
func (Hooks) Resolve() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", applicationlocalhooks.ErrExecutableUnavailable
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", applicationlocalhooks.ErrExecutableUnavailable
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0o111 == 0 {
		return "", applicationlocalhooks.ErrExecutableUnavailable
	}
	absolute, err := filepath.Abs(resolved)
	if err != nil {
		return "", applicationlocalhooks.ErrExecutableUnavailable
	}
	return filepath.Clean(absolute), nil
}

func gitPath(ctx context.Context, root, property string) (string, bool, error) {
	output, code, err := runGit(ctx, root,
		"rev-parse", "--path-format=absolute", property)
	if err != nil {
		return "", false, applicationlocalhooks.ErrHooksUnavailable
	}
	if code != 0 {
		return "", false, nil
	}
	resolved, err := canonicalDirectory(strings.TrimSpace(string(output)))
	if err != nil {
		return "", false, applicationlocalhooks.ErrHooksUnavailable
	}
	return resolved, true, nil
}

func coreHooksPathConfigured(ctx context.Context, root string) (bool, error) {
	_, code, err := runGit(ctx, root, "config", "--get-all", "core.hooksPath")
	if err != nil {
		return false, applicationlocalhooks.ErrHooksUnavailable
	}
	switch code {
	case 0:
		return true, nil
	case 1:
		return false, nil
	default:
		return false, applicationlocalhooks.ErrHooksUnavailable
	}
}

func configuredPreCommit(ctx context.Context, root string) (bool, error) {
	output, code, err := runGit(ctx, root, "hook", "list", "-z", "--show-scope", "pre-commit")
	if err != nil {
		return false, applicationlocalhooks.ErrHooksUnavailable
	}
	switch code {
	case 1:
		return false, nil
	case 0:
	default:
		return false, applicationlocalhooks.ErrHooksUnavailable
	}
	// Configured hooks are scope-prefixed, while hookdir entries carry only their label.
	for _, record := range bytes.Split(output, []byte{0}) {
		if bytes.ContainsRune(record, '\t') {
			return true, nil
		}
	}
	return false, nil
}

func pathKind(path string) (string, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "absent", nil
	}
	if err != nil {
		return "", err
	}
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		return "symlink", nil
	case info.IsDir():
		return "directory", nil
	case info.Mode().IsRegular():
		return "file", nil
	default:
		return "other", nil
	}
}

func canonicalDirectory(value string) (string, error) {
	absolute, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", fmt.Errorf("path is not a directory")
	}
	return filepath.Clean(resolved), nil
}

func runGit(ctx context.Context, root string, args ...string) ([]byte, int, error) {
	command := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	command.Env = discoveryEnvironment()
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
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

func discoveryEnvironment() []string {
	blocked := map[string]struct{}{
		"GIT_DIR":                          {},
		"GIT_WORK_TREE":                    {},
		"GIT_INDEX_FILE":                   {},
		"GIT_OBJECT_DIRECTORY":             {},
		"GIT_ALTERNATE_OBJECT_DIRECTORIES": {},
		"GIT_COMMON_DIR":                   {},
		"GIT_NAMESPACE":                    {},
		"GIT_PREFIX":                       {},
		"GIT_CEILING_DIRECTORIES":          {},
	}
	environment := make([]string, 0, len(os.Environ())+4)
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if _, skip := blocked[strings.ToUpper(name)]; skip {
			continue
		}
		environment = append(environment, entry)
	}
	return append(environment,
		"GIT_OPTIONAL_LOCKS=0",
		"GIT_TERMINAL_PROMPT=0",
		"GIT_NO_LAZY_FETCH=1",
		"LC_ALL=C",
	)
}
