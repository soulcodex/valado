package changeguard

import (
	"context"
	"errors"
)

var (
	ErrInvalidInvocation        = errors.New("invalid guard invocation")
	ErrSnapshotBaseInvalid      = errors.New("base revision is not a commit")
	ErrSnapshotCandidateInvalid = errors.New("candidate revision is not a commit")
	ErrSnapshotMissing          = errors.New("revision snapshot is missing")
	ErrSnapshotNotAncestor      = errors.New("base revision is not an ancestor")
	ErrSnapshotUnsupported      = errors.New("revision state is unsupported")
	ErrSnapshotUnsafe           = errors.New("revision snapshot is unsafe")
	ErrSnapshotUnavailable      = errors.New("revision snapshot is unavailable")
)

type SnapshotRequest struct {
	Root      string
	Base      string
	Candidate string
	Staged    bool
}

type SnapshotFile struct {
	Path string
	Mode string
	OID  string
}

type Snapshot struct {
	Directory string
	Files     []SnapshotFile
}

type SnapshotPair struct {
	Base                 Snapshot
	Candidate            Snapshot
	BaseCommit           string
	CandidateCommit      string
	CandidateIndexDigest string
	Staged               bool
	Cleanup              func()
	Verify               func() error
}

type Snapshotter interface {
	Snapshots(context.Context, SnapshotRequest) (SnapshotPair, error)
}

type NativeContext struct {
	GoVersion string
	GOOS      string
	GOARCH    string
	CGO       bool
}

type ContextObserver interface {
	ObserveContext(context.Context, string) (NativeContext, error)
}

type ControlInspector interface {
	ReachedInputs(context.Context, string) ([]string, error)
}
