package changeguard

import (
	"context"
	"fmt"
	"time"

	applicationcheck "github.com/soulcodex/valado/internal/application/check"
	applicationconfigcheck "github.com/soulcodex/valado/internal/application/configcheck"
	applicationpolicy "github.com/soulcodex/valado/internal/application/port"
	domainchangeguard "github.com/soulcodex/valado/internal/domain/changeguard"
)

type Dependencies struct {
	Snapshots    Snapshotter
	Context      ContextObserver
	Controls     ControlInspector
	ConfigChecks *applicationconfigcheck.ConfigCheck
	Checks       *applicationcheck.Check
	Targets      applicationpolicy.TargetResolver
	Manifests    applicationpolicy.ManifestCompiler
}

type Guard struct {
	snapshots Snapshotter
	context   ContextObserver
	policy    *policyAssessor
	controls  *controlAssessor
}

func New(dependencies Dependencies) (*Guard, error) {
	if dependencies.Snapshots == nil {
		return nil, fmt.Errorf("guard revision snapshotter must be set")
	}
	if dependencies.Context == nil {
		return nil, fmt.Errorf("guard context observer must be set")
	}
	policy, err := newPolicyAssessor(dependencies)
	if err != nil {
		return nil, err
	}
	controls, err := newControlAssessor(dependencies)
	if err != nil {
		return nil, err
	}
	return &Guard{
		snapshots: dependencies.Snapshots,
		context:   dependencies.Context,
		policy:    policy,
		controls:  controls,
	}, nil
}

func (g *Guard) Guard(ctx context.Context, request Request) (Result, error) {
	at := time.Now()
	pair, err := g.snapshots.Snapshots(ctx, SnapshotRequest{
		Root:      request.Root(),
		Base:      request.Base(),
		Candidate: request.Candidate(),
		Staged:    request.Staged(),
	})
	if err != nil {
		return g.unavailable(request, err)
	}
	if pair.Cleanup != nil {
		defer pair.Cleanup()
	}

	policy, err := g.policy.assess(ctx, pair, request, at)
	if err != nil {
		return Result{}, mapExecutionError("assess policy", err)
	}
	controls, err := g.controls.assess(ctx, pair, request)
	if err != nil {
		return Result{}, fmt.Errorf("assess controls: %w", err)
	}
	observed, contextErr := g.context.ObserveContext(ctx, pair.Base.Directory, pair.Candidate.Directory)
	contextVerified := contextErr == nil && observed.Verify(request.Expected())
	if pair.Verify != nil {
		if err := pair.Verify(); err != nil {
			return g.rejected(request, pair)
		}
	}

	changed := diffSnapshots(pair.Base, pair.Candidate)
	otherChanged := excludePolicy(changed, request.PolicyPath())
	decision := decide(policy, controls, contextVerified, len(otherChanged))
	return assessment{
		decision:     decision,
		revisions:    revisionEvidence{base: revisionFor(pair, false), candidate: revisionFor(pair, true)},
		context:      contextEvidence{expected: request.Expected(), observed: observed, verified: contextVerified},
		policy:       policy,
		controls:     controls,
		changedPaths: boundPaths(changed),
	}.result()
}

func decide(
	policy policyEvidence,
	controls controlEvidence,
	contextVerified bool,
	otherChanged int,
) domainchangeguard.Decision {
	change := domainchangeguard.NewChange(
		policy.comparison.Comparable && !policy.comparison.Equivalent,
		otherChanged,
		controls.changed.Count,
	)
	verification := domainchangeguard.NewVerification(contextVerified, controls.complete)
	return domainchangeguard.NewEvidence(
		policy.baseline,
		policy.candidate,
		verification,
		change,
	).Decision()
}

func revisionFor(pair SnapshotPair, candidate bool) Revision {
	if !candidate {
		return Revision{Kind: RevisionCommit, OID: pair.BaseCommit}
	}
	if pair.Staged {
		return Revision{
			Kind:        RevisionStaged,
			OID:         pair.CandidateCommit,
			IndexDigest: pair.CandidateIndexDigest,
		}
	}
	return Revision{Kind: RevisionCommit, OID: pair.CandidateCommit}
}
