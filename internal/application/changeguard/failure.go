package changeguard

import (
	"errors"
	"fmt"

	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainchangeguard "github.com/soulcodex/valado/internal/domain/changeguard"
)

func (g *Guard) unavailable(request Request, err error) (Result, error) {
	if errors.Is(err, ErrInvalidInvocation) {
		return Result{}, err
	}
	decision := domainchangeguard.EvidenceUnavailable()
	if snapshotRejected(err) {
		decision = domainchangeguard.EvidenceRejected()
	}
	candidate := Revision{Kind: RevisionCommit, OID: request.Candidate()}
	if request.Staged() {
		candidate = Revision{Kind: RevisionStaged}
	}
	return assessment{
		decision:     decision,
		revisions:    revisionEvidence{base: Revision{Kind: RevisionCommit, OID: request.Base()}, candidate: candidate},
		context:      contextEvidence{expected: request.Expected()},
		policy:       policyEvidence{comparison: PolicyComparison{Path: request.PolicyPath()}},
		controls:     controlEvidence{changed: PathSet{Paths: []string{}}},
		changedPaths: PathSet{Paths: []string{}},
	}.result()
}

func (g *Guard) rejected(request Request, pair SnapshotPair) (Result, error) {
	return assessment{
		decision:     domainchangeguard.EvidenceRejected(),
		revisions:    revisionEvidence{base: revisionFor(pair, false), candidate: revisionFor(pair, true)},
		context:      contextEvidence{expected: request.Expected()},
		policy:       policyEvidence{comparison: PolicyComparison{Path: request.PolicyPath()}},
		controls:     controlEvidence{changed: PathSet{Paths: []string{}}},
		changedPaths: PathSet{Paths: []string{}},
	}.result()
}

func snapshotRejected(err error) bool {
	return errors.Is(err, ErrSnapshotUnsafe) ||
		errors.Is(err, ErrSnapshotUnsupported) ||
		errors.Is(err, ErrSnapshotBaseInvalid) ||
		errors.Is(err, ErrSnapshotCandidateInvalid) ||
		errors.Is(err, ErrSnapshotMissing) ||
		errors.Is(err, ErrSnapshotNotAncestor)
}

func mapExecutionError(operation string, err error) error {
	if errors.Is(err, applicationpolicy.ErrInvalidInvocation) || errors.Is(err, ErrInvalidInvocation) {
		return fmt.Errorf("%w: %s", ErrInvalidInvocation, operation)
	}
	return fmt.Errorf("%s: %w", operation, err)
}
