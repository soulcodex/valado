package changeguard

import (
	"context"
	"errors"
	"fmt"
	"sort"
)

type controlAssessor struct {
	inspector ControlInspector
}

type controlEvidence struct {
	changed  PathSet
	complete bool
}

func newControlAssessor(dependencies Dependencies) (*controlAssessor, error) {
	if dependencies.Controls == nil {
		return nil, fmt.Errorf("guard control inspector must be set")
	}
	return &controlAssessor{inspector: dependencies.Controls}, nil
}

func (a *controlAssessor) assess(
	ctx context.Context,
	pair SnapshotPair,
	request Request,
) (controlEvidence, error) {
	baseInputs, baseErr := a.inspector.ReachedInputs(ctx, pair.Base.Directory)
	candidateInputs, candidateErr := a.inspector.ReachedInputs(ctx, pair.Candidate.Directory)
	if baseErr != nil || candidateErr != nil {
		return controlEvidence{changed: boundPaths(nil)}, nil
	}
	changed, err := changedControlPaths(
		pair.Base, pair.Candidate, request.Controls(), baseInputs, candidateInputs,
	)
	if err != nil {
		var missing controlMissingError
		if errors.As(err, &missing) {
			return controlEvidence{changed: boundPaths(nil)}, nil
		}
		return controlEvidence{}, err
	}
	return controlEvidence{changed: boundPaths(changed), complete: true}, nil
}

type controlMissingError struct {
	path string
}

func (e controlMissingError) Error() string {
	return fmt.Sprintf("explicit control %q is absent from both revisions", e.path)
}

func changedControlPaths(
	base, candidate Snapshot,
	explicit, baseInputs, candidateInputs []string,
) ([]string, error) {
	baseFiles := snapshotMap(base)
	candidateFiles := snapshotMap(candidate)
	explicitSet := make(map[string]struct{}, len(explicit))
	for _, path := range explicit {
		explicitSet[path] = struct{}{}
	}
	paths := make(map[string]struct{}, len(explicit)+len(baseInputs)+len(candidateInputs))
	for _, path := range explicit {
		paths[path] = struct{}{}
	}
	for _, path := range baseInputs {
		paths[path] = struct{}{}
	}
	for _, path := range candidateInputs {
		paths[path] = struct{}{}
	}

	changed := make([]string, 0)
	for path := range paths {
		before, beforeExists := baseFiles[path]
		after, afterExists := candidateFiles[path]
		if !beforeExists && !afterExists {
			if _, asserted := explicitSet[path]; asserted {
				return nil, controlMissingError{path: path}
			}
			continue
		}
		if !beforeExists || !afterExists || before.Mode != after.Mode || before.OID != after.OID {
			changed = append(changed, path)
		}
	}
	sort.Strings(changed)
	return changed, nil
}
