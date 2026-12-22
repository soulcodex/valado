package target

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	domainpolicy "github.com/soulcodex/valado/internal/domain/policy"
)

const defaultConfigName = "valado.yaml"

// Request describes one repository target resolution.
type Request struct {
	// Root is an explicit analysis root. An empty value enables Git discovery.
	Root string
	// Config overrides the default root-local valado.yaml file. Relative values
	// resolve from Root when it is explicit, otherwise from the process working
	// directory.
	Config string
}

type resolutionMode int

const (
	readMode resolutionMode = iota
	createMode
)

// ReadTarget resolves a target whose policy file must already exist.
func ReadTarget(ctx context.Context, request Request) (domainpolicy.RepositoryTarget, error) {
	return resolve(ctx, request, readMode)
}

// CreateTarget resolves a target whose policy file may be absent.
func CreateTarget(ctx context.Context, request Request) (domainpolicy.RepositoryTarget, error) {
	return resolve(ctx, request, createMode)
}

func resolve(ctx context.Context, request Request, mode resolutionMode) (domainpolicy.RepositoryTarget, error) {
	if request.Root != "" {
		root, err := canonicalDirectory(request.Root)
		if err != nil {
			return domainpolicy.RepositoryTarget{}, rootFailure(err)
		}
		candidate := request.Config
		switch {
		case candidate == "":
			candidate = filepath.Join(root, defaultConfigName)
		case !filepath.IsAbs(candidate):
			candidate = filepath.Join(root, candidate)
		}
		return finishTarget(root, candidate, "", mode)
	}

	workingDirectory, err := os.Getwd()
	if err != nil {
		return domainpolicy.RepositoryTarget{}, newFailure(ClassIncomplete, "working-directory", err)
	}
	workingDirectory, err = canonicalDirectory(workingDirectory)
	if err != nil {
		return domainpolicy.RepositoryTarget{}, newFailure(ClassIncomplete, "working-directory", err)
	}

	candidate := request.Config
	startingDirectory := workingDirectory
	parent := ""
	if candidate != "" {
		if filepath.IsAbs(candidate) {
			candidate = filepath.Clean(candidate)
		} else {
			candidate = filepath.Join(workingDirectory, candidate)
		}
		parent, err = canonicalDirectory(filepath.Dir(candidate))
		if err != nil {
			return domainpolicy.RepositoryTarget{}, discoveredParentFailure(err, mode)
		}
		startingDirectory = parent
	}

	root, err := discoverRoot(ctx, startingDirectory)
	if err != nil {
		return domainpolicy.RepositoryTarget{}, err
	}
	if candidate == "" {
		candidate = filepath.Join(root, defaultConfigName)
		parent = root
	}
	return finishTarget(root, candidate, parent, mode)
}

func finishTarget(root, candidate, knownParent string, mode resolutionMode) (domainpolicy.RepositoryTarget, error) {
	var (
		config string
		err    error
	)
	if mode == createMode {
		config, err = resolveCreateConfig(root, candidate, knownParent)
	} else {
		config, err = resolveReadConfig(root, candidate)
	}
	if err != nil {
		return domainpolicy.RepositoryTarget{}, err
	}

	provenance, ok := relativePath(root, config)
	if !ok {
		return domainpolicy.RepositoryTarget{}, newFailure(ClassIncomplete, "config-outside-root", nil)
	}
	target, err := domainpolicy.NewRepositoryTarget(root, config, provenance)
	if err != nil {
		return domainpolicy.RepositoryTarget{}, newFailure(ClassIncomplete, "target-invariant", err)
	}
	return target, nil
}

func resolveReadConfig(root, candidate string) (string, error) {
	config, exists, err := canonicalPath(candidate)
	if err != nil {
		return "", readConfigFailure(err)
	}
	if !contains(root, config) {
		return "", newFailure(ClassIncomplete, "config-outside-root", nil)
	}
	if !exists {
		return "", newFailure(ClassInvalidPolicy, "config-missing", nil)
	}
	if err := validateReadableConfig(config); err != nil {
		return "", err
	}
	return config, nil
}

