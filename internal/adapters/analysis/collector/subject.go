package collector

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
)

// SubjectRoots holds the effective roots resolved for one admission or start decision.
type SubjectRoots struct {
	absolute []string
	resolved []string
}

// NewSubjectRoots resolves the effective lexical and symlink root identities.
func NewSubjectRoots(ctx context.Context, roots []string) (*SubjectRoots, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	subjects := &SubjectRoots{}
	for _, root := range roots {
		if root == "" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		value, err := filepath.Abs(root)
		if err != nil {
			return nil, fmt.Errorf("analyzed subject root is unavailable")
		}
		value = filepath.Clean(value)
		subjects.absolute = append(subjects.absolute, value)
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		canonical, err := filepath.EvalSymlinks(value)
		if err != nil {
			return nil, fmt.Errorf("analyzed subject root is unavailable")
		}
		subjects.resolved = append(subjects.resolved, filepath.Clean(canonical))
	}
	return subjects, nil
}

// RejectOverlap resolves every candidate anew and rejects any inside a subject root.
func (s *SubjectRoots) RejectOverlap(ctx context.Context, candidates ...string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		absolute, err := filepath.Abs(candidate)
		if err != nil {
			return fmt.Errorf("collector component path is unavailable")
		}
		absolute = filepath.Clean(absolute)
		if withinAnyRoot(s.absolute, absolute) || withinAnyRoot(s.resolved, absolute) {
			return fmt.Errorf("collector component overlaps the analyzed subject")
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		resolved, err := filepath.EvalSymlinks(absolute)
		switch {
		case err == nil:
			if withinAnyRoot(s.absolute, resolved) || withinAnyRoot(s.resolved, resolved) {
				return fmt.Errorf("collector component overlaps the analyzed subject")
			}
		case errors.Is(err, fs.ErrNotExist):
		default:
			return fmt.Errorf("collector component path is unavailable")
		}
	}
	return nil
}

func withinAnyRoot(roots []string, path string) bool {
	for _, root := range roots {
		if withinRoot(root, path) {
			return true
		}
	}
	return false
}

func withinRoot(root, path string) bool {
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return relative == "." || filepath.IsLocal(relative)
}