func validateReadableConfig(config string) error {
	info, err := os.Stat(config)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return newFailure(ClassInvalidPolicy, "config-missing", err)
		}
		return newFailure(ClassInvalidPolicy, "config-unreadable", err)
	}
	if !info.Mode().IsRegular() {
		return newFailure(ClassInvalidPolicy, "config-not-file", nil)
	}
	file, err := os.Open(config)
	if err != nil {
		return newFailure(ClassInvalidPolicy, "config-unreadable", err)
	}
	if err := file.Close(); err != nil {
		return newFailure(ClassInvalidPolicy, "config-unreadable", err)
	}
	return nil
}

func resolveCreateConfig(root, candidate, knownParent string) (string, error) {
	candidate = filepath.Clean(candidate)
	base := filepath.Base(candidate)
	if candidate == root || base == "." || base == ".." || base == string(filepath.Separator) {
		return "", newFailure(ClassInvalidInvocation, "invalid-destination", nil)
	}

	parent := knownParent
	if parent == "" {
		resolved, err := canonicalDirectory(filepath.Dir(candidate))
		if err != nil {
			outside, resolveErr := parentOutsideRoot(root, filepath.Dir(candidate))
			if resolveErr != nil {
				return "", newFailure(ClassIncomplete, "config-parent-unresolvable", resolveErr)
			}
			if outside {
				return "", newFailure(ClassIncomplete, "config-outside-root", nil)
			}
			return "", createParentFailure(err)
		}
		parent = resolved
	}
	destination := filepath.Join(parent, base)
	if !contains(root, parent) || !contains(root, destination) {
		return "", newFailure(ClassIncomplete, "config-parent-outside-root", nil)
	}
	info, err := os.Lstat(destination)
	if err == nil {
		if info.Mode()&fs.ModeSymlink != 0 {
			if resolved, resolveErr := filepath.EvalSymlinks(destination); resolveErr == nil {
				if !contains(root, toSlash(resolved)) {
					return "", newFailure(ClassIncomplete, "config-outside-root", nil)
				}
			}
		}
		return "", newFailure(ClassInvalidInvocation, "destination-exists", nil)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", newFailure(ClassInvalidInvocation, "destination-unreadable", err)
	}
	return destination, nil
}

func rootFailure(err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return newFailure(ClassIncomplete, "root-missing", err)
	case errors.Is(err, errNotDirectory):
		return newFailure(ClassIncomplete, "root-not-directory", err)
	case errors.Is(err, fs.ErrPermission):
		return newFailure(ClassIncomplete, "root-unreadable", err)
	default:
		return newFailure(ClassIncomplete, "root-unresolvable", err)
	}
}

func readConfigFailure(err error) error {
	switch {
	case errors.Is(err, errDanglingSymlink):
		return newFailure(ClassIncomplete, "config-symlink-unresolved", err)
	case errors.Is(err, fs.ErrPermission):
		return newFailure(ClassInvalidPolicy, "config-unreadable", err)
	default:
		return newFailure(ClassIncomplete, "config-unresolvable", err)
	}
}

func discoveredParentFailure(err error, mode resolutionMode) error {
	if mode == createMode {
		return createParentFailure(err)
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return newFailure(ClassInvalidPolicy, "config-missing", err)
	case errors.Is(err, errNotDirectory):
		return newFailure(ClassInvalidPolicy, "config-parent-not-directory", err)
	case errors.Is(err, fs.ErrPermission):
		return newFailure(ClassInvalidPolicy, "config-unreadable", err)
	default:
		return newFailure(ClassIncomplete, "config-parent-unresolvable", err)
	}
}

func createParentFailure(err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return newFailure(ClassInvalidInvocation, "config-parent-missing", err)
	case errors.Is(err, errNotDirectory):
		return newFailure(ClassInvalidInvocation, "config-parent-not-directory", err)
	case errors.Is(err, fs.ErrPermission):
		return newFailure(ClassInvalidInvocation, "config-parent-unreadable", err)
	default:
		return newFailure(ClassIncomplete, "config-parent-unresolvable", err)
	}
}

func parentOutsideRoot(root, candidate string) (bool, error) {
	parent, _, err := canonicalPath(candidate)
	if err != nil {
		return false, err
	}
	return !contains(root, parent), nil
}
